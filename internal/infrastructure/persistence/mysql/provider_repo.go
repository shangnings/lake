package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

type ProviderRepositoryImpl struct {
	db *gorm.DB
}

func NewProviderRepository(db *gorm.DB) persistence.ProviderRepository {
	return &ProviderRepositoryImpl{db: db}
}

func (r *ProviderRepositoryImpl) Create(ctx context.Context, p *entity.Provider) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *ProviderRepositoryImpl) Update(ctx context.Context, p *entity.Provider) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *ProviderRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Provider{}, id).Error
}

func (r *ProviderRepositoryImpl) GetByID(ctx context.Context, id uint) (*entity.Provider, error) {
	var p entity.Provider
	if err := r.db.WithContext(ctx).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProviderRepositoryImpl) GetAll(ctx context.Context) ([]*entity.Provider, error) {
	var providers []*entity.Provider
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&providers).Error; err != nil {
		return nil, err
	}
	return providers, nil
}

func (r *ProviderRepositoryImpl) GetActive(ctx context.Context) (*entity.Provider, error) {
	var p entity.Provider
	if err := r.db.WithContext(ctx).Where("is_active = ?", true).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProviderRepositoryImpl) GetByName(ctx context.Context, name string) (*entity.Provider, error) {
	var p entity.Provider
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProviderRepositoryImpl) DeactivateAll(ctx context.Context) error {
	return r.db.WithContext(ctx).Model(&entity.Provider{}).Where("is_active = ?", true).Update("is_active", false).Error
}
