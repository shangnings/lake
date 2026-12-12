package main

import (
	"context"
	"fmt"
	stdlog "log"
	"os"
	"time"

	"github.com/shangnings/lake/internal/config"
	"github.com/shangnings/lake/internal/domain/entity"
	market_data "github.com/shangnings/lake/internal/infrastructure/market_data"
	"github.com/shangnings/lake/internal/infrastructure/persistence/mysql"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	gormMysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})
	log.Info().Msg("=== K线数据采集工具 ===")

	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		stdlog.Fatalf("加载配置失败: %v", err)
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
	)
	db, err := gorm.Open(gormMysql.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		stdlog.Fatalf("连接数据库失败: %v", err)
	}
	log.Info().Msg("数据库连接成功")

	if err := db.AutoMigrate(&entity.StockKLine{}); err != nil {
		stdlog.Fatalf("迁移K线表失败: %v", err)
	}
	log.Info().Msg("K线表迁移完成")

	klineRepo := mysql.NewKLineRepository(db)
	provider := market_data.NewSinaProvider()
	ctx := context.Background()

	var stocks []*entity.Stock
	if err := db.WithContext(ctx).Where("status = ?", "active").Find(&stocks).Error; err != nil {
		stdlog.Fatalf("查询股票列表失败: %v", err)
	}
	log.Info().Int("count", len(stocks)).Msg("获取到活跃股票")

	for i, stock := range stocks {
		log.Info().Str("code", stock.Code).Str("name", stock.Name).
			Int("progress", i+1).Int("total", len(stocks)).
			Msg("处理中")

		latestDate, err := klineRepo.GetLatestDate(ctx, stock.Code)
		if err != nil {
			log.Warn().Err(err).Str("code", stock.Code).Msg("查询最新日期失败，跳过")
			continue
		}

		var days int
		if latestDate == nil {
			days = 120
		} else {
			days = 10
		}

		klines, err := provider.GetKLine(ctx, stock.Code, days)
		if err != nil {
			log.Warn().Err(err).Str("code", stock.Code).Msg("获取K线数据失败，跳过")
			continue
		}

		var newKLines []*entity.StockKLine
		for _, k := range klines {
			if latestDate != nil && !k.Time.After(*latestDate) {
				continue
			}
			newKLines = append(newKLines, &entity.StockKLine{
				StockCode: stock.Code,
				TradeDate: k.Time,
				Open:      k.Open,
				High:      k.High,
				Low:       k.Low,
				Close:     k.Close,
				Volume:    k.Volume,
			})
		}

		if len(newKLines) == 0 {
			log.Info().Str("code", stock.Code).Msg("无新数据")
			continue
		}

		if err := klineRepo.BatchCreate(ctx, newKLines); err != nil {
			log.Warn().Err(err).Str("code", stock.Code).Int("count", len(newKLines)).Msg("批量插入失败")
			continue
		}
		log.Info().Str("code", stock.Code).Int("count", len(newKLines)).Time("from", newKLines[0].TradeDate).
			Time("to", newKLines[len(newKLines)-1].TradeDate).Msg("写入成功")

		time.Sleep(200 * time.Millisecond)
	}

	log.Info().Msg("K线数据采集完成")
}
