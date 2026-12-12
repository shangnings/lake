package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

type SimOrderRepositoryImpl struct {
	db *gorm.DB
}

func NewSimOrderRepository(db *gorm.DB) persistence.SimOrderRepository {
	return &SimOrderRepositoryImpl{db: db}
}

func (r *SimOrderRepositoryImpl) Create(ctx context.Context, o *entity.SimOrder) error {
	return r.db.WithContext(ctx).Create(o).Error
}

func (r *SimOrderRepositoryImpl) Update(ctx context.Context, o *entity.SimOrder) error {
	return r.db.WithContext(ctx).Save(o).Error
}

func (r *SimOrderRepositoryImpl) GetByID(ctx context.Context, id uint) (*entity.SimOrder, error) {
	var o entity.SimOrder
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&o).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *SimOrderRepositoryImpl) GetPending(ctx context.Context) ([]*entity.SimOrder, error) {
	var list []*entity.SimOrder
	if err := r.db.WithContext(ctx).
		Where("status IN ('pending', 'partial')").
		Order("created_at ASC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *SimOrderRepositoryImpl) GetByAccount(ctx context.Context, accountID uint) ([]*entity.SimOrder, error) {
	var list []*entity.SimOrder
	if err := r.db.WithContext(ctx).
		Where("account_id = ?", accountID).
		Order("created_at DESC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *SimOrderRepositoryImpl) GetAll(ctx context.Context, status string) ([]*entity.SimOrder, error) {
	var list []*entity.SimOrder
	query := r.db.WithContext(ctx)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
