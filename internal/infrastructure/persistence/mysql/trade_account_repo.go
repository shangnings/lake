package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

type TradeAccountRepositoryImpl struct {
	db *gorm.DB
}

func NewTradeAccountRepository(db *gorm.DB) persistence.TradeAccountRepository {
	return &TradeAccountRepositoryImpl{db: db}
}

func (r *TradeAccountRepositoryImpl) Create(ctx context.Context, a *entity.TradeAccount) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *TradeAccountRepositoryImpl) Update(ctx context.Context, a *entity.TradeAccount) error {
	return r.db.WithContext(ctx).Save(a).Error
}

func (r *TradeAccountRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.TradeAccount{}).Error
}

func (r *TradeAccountRepositoryImpl) GetByID(ctx context.Context, id uint) (*entity.TradeAccount, error) {
	var a entity.TradeAccount
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *TradeAccountRepositoryImpl) GetAll(ctx context.Context) ([]*entity.TradeAccount, error) {
	var list []*entity.TradeAccount
	if err := r.db.WithContext(ctx).Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
