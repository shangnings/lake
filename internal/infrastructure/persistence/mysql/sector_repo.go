package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

// SectorRepositoryImpl 板块仓储实现
type SectorRepositoryImpl struct {
	db *gorm.DB
}

// NewSectorRepository 创建板块仓储
func NewSectorRepository(db *gorm.DB) persistence.SectorRepository {
	return &SectorRepositoryImpl{db: db}
}

// Create 创建板块
func (r *SectorRepositoryImpl) Create(ctx context.Context, sector *entity.Sector) error {
	return r.db.WithContext(ctx).Create(sector).Error
}

// Update 更新板块
func (r *SectorRepositoryImpl) Update(ctx context.Context, sector *entity.Sector) error {
	return r.db.WithContext(ctx).Save(sector).Error
}

// Delete 删除板块
func (r *SectorRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.Sector{}).Error
}

// GetByID 根据 ID 获取板块
func (r *SectorRepositoryImpl) GetByID(ctx context.Context, id uint) (*entity.Sector, error) {
	var sector entity.Sector
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&sector).Error; err != nil {
		return nil, err
	}
	return &sector, nil
}

// GetAll 获取所有板块
func (r *SectorRepositoryImpl) GetAll(ctx context.Context) ([]*entity.Sector, error) {
	var sectors []*entity.Sector
	if err := r.db.WithContext(ctx).Find(&sectors).Error; err != nil {
		return nil, err
	}
	return sectors, nil
}

// GetByType 根据类型获取板块
func (r *SectorRepositoryImpl) GetByType(ctx context.Context, sectorType string) ([]*entity.Sector, error) {
	var sectors []*entity.Sector
	if err := r.db.WithContext(ctx).Where("type = ?", sectorType).Find(&sectors).Error; err != nil {
		return nil, err
	}
	return sectors, nil
}
