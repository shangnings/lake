package service

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

type stockListByMarket interface {
	ListByMarket(ctx context.Context, market string, page, size int) ([]*entity.Stock, int64, error)
}

type SectorService struct {
	sectorRepo persistence.SectorRepository
	stockRepo  persistence.StockRepository
}

func NewSectorService(sectorRepo persistence.SectorRepository, stockRepo persistence.StockRepository) *SectorService {
	return &SectorService{sectorRepo: sectorRepo, stockRepo: stockRepo}
}

func (s *SectorService) ListSectors(ctx context.Context) ([]*entity.Sector, error) {
	return s.sectorRepo.GetAll(ctx)
}

func (s *SectorService) GetSector(ctx context.Context, id uint) (*entity.Sector, error) {
	return s.sectorRepo.GetByID(ctx, id)
}

func (s *SectorService) CreateSector(ctx context.Context, sector *entity.Sector) error {
	return s.sectorRepo.Create(ctx, sector)
}

func (s *SectorService) UpdateSector(ctx context.Context, sector *entity.Sector) error {
	return s.sectorRepo.Update(ctx, sector)
}

func (s *SectorService) DeleteSector(ctx context.Context, id uint) error {
	return s.sectorRepo.Delete(ctx, id)
}

func (s *SectorService) ListStocks(ctx context.Context) ([]*entity.Stock, error) {
	return s.stockRepo.GetAll(ctx)
}

func (s *SectorService) ListStocksPaginated(ctx context.Context, keyword string, page, size int) ([]*entity.Stock, int64, error) {
	return s.stockRepo.List(ctx, keyword, page, size)
}

func (s *SectorService) ListStocksByMarket(ctx context.Context, market string, page, size int) ([]*entity.Stock, int64, error) {
	if repo, ok := s.stockRepo.(stockListByMarket); ok {
		return repo.ListByMarket(ctx, market, page, size)
	}

	stocks, err := s.stockRepo.GetByMarket(ctx, []string{"SH", "SZ", "BJ"})
	if err != nil {
		return nil, 0, err
	}
	filtered := make([]*entity.Stock, 0, len(stocks))
	for _, stock := range stocks {
		if market == "" || stock.Market == market {
			filtered = append(filtered, stock)
		}
	}

	total := int64(len(filtered))
	offset := (page - 1) * size
	if offset >= len(filtered) {
		return []*entity.Stock{}, total, nil
	}
	end := offset + size
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end], total, nil
}

func (s *SectorService) SearchStocksPaginated(ctx context.Context, keyword string, page, size int) ([]*entity.Stock, int64, error) {
	return s.stockRepo.List(ctx, keyword, page, size)
}

func (s *SectorService) GetStock(ctx context.Context, id uint) (*entity.Stock, error) {
	return s.stockRepo.GetByID(ctx, id)
}

func (s *SectorService) CreateStock(ctx context.Context, stock *entity.Stock) error {
	return s.stockRepo.Create(ctx, stock)
}

func (s *SectorService) UpdateStock(ctx context.Context, stock *entity.Stock) error {
	return s.stockRepo.Update(ctx, stock)
}

func (s *SectorService) ManualUpdate(ctx context.Context, id uint) error {
	return nil
}
