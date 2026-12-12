package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type StockRepositoryImpl struct {
	db *gorm.DB
}

func NewStockRepository(db *gorm.DB) persistence.StockRepository {
	return &StockRepositoryImpl{db: db}
}

func (r *StockRepositoryImpl) Create(ctx context.Context, stock *entity.Stock) error {
	return r.db.WithContext(ctx).Create(stock).Error
}

func (r *StockRepositoryImpl) Update(ctx context.Context, stock *entity.Stock) error {
	return r.db.WithContext(ctx).Save(stock).Error
}

func (r *StockRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.Stock{}).Error
}

func (r *StockRepositoryImpl) GetByID(ctx context.Context, id uint) (*entity.Stock, error) {
	var stock entity.Stock
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&stock).Error; err != nil {
		return nil, err
	}
	return &stock, nil
}

func (r *StockRepositoryImpl) GetAll(ctx context.Context) ([]*entity.Stock, error) {
	var stocks []*entity.Stock
	if err := r.db.WithContext(ctx).Find(&stocks).Error; err != nil {
		return nil, err
	}
	return stocks, nil
}

func (r *StockRepositoryImpl) GetBySectorID(ctx context.Context, sectorID uint) ([]*entity.Stock, error) {
	var stocks []*entity.Stock
	if err := r.db.WithContext(ctx).Where("sector_id = ?", sectorID).Find(&stocks).Error; err != nil {
		return nil, err
	}
	return stocks, nil
}

func (r *StockRepositoryImpl) GetActiveBySectorID(ctx context.Context, sectorID uint) ([]*entity.Stock, error) {
	var stocks []*entity.Stock
	if err := r.db.WithContext(ctx).Where("sector_id = ? AND status = ?", sectorID, "active").Find(&stocks).Error; err != nil {
		return nil, err
	}
	return stocks, nil
}

func (r *StockRepositoryImpl) GetByMarket(ctx context.Context, markets []string) ([]*entity.Stock, error) {
	var stocks []*entity.Stock
	if err := r.db.WithContext(ctx).Where("market IN ? AND status = ?", markets, "active").Find(&stocks).Error; err != nil {
		return nil, err
	}
	return stocks, nil
}

func (r *StockRepositoryImpl) GetByCode(ctx context.Context, code string) (*entity.Stock, error) {
	var stock entity.Stock
	if err := r.db.WithContext(ctx).Where("code = ?", code).First(&stock).Error; err != nil {
		return nil, err
	}
	return &stock, nil
}

func (r *StockRepositoryImpl) Upsert(ctx context.Context, stock *entity.Stock) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		UpdateAll: true,
	}).Create(stock).Error
}

func (r *StockRepositoryImpl) BatchCreate(ctx context.Context, stocks []*entity.Stock) error {
	if len(stocks) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(stocks, 500).Error
}

func (r *StockRepositoryImpl) Truncate(ctx context.Context) error {
	return r.db.WithContext(ctx).Exec("DELETE FROM stocks").Error
}

func (r *StockRepositoryImpl) Search(ctx context.Context, keyword string) ([]*entity.Stock, error) {
	var stocks []*entity.Stock
	like := "%" + keyword + "%"
	if err := r.db.WithContext(ctx).Where("code LIKE ? OR name LIKE ? OR full_code LIKE ?", like, like, like).
		Find(&stocks).Error; err != nil {
		return nil, err
	}
	return stocks, nil
}

func (r *StockRepositoryImpl) List(ctx context.Context, keyword string, page, size int) ([]*entity.Stock, int64, error) {
	query := r.db.WithContext(ctx).Model(&entity.Stock{})
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("code LIKE ? OR name LIKE ? OR full_code LIKE ?", like, like, like)
	}
	return paginateStockQuery(query, page, size)
}

// ListByMarket 按市场分页查询股票。
func (r *StockRepositoryImpl) ListByMarket(ctx context.Context, market string, page, size int) ([]*entity.Stock, int64, error) {
	query := r.db.WithContext(ctx).Model(&entity.Stock{})
	if market != "" {
		query = query.Where("market = ?", market)
	}
	return paginateStockQuery(query, page, size)
}

func paginateStockQuery(query *gorm.DB, page, size int) ([]*entity.Stock, int64, error) {
	var stocks []*entity.Stock
	var total int64

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * size
	if err := query.Offset(offset).Limit(size).Order("code ASC").Find(&stocks).Error; err != nil {
		return nil, 0, err
	}
	return stocks, total, nil
}
