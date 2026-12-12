package strategy

import (
	"context"
	"fmt"

	"github.com/shangnings/lake/internal/domain/value_object"
	"github.com/shangnings/lake/internal/infrastructure/market_data"
)

// BreakoutStrategy 突破策略
type BreakoutStrategy struct {
	marketDataSvc market_data.MarketDataService
}

// NewBreakoutStrategy 创建突破策略
func NewBreakoutStrategy(marketDataSvc market_data.MarketDataService, configJSON string) *BreakoutStrategy {
	return &BreakoutStrategy{marketDataSvc: marketDataSvc}
}

// Name 策略名称
func (s *BreakoutStrategy) Name() string {
	return "breakout"
}

// Version 策略版本
func (s *BreakoutStrategy) Version() string {
	return "1.0"
}

// Execute 执行选股
func (s *BreakoutStrategy) Execute(ctx context.Context, taskID uint64, stockIDs []string) ([]value_object.Result, error) {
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

		if len(klines) < 60 {
			continue
		}

		// 确保K线按时间从旧到新排序
		klines = reverseKlines(klines)

		score, detail := s.evaluate(klines)
		if score > 0 {
			results = append(results, value_object.Result{
				StockCode:         code,
				CalculationResult: detail,
				PeriodMatch:       "突破均线",
				Score:             roundTo(score, 4),
			})
		}
	}

	return results, nil
}

// evaluate 评估单只股票
func (s *BreakoutStrategy) evaluate(klines []market_data.KLine) (float64, string) {
	n := len(klines)

	// 计算20日均线和60日均线
	ma20 := calcSMA(klines, 20)
	ma60 := calcSMA(klines, 60)
	if ma20 == nil || ma60 == nil {
		return 0, ""
	}

	lastClose := klines[n-1].Close
	ma20Val := ma20[n-1]
	ma60Val := ma60[n-1]

	if ma20Val <= 0 || ma60Val <= 0 {
		return 0, ""
	}

	// 1. 检查收盘价是否突破20日均线（突破日收盘 > MA20的1.02倍）
	breakoutAmplitude := (lastClose - ma20Val) / ma20Val // 突破幅度（正数表示突破）
	if breakoutAmplitude <= 0.02 {
		// 突破幅度不足2%，不算有效突破
		return 0, ""
	}

	// 2. 突破前在均线下方盘整至少3日
	consolidationDays := 0
	for i := n - 2; i >= 0; i-- {
		if klines[i].Close < ma20[i] {
			consolidationDays++
		} else {
			break
		}
	}
	if consolidationDays < 3 {
		return 0, ""
	}

	// 3. 突破日放量（成交量 > 5日均量的1.2倍）
	avgVol5 := avgVolume(klines, 5)
	lastVol := float64(klines[n-1].Volume)
	volumeRatio := 1.0
	if avgVol5 > 0 {
		volumeRatio = lastVol / avgVol5
	}

	if volumeRatio < 1.2 {
		return 0, ""
	}

	// 4. 检查是否也突破60日均线（加分项）
	ma60Breakout := lastClose > ma60Val
	ma60Bonus := 0.0
	ma60Detail := ""
	if ma60Breakout {
		ma60Bonus = 0.2
		ma60Detail = "，同时突破60日均线"
	}

	// 5. 打分
	// 突破幅度 * 0.5 + 量比 * 0.3 + (60日均线突破?0.2:0)
	score := breakoutAmplitude*0.5 + volumeRatio*0.3 + ma60Bonus

	// 归一化到0-1
	if score > 1.0 {
		score = 1.0
	}
	if score < 0 {
		score = 0
	}

	detail := fmt.Sprintf("突破20日均线，突破幅度%.2f%%，盘整%d日后放量突破，量比%.2f%s",
		breakoutAmplitude*100, consolidationDays, volumeRatio, ma60Detail)

	return score, detail
}
