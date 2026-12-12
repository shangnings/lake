package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

type SimAccountRepositoryImpl struct {
	db *gorm.DB
}

func NewSimAccountRepository(db *gorm.DB) persistence.SimAccountRepository {
	return &SimAccountRepositoryImpl{db: db}
}

func (r *SimAccountRepositoryImpl) Create(ctx context.Context, a *entity.SimAccount) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *SimAccountRepositoryImpl) Update(ctx context.Context, a *entity.SimAccount) error {
	return r.db.WithContext(ctx).Save(a).Error
}

func (r *SimAccountRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.SimAccount{}).Error
}

func (r *SimAccountRepositoryImpl) GetByID(ctx context.Context, id uint) (*entity.SimAccount, error) {
	var a entity.SimAccount
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *SimAccountRepositoryImpl) GetAll(ctx context.Context) ([]*entity.SimAccount, error) {
	var list []*entity.SimAccount
	if err := r.db.WithContext(ctx).Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
