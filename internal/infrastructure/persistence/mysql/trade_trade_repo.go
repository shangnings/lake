package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

type TradeTradeRepositoryImpl struct {
	db *gorm.DB
}

func NewTradeTradeRepository(db *gorm.DB) persistence.TradeTradeRepository {
	return &TradeTradeRepositoryImpl{db: db}
}

func (r *TradeTradeRepositoryImpl) Create(ctx context.Context, t *entity.TradeTrade) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *TradeTradeRepositoryImpl) GetByAccount(ctx context.Context, accountID uint) ([]*entity.TradeTrade, error) {
	var list []*entity.TradeTrade
	if err := r.db.WithContext(ctx).
		Where("account_id = ?", accountID).
		Order("trade_time DESC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *TradeTradeRepositoryImpl) GetByOrder(ctx context.Context, orderID uint) ([]*entity.TradeTrade, error) {
	var list []*entity.TradeTrade
	if err := r.db.WithContext(ctx).
		Where("order_id = ?", orderID).
		Order("trade_time ASC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *TradeTradeRepositoryImpl) GetAll(ctx context.Context) ([]*entity.TradeTrade, error) {
	var list []*entity.TradeTrade
	if err := r.db.WithContext(ctx).
		Order("trade_time DESC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
