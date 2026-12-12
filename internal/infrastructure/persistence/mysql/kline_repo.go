package mysql

import (
	"context"
	"time"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// KLineRepositoryImpl K线数据仓储实现
type KLineRepositoryImpl struct {
	db *gorm.DB
}

// NewKLineRepository 创建K线数据仓储
func NewKLineRepository(db *gorm.DB) persistence.KLineRepository {
	return &KLineRepositoryImpl{db: db}
}

// BatchCreate 批量创建K线数据
func (r *KLineRepositoryImpl) BatchCreate(ctx context.Context, klines []*entity.StockKLine) error {
	if len(klines) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "stock_code"}, {Name: "trade_date"}},
		DoNothing: true,
	}).CreateInBatches(klines, 200).Error
}

// GetByStockCode 获取指定股票的K线数据
func (r *KLineRepositoryImpl) GetByStockCode(ctx context.Context, stockCode string, limit int) ([]*entity.StockKLine, error) {
	var klines []*entity.StockKLine
	if err := r.db.WithContext(ctx).
		Where("stock_code = ?", stockCode).
		Order("trade_date DESC").
		Limit(limit).
		Find(&klines).Error; err != nil {
		return nil, err
	}
	return klines, nil
}

// GetByDateRange 获取指定日期范围内的K线数据
func (r *KLineRepositoryImpl) GetByDateRange(ctx context.Context, stockCode string, start, end time.Time) ([]*entity.StockKLine, error) {
	var klines []*entity.StockKLine
	if err := r.db.WithContext(ctx).
		Where("stock_code = ? AND trade_date >= ? AND trade_date <= ?", stockCode, start, end).
		Order("trade_date ASC").
		Find(&klines).Error; err != nil {
		return nil, err
	}
	return klines, nil
}

// GetLatestDate 获取指定股票的最新K线日期
func (r *KLineRepositoryImpl) GetLatestDate(ctx context.Context, stockCode string) (*time.Time, error) {
	var kline entity.StockKLine
	if err := r.db.WithContext(ctx).
		Where("stock_code = ?", stockCode).
		Order("trade_date DESC").
		Select("trade_date").
		Limit(1).
		First(&kline).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &kline.TradeDate, nil
}

// DeleteByStockCode 删除指定股票的所有K线数据
func (r *KLineRepositoryImpl) DeleteByStockCode(ctx context.Context, stockCode string) error {
	return r.db.WithContext(ctx).
		Where("stock_code = ?", stockCode).
		Delete(&entity.StockKLine{}).Error
}
