package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gorm.io/gorm"
)

const baselineVersion = "001_bootstrap"

// Run 执行开源部署所需的幂等初始化。
func Run(db *gorm.DB, root string, seedData bool) error {
	if err := ensureMigrationTable(db); err != nil {
		return err
	}

	var count int64
	if err := db.Table("schema_migrations").Where("version = ?", baselineVersion).Count(&count).Error; err != nil {
		return fmt.Errorf("检查初始化版本失败: %w", err)
	}
	if count > 0 {
		fmt.Printf("初始化版本 %s 已存在，跳过\n", baselineVersion)
		return nil
	}

	files := []string{
		filepath.Join("scripts", "init_db.sql"),
	}
	if seedData {
		files = append(files,
			filepath.Join("data", "seed_sectors.sql"),
			filepath.Join("data", "seed_stocks.sql"),
			filepath.Join("data", "seed_indices.sql"),
		)
	}

	for _, relativePath := range files {
		path := filepath.Join(root, relativePath)
		if err := executeSQLFile(db, path); err != nil {
			return err
		}
		fmt.Printf("已执行 %s\n", relativePath)
	}

	return db.Exec(
		"INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)",
		baselineVersion,
		"baseline schema and seed data",
		time.Now(),
	).Error
}

func executeSQLFile(db *gorm.DB, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取初始化文件 %s 失败: %w", path, err)
	}
	if len(data) == 0 {
		return fmt.Errorf("初始化文件为空: %s", path)
	}
	if err := db.Exec(string(data)).Error; err != nil {
		return fmt.Errorf("执行初始化文件 %s 失败: %w", path, err)
	}
	return nil
}

func ensureMigrationTable(db *gorm.DB) error {
	return db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(100) NOT NULL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			applied_at DATETIME NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
	`).Error
}
