package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

type watchlistStockLookup interface {
	GetStockByCode(ctx context.Context, stockCode string) (*entity.Stock, error)
}

type WatchlistService struct {
	repo persistence.WatchlistRepository
}

func NewWatchlistService(repo persistence.WatchlistRepository) *WatchlistService {
	return &WatchlistService{repo: repo}
}

func (s *WatchlistService) List(ctx context.Context, userID string) ([]*entity.Watchlist, error) {
	return s.repo.GetAll(ctx, userID)
}

func (s *WatchlistService) Add(ctx context.Context, userID string, item *entity.Watchlist) error {
	item.UserID = userID
	item.StockCode = normalizeWatchlistStockCode(item.StockCode)
	if item.StockCode == "" {
		return fmt.Errorf("stock code is required")
	}

	if lookup, ok := s.repo.(watchlistStockLookup); ok {
		stock, err := lookup.GetStockByCode(ctx, item.StockCode)
		if err != nil {
			if code := stockCodeWithoutSuffix(item.StockCode); code != item.StockCode {
				stock, err = lookup.GetStockByCode(ctx, code)
				if err == nil {
					item.StockCode = code
				}
			}
		}
		if err == nil && stock != nil {
			item.StockCode = stock.Code
			item.StockName = stock.Name
			if strings.TrimSpace(stock.FullCode) != "" {
				item.FullCode = stock.FullCode
			}
		} else if strings.TrimSpace(item.StockName) == "" {
			return fmt.Errorf("stock not found: %s", item.StockCode)
		}
	}

	if strings.TrimSpace(item.StockName) == "" {
		return fmt.Errorf("stock name is required")
	}

	// full_code 缺失时从 stock_code 推算，兼容旧的添加调用方。
	if strings.TrimSpace(item.FullCode) == "" {
		item.FullCode = deriveFullCode(item.StockCode)
	}

	existing, err := s.repo.GetByCode(ctx, userID, item.StockCode)
	if err == nil && existing != nil {
		return nil
	}
	return s.repo.Create(ctx, item)
}

func normalizeWatchlistStockCode(stockCode string) string {
	return strings.ToUpper(strings.TrimSpace(stockCode))
}

func stockCodeWithoutSuffix(stockCode string) string {
	code := stockCode
	if index := strings.IndexByte(code, '.'); index > 0 {
		code = code[:index]
	}
	return code
}

func (s *WatchlistService) Remove(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *WatchlistService) Clear(ctx context.Context, userID string) error {
	return s.repo.DeleteAll(ctx, userID)
}
