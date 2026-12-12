package seed

import (
	"fmt"
	"os"
	"path/filepath"

	"gorm.io/gorm"
)

// SeedIndicesFromSQL 幂等写入核心指数初始化数据。
func SeedIndicesFromSQL(db *gorm.DB) error {
	sqlPath := filepath.Join(dataDir, "seed_indices.sql")
	sqlData, err := os.ReadFile(sqlPath)
	if err != nil {
		return fmt.Errorf("读取指数种子文件失败: %w", err)
	}
	if len(sqlData) == 0 {
		return fmt.Errorf("指数种子数据文件为空: %s", sqlPath)
	}
	if err := db.Exec(string(sqlData)).Error; err != nil {
		return fmt.Errorf("执行指数种子SQL失败: %w", err)
	}
	return nil
}
