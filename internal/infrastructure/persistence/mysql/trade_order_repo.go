package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

type TradeOrderRepositoryImpl struct {
	db *gorm.DB
}

func NewTradeOrderRepository(db *gorm.DB) persistence.TradeOrderRepository {
	return &TradeOrderRepositoryImpl{db: db}
}

func (r *TradeOrderRepositoryImpl) Create(ctx context.Context, o *entity.TradeOrder) error {
	return r.db.WithContext(ctx).Create(o).Error
}

func (r *TradeOrderRepositoryImpl) Update(ctx context.Context, o *entity.TradeOrder) error {
	return r.db.WithContext(ctx).Save(o).Error
}

func (r *TradeOrderRepositoryImpl) GetByID(ctx context.Context, id uint) (*entity.TradeOrder, error) {
	var o entity.TradeOrder
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&o).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *TradeOrderRepositoryImpl) GetPending(ctx context.Context) ([]*entity.TradeOrder, error) {
	var list []*entity.TradeOrder
	if err := r.db.WithContext(ctx).
		Where("status IN ('pending', 'partial')").
		Order("created_at ASC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *TradeOrderRepositoryImpl) GetByAccount(ctx context.Context, accountID uint) ([]*entity.TradeOrder, error) {
	var list []*entity.TradeOrder
	if err := r.db.WithContext(ctx).
		Where("account_id = ?", accountID).
		Order("created_at DESC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *TradeOrderRepositoryImpl) GetAll(ctx context.Context, status string) ([]*entity.TradeOrder, error) {
	var list []*entity.TradeOrder
	query := r.db.WithContext(ctx)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
