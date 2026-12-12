package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

type SimTradeRepositoryImpl struct {
	db *gorm.DB
}

func NewSimTradeRepository(db *gorm.DB) persistence.SimTradeRepository {
	return &SimTradeRepositoryImpl{db: db}
}

func (r *SimTradeRepositoryImpl) Create(ctx context.Context, t *entity.SimTrade) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *SimTradeRepositoryImpl) GetByAccount(ctx context.Context, accountID uint) ([]*entity.SimTrade, error) {
	var list []*entity.SimTrade
	if err := r.db.WithContext(ctx).
		Where("account_id = ?", accountID).
		Order("trade_time DESC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *SimTradeRepositoryImpl) GetByOrder(ctx context.Context, orderID uint) ([]*entity.SimTrade, error) {
	var list []*entity.SimTrade
	if err := r.db.WithContext(ctx).
		Where("order_id = ?", orderID).
		Order("trade_time ASC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *SimTradeRepositoryImpl) GetAll(ctx context.Context) ([]*entity.SimTrade, error) {
	var list []*entity.SimTrade
	if err := r.db.WithContext(ctx).
		Order("trade_time DESC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
