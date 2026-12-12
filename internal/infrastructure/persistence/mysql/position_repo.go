package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

type PositionRepositoryImpl struct {
	db *gorm.DB
}

func NewPositionRepository(db *gorm.DB) persistence.PositionRepository {
	return &PositionRepositoryImpl{db: db}
}

func (r *PositionRepositoryImpl) Create(ctx context.Context, p *entity.Position) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *PositionRepositoryImpl) Update(ctx context.Context, p *entity.Position) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *PositionRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.Position{}).Error
}

func (r *PositionRepositoryImpl) GetByID(ctx context.Context, id uint) (*entity.Position, error) {
	var p entity.Position
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PositionRepositoryImpl) GetByStockCode(ctx context.Context, stockCode string) (*entity.Position, error) {
	var p entity.Position
	if err := r.db.WithContext(ctx).Where("stock_code = ?", stockCode).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PositionRepositoryImpl) GetHolding(ctx context.Context) ([]*entity.Position, error) {
	var list []*entity.Position
	if err := r.db.WithContext(ctx).Where("status = ?", "holding").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *PositionRepositoryImpl) GetAll(ctx context.Context, status string) ([]*entity.Position, error) {
	var list []*entity.Position
	query := r.db.WithContext(ctx)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *PositionRepositoryImpl) GetClosedPositions(ctx context.Context) ([]*entity.Position, error) {
	var list []*entity.Position
	if err := r.db.WithContext(ctx).
		Where("status IN ('stopped','closed')").
		Order("closed_at ASC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
