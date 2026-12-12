package service

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"

	market_data "github.com/shangnings/lake/internal/infrastructure/market_data"
)

// PositionStats 持仓统计
type PositionStats struct {
	TotalTrades   int     `json:"total_trades"`
	WonTrades     int     `json:"won_trades"`
	WinRate       float64 `json:"win_rate"`
	TotalProfit   float64 `json:"total_profit"`
	HoldingCount  int     `json:"holding_count"`
}

// ProfitTrendPoint 收益走势数据点
type ProfitTrendPoint struct {
	Date             string  `json:"date"`
	Profit           float64 `json:"profit"`
	CumulativeProfit float64 `json:"cumulative_profit"`
}

type PositionService struct {
	repo         persistence.PositionRepository
	marketDataSvc market_data.MarketDataService
}

func NewPositionService(repo persistence.PositionRepository, marketDataSvc market_data.MarketDataService) *PositionService {
	return &PositionService{repo: repo, marketDataSvc: marketDataSvc}
}

// Create 创建持仓记录，自动计算止损价
func (s *PositionService) Create(ctx context.Context, p *entity.Position) error {
	p.StopPrice = p.CostPrice * (1 + p.StopPercent/100)
	p.Status = "holding"
	return s.repo.Create(ctx, p)
}

// Update 更新持仓记录，重新计算止损价，重置状态为 holding
func (s *PositionService) Update(ctx context.Context, p *entity.Position) error {
	p.StopPrice = p.CostPrice * (1 + p.StopPercent/100)
	p.Status = "holding"
	p.TriggeredPrice = nil
	p.TriggeredAt = nil
	return s.repo.Update(ctx, p)
}

// Delete 删除持仓记录（改为返回错误提示用 Close 接口）
func (s *PositionService) Delete(ctx context.Context, id uint) error {
	return fmt.Errorf("请使用平仓接口操作")
}

// GetByID 获取单条持仓记录
func (s *PositionService) GetByID(ctx context.Context, id uint) (*entity.Position, error) {
	return s.repo.GetByID(ctx, id)
}

// List 获取持仓记录列表，status 为空则返回全部
func (s *PositionService) List(ctx context.Context, status string) ([]*entity.Position, error) {
	return s.repo.GetAll(ctx, status)
}

// CheckAll 检查所有持仓中记录是否触发止损
func (s *PositionService) CheckAll(ctx context.Context) {
	entries, err := s.repo.GetHolding(ctx)
	if err != nil {
		log.Error().Err(err).Msg("[Position] 获取持仓记录失败")
		return
	}

	// 批量获取所有持仓股票行情（改用 BatchQuotes 一次获取）
	codes := make([]string, 0, len(entries))
	for _, entry := range entries {
		codes = append(codes, entry.StockCode)
	}
	batchQuotes, _ := s.marketDataSvc.GetBatchQuotes(ctx, codes)
	quoteMap := make(map[string]*market_data.Quote)
	for _, bq := range batchQuotes {
		if bq.Success {
			quoteMap[bq.Ticker] = &market_data.Quote{
				Code:    bq.Ticker,
				Name:    bq.Name,
				Current: bq.Current,
				Percent: bq.Percent,
				High:    bq.High,
				Low:     bq.Low,
				Open:    bq.Open,
				Volume:  bq.Volume,
				Amount:  bq.Turnover,
			}
		}
	}

	for _, entry := range entries {
		q, ok := quoteMap[entry.StockCode]
		if !ok {
			log.Error().Err(fmt.Errorf("no quote for %s", entry.StockCode)).Msg("[Position] 获取行情失败")
			continue
		}
		if q.Current <= entry.StopPrice {
			entry.Status = "stopped"
			now := time.Now()
			entry.TriggeredPrice = &q.Current
			entry.TriggeredAt = &now
			if err := s.repo.Update(ctx, entry); err != nil {
				log.Error().Err(err).Str("stock", entry.StockCode).Msg("[Position] 更新持仓记录失败")
				continue
			}
			log.Warn().Str("stock", entry.StockCode).Float64("price", q.Current).
				Float64("stop", entry.StopPrice).Msg("[Position] 触发止损")
		}
	}
}

// Close 平仓（软删除），设置 status=closed，计算盈亏
func (s *PositionService) Close(ctx context.Context, id uint, closePrice float64, closedAt time.Time) error {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if p.Status != "holding" {
		return fmt.Errorf("只有持仓中的记录才能平仓")
	}
	profit := (closePrice - p.CostPrice) * float64(p.Shares)
	p.Status = "closed"
	p.ClosePrice = &closePrice
	p.ClosedAt = &closedAt
	p.Profit = &profit
	return s.repo.Update(ctx, p)
}

// GetStats 获取持仓统计概览
func (s *PositionService) GetStats(ctx context.Context) (*PositionStats, error) {
	// 获取所有已完成的交易（stopped + closed）
	all, err := s.repo.GetAll(ctx, "")
	if err != nil {
		return nil, err
	}

	stats := &PositionStats{}

	for _, p := range all {
		if p.Status == "holding" {
			stats.HoldingCount++
		} else if p.Status == "stopped" || p.Status == "closed" {
			stats.TotalTrades++
			if p.Profit != nil && *p.Profit > 0 {
				stats.WonTrades++
			}
			if p.Profit != nil {
				stats.TotalProfit += *p.Profit
			}
		}
	}

	if stats.TotalTrades > 0 {
		stats.WinRate = float64(stats.WonTrades) / float64(stats.TotalTrades)
	}

	return stats, nil
}

// StartCheckLoop 启动定时检查循环，每1分钟执行一次
func (s *PositionService) StartCheckLoop(ctx context.Context) {
	// 启动时先跑一次
	s.CheckAll(ctx)

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("[Position] 检查循环退出")
			return
		case <-ticker.C:
			s.CheckAll(ctx)
		}
	}
}

// GetProfitTrend 获取收益走势数据
func (s *PositionService) GetProfitTrend(ctx context.Context) ([]ProfitTrendPoint, error) {
	positions, err := s.repo.GetClosedPositions(ctx)
	if err != nil {
		return nil, err
	}

	var points []ProfitTrendPoint
	var cumulative float64

	for _, p := range positions {
		profit := 0.0
		if p.Profit != nil {
			profit = *p.Profit
		}
		cumulative += profit

		date := ""
		if p.ClosedAt != nil {
			date = p.ClosedAt.Format("2006-01-02")
		}

		points = append(points, ProfitTrendPoint{
			Date:             date,
			Profit:           profit,
			CumulativeProfit: cumulative,
		})
	}

	return points, nil
}
