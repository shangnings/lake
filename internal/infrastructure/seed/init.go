package seed

import (
	"context"
	"fmt"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

// SeedInitialData 启动时初始化板块、股票、数据源
// 板块仅在表为空时初始化；股票代码表在首次启动或存在空名称时同步。
func SeedInitialData(db *gorm.DB, providerRepo persistence.ProviderRepository, fuyaoAPIKey string) error {
	// 1. 初始化板块数据（见 stock_seed.go）
	if err := SeedSectorsFromSQL(db); err != nil {
		return fmt.Errorf("板块数据初始化失败: %w", err)
	}

	// 2. 初始化股票数据（见 stock_seed.go）
	stockErr := seedStockDirectory(db, fuyaoAPIKey)
	indexErr := SeedIndicesFromSQL(db)

	// 3. 初始化并激活数据源
	providerErr := SeedProviderWithActive(db, providerRepo, fuyaoAPIKey)
	if stockErr != nil {
		return fmt.Errorf("股票数据初始化失败: %w", stockErr)
	}
	if indexErr != nil {
		return fmt.Errorf("指数数据初始化失败: %w", indexErr)
	}
	if providerErr != nil {
		return fmt.Errorf("数据源初始化失败: %w", providerErr)
	}
	return nil
}

// SeedProviderWithActive 初始化数据源并激活同花顺
func SeedProviderWithActive(db *gorm.DB, providerRepo persistence.ProviderRepository, fuyaoAPIKey string) error {
	ctx := context.Background()

	defaults := []entity.Provider{
		{Name: "sina", Label: "新浪财经", Config: "{}", IsActive: true},
		{Name: "tickflow", Label: "TickFlow", Config: `{"api_key": ""}`, IsActive: false},
		{Name: "snowball", Label: "雪球", Config: `{"token": ""}`, IsActive: false},
		{Name: "eastmoney", Label: "东方财富", Config: "{}", IsActive: false},
		{Name: "akshare", Label: "AKShare", Config: "{}", IsActive: false},
	}
	for _, p := range defaults {
		var existing entity.Provider
		if err := db.Where("name = ?", p.Name).First(&existing).Error; err != nil {
			db.Create(&p)
		}
	}

	// 处理同花顺
	var ths entity.Provider
	if err := db.Where("name = ?", "tonghuashun").First(&ths).Error; err != nil {
		ths = entity.Provider{
			Name:     "tonghuashun",
			Label:    "同花顺",
			Config:   `{"api_key": "` + fuyaoAPIKey + `"}`,
			IsActive: false,
		}
		db.Create(&ths)
	} else {
		ths.Config = `{"api_key": "` + fuyaoAPIKey + `"}`
		db.Save(&ths)
	}

	// 激活同花顺，停用其他所有
	if err := providerRepo.DeactivateAll(ctx); err != nil {
		return err
	}
	p, err := providerRepo.GetByName(ctx, "tonghuashun")
	if err != nil {
		return err
	}
	p.IsActive = true
	return providerRepo.Update(ctx, p)
}
