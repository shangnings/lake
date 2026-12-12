package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/port"
	"github.com/shangnings/lake/internal/domain/value_object"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

// StrategyExecutionService 共享策略执行核心
type StrategyExecutionService struct {
	strategyRegistry *value_object.StrategyRegistry
	stockRepo        persistence.StockRepository
	watchlistRepo    persistence.WatchlistRepository
}

func NewStrategyExecutionService(
	strategyRegistry *value_object.StrategyRegistry,
	stockRepo persistence.StockRepository,
	watchlistRepo persistence.WatchlistRepository,
) *StrategyExecutionService {
	return &StrategyExecutionService{
		strategyRegistry: strategyRegistry,
		stockRepo:        stockRepo,
		watchlistRepo:    watchlistRepo,
	}
}

func (s *StrategyExecutionService) Execute(ctx context.Context, taskID uint64, params *port.ExecuteParams) (*port.StrategyExecuteResult, error) {
	stockIDs, err := s.GetStockIDs(ctx, params.StockScope, params.SectorID, params.TargetStocks, params.ExchangeFilter)
	if err != nil {
		return nil, fmt.Errorf("获取股票列表失败: %w", err)
	}
	if len(stockIDs) == 0 {
		return &port.StrategyExecuteResult{StockCount: 0}, nil
	}

	// 解析策略ID列表（支持多策略）
	strategyIDs := []string{params.StrategyID}
	if params.StrategyIDs != "" {
		ids := strings.Split(params.StrategyIDs, ",")
		strategyIDs = make([]string, 0, len(ids))
		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id != "" {
				strategyIDs = append(strategyIDs, id)
			}
		}
	}

	var results []value_object.Result
	if len(strategyIDs) == 1 {
		strategy, ok := s.strategyRegistry.Get(strategyIDs[0])
		if !ok {
			return nil, fmt.Errorf("策略 %s 未注册", strategyIDs[0])
		}
		results, err = s.executeInParallel(ctx, strategy, taskID, stockIDs, 10)
		if err != nil {
			return nil, fmt.Errorf("策略执行失败: %w", err)
		}
	} else {
		var allResults [][]value_object.Result
		for _, sid := range strategyIDs {
			strategy, ok := s.strategyRegistry.Get(sid)
			if !ok {
				return nil, fmt.Errorf("策略 %s 未注册", sid)
			}
			r, err := s.executeInParallel(ctx, strategy, taskID, stockIDs, 10)
			if err != nil {
				return nil, fmt.Errorf("策略 %s 执行失败: %w", sid, err)
			}
			allResults = append(allResults, r)
		}
		results = combineResults(allResults, params.CombineMethod)
	}

	totalFound := len(results)
	filtered := s.FilterResults(results, params.MinScore, params.TopN)

	return &port.StrategyExecuteResult{
		Results:       filtered,
		TotalFound:    totalFound,
		FilteredCount: len(filtered),
		StockCount:    len(stockIDs),
	}, nil
}

// combineResults 多策略结果合并
func combineResults(allResults [][]value_object.Result, method string) []value_object.Result {
	if len(allResults) == 0 {
		return nil
	}
	if len(allResults) == 1 {
		return allResults[0]
	}
	switch method {
	case "intersection":
		codeCount := make(map[string]int)
		resultMap := make(map[string]value_object.Result)
		for _, results := range allResults {
			seen := make(map[string]bool)
			for _, r := range results {
				if !seen[r.StockCode] {
					codeCount[r.StockCode]++
					seen[r.StockCode] = true
				}
				existing, ok := resultMap[r.StockCode]
				if !ok || r.Score > existing.Score {
					resultMap[r.StockCode] = r
				}
			}
		}
		n := len(allResults)
		var combined []value_object.Result
		for code, count := range codeCount {
			if count == n {
				combined = append(combined, resultMap[code])
			}
		}
		return combined
	default: // "union" and "weighted" — take max score across all strategies
		resultMap := make(map[string]value_object.Result)
		for _, results := range allResults {
			for _, r := range results {
				existing, ok := resultMap[r.StockCode]
				if !ok || r.Score > existing.Score {
					resultMap[r.StockCode] = r
				}
			}
		}
		combined := make([]value_object.Result, 0, len(resultMap))
		for _, r := range resultMap {
			combined = append(combined, r)
		}
		return combined
	}
}

func (s *StrategyExecutionService) GetStockIDs(ctx context.Context, stockScope string, sectorID *uint, targetStocks string, exchangeFilter string) ([]string, error) {
	var stocks []*entity.Stock
	var err error

	if sectorID != nil && *sectorID > 0 {
		stocks, err = s.stockRepo.GetActiveBySectorID(ctx, *sectorID)
	} else if stockScope == "targets" && targetStocks != "" {
		codes := parseTargetStocks(targetStocks)
		return codes, nil
	} else if stockScope == "watchlist" {
		items, err := s.watchlistRepo.GetAll(ctx, "default")
		if err != nil {
			return nil, err
		}
		codes := make([]string, len(items))
		for i, item := range items {
			codes[i] = item.FullCode
			if codes[i] == "" {
				codes[i] = item.StockCode
			}
		}
		return filterByExchange(codes, exchangeFilter), nil
	} else if stockScope == "shsz" {
		stocks, err = s.stockRepo.GetByMarket(ctx, []string{"SH", "SZ"})
	} else if stockScope == "hk" {
		stocks, err = s.stockRepo.GetByMarket(ctx, []string{"HK"})
	} else {
		stocks, err = s.stockRepo.GetAll(ctx)
	}
	if err != nil {
		return nil, err
	}
	stocks = filterStrategyStocks(stocks)

	ids := make([]string, len(stocks))
	for i, st := range stocks {
		ids[i] = st.FullCode
		if ids[i] == "" {
			ids[i] = st.Code
		}
	}

	return filterByExchange(ids, exchangeFilter), nil
}

func filterStrategyStocks(stocks []*entity.Stock) []*entity.Stock {
	result := make([]*entity.Stock, 0, len(stocks))
	for _, stock := range stocks {
		if stock.InstrumentType == "index" {
			continue
		}
		result = append(result, stock)
	}
	return result
}

func (s *StrategyExecutionService) FilterResults(results []value_object.Result, minScore float64, topN int) []value_object.Result {
	var filtered []value_object.Result
	for _, r := range results {
		if r.Score >= minScore {
			filtered = append(filtered, r)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Score > filtered[j].Score
	})
	if topN > 0 && len(filtered) > topN {
		filtered = filtered[:topN]
	}
	return filtered
}

func (s *StrategyExecutionService) executeInParallel(ctx context.Context, strategy value_object.Strategy,
	taskID uint64, stockIDs []string, workers int) ([]value_object.Result, error) {
	total := len(stockIDs)
	if total == 0 {
		return nil, nil
	}
	batchSize := (total + workers - 1) / workers

	type batchResult struct {
		results []value_object.Result
		err     error
	}
	resultCh := make(chan batchResult, workers)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		start := i * batchSize
		end := start + batchSize
		if end > total {
			end = total
		}
		if start >= total {
			break
		}
		batch := stockIDs[start:end]
		wg.Add(1)
		go func(b []string) {
			defer wg.Done()
			r, err := strategy.Execute(ctx, taskID, b)
			resultCh <- batchResult{results: r, err: err}
		}(batch)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	var allResults []value_object.Result
	for br := range resultCh {
		if br.err != nil {
			return nil, br.err
		}
		allResults = append(allResults, br.results...)
	}
	return allResults, nil
}

func parseTargetStocks(raw string) []string {
	trimmed := strings.Trim(raw, "[]\" ")
	if trimmed == "" {
		return nil
	}
	codes := strings.Split(trimmed, ",")
	result := make([]string, 0, len(codes))
	for _, c := range codes {
		c = strings.TrimSpace(c)
		if c != "" {
			result = append(result, c)
		}
	}
	return result
}

func filterByExchange(ids []string, exchangeFilter string) []string {
	if exchangeFilter == "" {
		return ids
	}
	filters := strings.Split(exchangeFilter, ",")
	for i := range filters {
		filters[i] = "." + strings.TrimSpace(filters[i])
	}
	var result []string
	for _, id := range ids {
		for _, suffix := range filters {
			if strings.HasSuffix(id, suffix) {
				result = append(result, id)
				break
			}
		}
	}
	return result
}
