package bootstrap

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"gorm.io/gorm"
)

const legacyBaselineVersion = "001_bootstrap"

type migrationFile struct {
	Version string
	Name    string
	Path    string
	Seed    bool
}

var migrationFiles = []migrationFile{
	{
		Version: "001_baseline",
		Name:    "baseline schema",
		Path:    "scripts/migrations/001_baseline.sql",
	},
	{
		Version: "002_seed_sectors",
		Name:    "seed sectors",
		Path:    "data/seed_sectors.sql",
		Seed:    true,
	},
	{
		Version: "003_seed_stocks",
		Name:    "seed stocks",
		Path:    "data/seed_stocks.sql",
		Seed:    true,
	},
	{
		Version: "004_seed_indices",
		Name:    "seed indices",
		Path:    "data/seed_indices.sql",
		Seed:    true,
	},
}

// Run 执行所有尚未应用、且满足种子数据开关的迁移。
func Run(db *gorm.DB, root string, seedData bool) error {
	if err := ensureMigrationTable(db); err != nil {
		return err
	}
	if err := migrateLegacyBaseline(db, root); err != nil {
		return err
	}

	for _, migration := range migrationFiles {
		if migration.Seed && !seedData {
			continue
		}
		if err := applyMigration(db, root, migration); err != nil {
			return err
		}
	}
	return nil
}

func applyMigration(db *gorm.DB, root string, migration migrationFile) error {
	path := filepath.Join(root, migration.Path)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取迁移文件 %s 失败: %w", migration.Path, err)
	}
	if len(data) == 0 {
		return fmt.Errorf("迁移文件为空: %s", migration.Path)
	}
	checksum := checksumSQL(data)

	var applied struct {
		Checksum string
	}
	result := db.Table("schema_migrations").
		Select("checksum").
		Where("version = ?", migration.Version).
		Limit(1).
		Find(&applied)
	if result.Error != nil {
		return fmt.Errorf("检查迁移 %s 失败: %w", migration.Version, result.Error)
	}
	if result.RowsAffected > 0 {
		if applied.Checksum != "" && applied.Checksum != checksum {
			return fmt.Errorf(
				"迁移 %s 校验和不匹配: 数据库=%s 文件=%s",
				migration.Version,
				applied.Checksum,
				checksum,
			)
		}
		if applied.Checksum == "" {
			if err := db.Table("schema_migrations").
				Where("version = ?", migration.Version).
				Update("checksum", checksum).Error; err != nil {
				return fmt.Errorf("回填迁移 %s 校验和失败: %w", migration.Version, err)
			}
		}
		fmt.Printf("迁移 %s 已应用，跳过\n", migration.Version)
		return nil
	}

	if err := db.Exec(string(data)).Error; err != nil {
		return fmt.Errorf("执行迁移 %s (%s) 失败: %w", migration.Version, migration.Path, err)
	}
	if err := db.Exec(
		"INSERT INTO schema_migrations (version, name, checksum, applied_at) VALUES (?, ?, ?, NOW())",
		migration.Version,
		migration.Name,
		checksum,
	).Error; err != nil {
		return fmt.Errorf("记录迁移 %s 失败: %w", migration.Version, err)
	}
	fmt.Printf("已应用迁移 %s: %s\n", migration.Version, migration.Name)
	return nil
}

// migrateLegacyBaseline 兼容旧版单一 001_bootstrap 记录。
func migrateLegacyBaseline(db *gorm.DB, root string) error {
	var legacyCount int64
	if err := db.Table("schema_migrations").
		Where("version = ?", legacyBaselineVersion).
		Count(&legacyCount).Error; err != nil {
		return fmt.Errorf("检查旧版基线失败: %w", err)
	}
	if legacyCount == 0 {
		return nil
	}

	var currentCount int64
	if err := db.Table("schema_migrations").
		Where("version = ?", "001_baseline").
		Count(&currentCount).Error; err != nil {
		return fmt.Errorf("检查新版基线失败: %w", err)
	}
	if currentCount > 0 {
		return nil
	}

	data, err := os.ReadFile(filepath.Join(root, "scripts/migrations/001_baseline.sql"))
	if err != nil {
		return fmt.Errorf("读取基线迁移失败: %w", err)
	}
	if err := db.Exec(
		"INSERT INTO schema_migrations (version, name, checksum, applied_at) VALUES (?, ?, ?, NOW())",
		"001_baseline",
		"baseline schema (imported from 001_bootstrap)",
		checksumSQL(data),
	).Error; err != nil {
		return fmt.Errorf("兼容旧版基线失败: %w", err)
	}
	fmt.Println("已将旧版 001_bootstrap 迁移记录升级为 001_baseline")
	return nil
}

func checksumSQL(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func ensureMigrationTable(db *gorm.DB) error {
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(100) NOT NULL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			checksum CHAR(64) NULL,
			applied_at DATETIME NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`).Error; err != nil {
		return err
	}

	var checksumColumnCount int64
	if err := db.Raw(`
		SELECT COUNT(*)
		FROM information_schema.columns
		WHERE table_schema = DATABASE()
		  AND table_name = 'schema_migrations'
		  AND column_name = 'checksum'
	`).Scan(&checksumColumnCount).Error; err != nil {
		return fmt.Errorf("检查迁移表结构失败: %w", err)
	}
	if checksumColumnCount == 0 {
		if err := db.Exec(
			"ALTER TABLE schema_migrations ADD COLUMN checksum CHAR(64) NULL AFTER name",
		).Error; err != nil {
			return fmt.Errorf("升级迁移表结构失败: %w", err)
		}
	}
	return nil
}
