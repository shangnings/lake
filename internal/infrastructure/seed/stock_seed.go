package seed

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/shangnings/lake/internal/domain/entity"
	"gorm.io/gorm"
)

var dataDir = "data"

// SeedSectorsFromSQL 从 SQL dump 文件初始化板块数据
func SeedSectorsFromSQL(db *gorm.DB) error {
	var count int64
	if err := db.Model(&entity.Sector{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	fmt.Println("尝试从种子文件加载板块数据...")

	sqlPath := filepath.Join(dataDir, "seed_sectors.sql")
	sqlData, err := os.ReadFile(sqlPath)
	if err != nil {
		return fmt.Errorf("读取板块种子文件失败: %w", err)
	}
	if len(sqlData) == 0 {
		return fmt.Errorf("板块种子数据文件为空: %s", sqlPath)
	}

	if err := db.Exec(string(sqlData)).Error; err != nil {
		return fmt.Errorf("执行板块种子SQL失败: %w", err)
	}

	return nil
}

// SeedStocksFromSQL 从 SQL 种子文件初始化股票数据。
// SQL 文件不可用时回退到内置的具名股票，避免写入空名称股票。
func SeedStocksFromSQL(db *gorm.DB) error {
	var count int64
	if err := db.Model(&entity.Stock{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	fmt.Println("尝试从种子文件加载股票数据...")

	if err := executeStockSeedSQL(db); err != nil {
		fmt.Printf("加载股票种子文件失败，使用内置种子: %v\n", err)
		return seedBuiltInStocks(db)
	}

	if err := db.Model(&entity.Stock{}).Count(&count).Error; err != nil {
		return fmt.Errorf("统计股票种子数据失败: %w", err)
	}
	fmt.Printf("  股票种子: 成功插入 %d 只\n", count)
	return nil
}

func executeStockSeedSQL(db *gorm.DB) error {
	sqlPath := filepath.Join(dataDir, "seed_stocks.sql")
	sqlData, err := os.ReadFile(sqlPath)
	if err != nil {
		return fmt.Errorf("读取股票种子文件失败: %w", err)
	}
	if len(sqlData) == 0 {
		return fmt.Errorf("股票种子数据文件为空: %s", sqlPath)
	}

	if err := db.Transaction(func(tx *gorm.DB) error {
		return tx.Exec(string(sqlData)).Error
	}); err != nil {
		return fmt.Errorf("执行股票种子SQL失败: %w", err)
	}
	return nil
}

func backfillStocksFromSQL(db *gorm.DB) error {
	if err := executeStockSeedSQL(db); err != nil {
		return err
	}
	return db.Where("name IS NULL OR TRIM(name) = ''").Delete(&entity.Stock{}).Error
}

func seedBuiltInStocks(db *gorm.DB) error {
	stocks := SeedStocks()
	if len(stocks) == 0 {
		return fmt.Errorf("种子数据为空")
	}

	// 分批写入（每批500条）
	for i := 0; i < len(stocks); i += 500 {
		end := i + 500
		if end > len(stocks) {
			end = len(stocks)
		}
		if err := db.Create(stocks[i:end]).Error; err != nil {
			return fmt.Errorf("写入股票数据失败: %w", err)
		}
	}

	fmt.Printf("  股票种子: 成功插入 %d 只\n", len(stocks))
	return nil
}

// GenerateSeedStocks 从代码段范围生成股票代码骨架。
// 该函数不提供股票名称，调用方写入数据库前必须补全名称。
func GenerateSeedStocks() []entity.Stock {
	var stocks []entity.Stock

	ranges := GetStockRanges()
	for _, r := range ranges {
		for i := r.Start; i <= r.End; i++ {
			code := fmt.Sprintf("%s%04d", r.Prefix, i)
			fullCode := code + "." + r.Exchange

			stock := entity.Stock{
				Code:           code,
				FullCode:       fullCode,
				Name:           "",
				NameEn:         "",
				Region:         "CN",
				InstrumentType: "stock",
				Status:         "active",
				Market:         r.Exchange,
			}
			stocks = append(stocks, stock)
		}
	}

	return stocks
}
