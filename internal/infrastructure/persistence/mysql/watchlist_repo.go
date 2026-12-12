package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

type WatchlistRepositoryImpl struct {
	db *gorm.DB
}

func NewWatchlistRepository(db *gorm.DB) persistence.WatchlistRepository {
	return &WatchlistRepositoryImpl{db: db}
}

func (r *WatchlistRepositoryImpl) Create(ctx context.Context, item *entity.Watchlist) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *WatchlistRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.Watchlist{}).Error
}

func (r *WatchlistRepositoryImpl) DeleteAll(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&entity.Watchlist{}).Error
}

func (r *WatchlistRepositoryImpl) GetAll(ctx context.Context, userID string) ([]*entity.Watchlist, error) {
	var items []*entity.Watchlist
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("added_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *WatchlistRepositoryImpl) GetByCode(ctx context.Context, userID string, stockCode string) (*entity.Watchlist, error) {
	var item entity.Watchlist
	if err := r.db.WithContext(ctx).Where("user_id = ? AND stock_code = ?", userID, stockCode).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *WatchlistRepositoryImpl) GetStockByCode(ctx context.Context, stockCode string) (*entity.Stock, error) {
	var stock entity.Stock
	if err := r.db.WithContext(ctx).Where("code = ?", stockCode).First(&stock).Error; err != nil {
		return nil, err
	}
	return &stock, nil
}
