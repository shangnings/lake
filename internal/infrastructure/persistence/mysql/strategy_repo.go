package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

type StrategyRepositoryImpl struct {
	db *gorm.DB
}

func NewStrategyRepository(db *gorm.DB) persistence.StrategyRepository {
	return &StrategyRepositoryImpl{db: db}
}

func (r *StrategyRepositoryImpl) Create(ctx context.Context, s *entity.Strategy) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *StrategyRepositoryImpl) Update(ctx context.Context, s *entity.Strategy) error {
	return r.db.WithContext(ctx).Model(&entity.Strategy{}).Where("id = ?", s.ID).Updates(map[string]interface{}{
		"code":        s.Code,
		"name":        s.Name,
		"version":     s.Version,
		"description": s.Description,
		"config_json": s.ConfigJSON,
		"formula":     s.Formula,
		"is_active":   s.IsActive,
	}).Error
}

func (r *StrategyRepositoryImpl) GetByID(ctx context.Context, id uint) (*entity.Strategy, error) {
	var s entity.Strategy
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *StrategyRepositoryImpl) GetByCode(ctx context.Context, code string) (*entity.Strategy, error) {
	var s entity.Strategy
	if err := r.db.WithContext(ctx).Where("code = ?", code).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *StrategyRepositoryImpl) GetAll(ctx context.Context) ([]*entity.Strategy, error) {
	var list []*entity.Strategy
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *StrategyRepositoryImpl) GetAllActive(ctx context.Context) ([]*entity.Strategy, error) {
	var list []*entity.Strategy
	if err := r.db.WithContext(ctx).Where("is_active = ?", true).Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
