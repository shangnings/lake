package strategy

import (
	"context"
	"fmt"

	"github.com/shangnings/lake/internal/domain/value_object"
	"github.com/shangnings/lake/internal/infrastructure/market_data"
)

// ReversalStrategy 反转策略
type ReversalStrategy struct {
	marketDataSvc market_data.MarketDataService
}

// NewReversalStrategy 创建反转策略
func NewReversalStrategy(marketDataSvc market_data.MarketDataService, configJSON string) *ReversalStrategy {
	return &ReversalStrategy{marketDataSvc: marketDataSvc}
}

// Name 策略名称
func (s *ReversalStrategy) Name() string {
	return "reversal"
}

// Version 策略版本
func (s *ReversalStrategy) Version() string {
	return "1.0"
}

// Execute 执行选股
func (s *ReversalStrategy) Execute(ctx context.Context, taskID uint64, stockIDs []string) ([]value_object.Result, error) {
	var results []value_object.Result

	for _, stockID := range stockIDs {
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		default:
		}

		code := extractCode(stockID)
		if code == "" {
			continue
		}

		// 获取最近60根K线
		klines, err := s.marketDataSvc.GetKLine(ctx, code, 60)
		if err != nil {
			continue
		}

		if len(klines) < 20 {
			continue
		}

		// 确保K线按时间从旧到新排序
		klines = reverseKlines(klines)

		score, detail := s.evaluate(klines)
		if score > 0 {
			results = append(results, value_object.Result{
				StockCode:         code,
				CalculationResult: detail,
				PeriodMatch:       "RSI超卖",
				Score:             roundTo(score, 4),
			})
		}
	}

	return results, nil
}

// evaluate 评估单只股票
func (s *ReversalStrategy) evaluate(klines []market_data.KLine) (float64, string) {
	n := len(klines)
	if n < 15 {
		return 0, ""
	}

	// 1. 计算14日RSI
	rsi := calcRSI(klines, 14)
	if rsi == nil {
		return 0, ""
	}

	lastRSI := rsi[n-1]

	// RSI < 30 为超卖
	if lastRSI >= 30 {
		return 0, ""
	}

	// 2. 检查连续下跌天数（至少3日）
	downDays := 0
	for i := n - 1; i >= 1; i-- {
		if klines[i].Close < klines[i-1].Close {
			downDays++
		} else {
			break
		}
	}

	if downDays < 3 {
		return 0, ""
	}

	// 3. 最近一日收阳线（close > open）
	last := klines[n-1]
	isBullish := last.Close > last.Open
	if !isBullish {
		return 0, ""
	}

	bullishGainPct := 0.0
	if last.Open > 0 {
		bullishGainPct = (last.Close - last.Open) / last.Open * 100
	}

	// 4. 评分
	// (30 - RSI)/30 * 0.5 + 下跌天数/10 * 0.3 + (阳线涨幅% * 0.2)
	rsiScore := (30 - lastRSI) / 30.0
	downDaysScore := float64(downDays) / 10.0
	bullishScore := bullishGainPct * 0.2

	score := rsiScore*0.5 + downDaysScore*0.3 + bullishScore

	// 归一化到0-1
	if score < 0 {
		score = 0
	}
	if score > 1.0 {
		score = 1.0
	}

	detail := fmt.Sprintf("RSI=%.1f(超卖)，连续下跌%d日，收阳线涨幅%.2f%%",
		lastRSI, downDays, bullishGainPct)

	return score, detail
}
