package strategy

import (
	"context"
	"fmt"

	"github.com/shangnings/lake/internal/domain/value_object"
	"github.com/shangnings/lake/internal/infrastructure/market_data"
)

// MomentumStrategy 趋势策略（连续上涨）
type MomentumStrategy struct {
	marketDataSvc market_data.MarketDataService
}

// NewMomentumStrategy 创建趋势策略
func NewMomentumStrategy(marketDataSvc market_data.MarketDataService, configJSON string) *MomentumStrategy {
	return &MomentumStrategy{marketDataSvc: marketDataSvc}
}

// Name 策略名称
func (s *MomentumStrategy) Name() string {
	return "momentum"
}

// Version 策略版本
func (s *MomentumStrategy) Version() string {
	return "1.0"
}

// Execute 执行选股
func (s *MomentumStrategy) Execute(ctx context.Context, taskID uint64, stockIDs []string) ([]value_object.Result, error) {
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
			// 单个股票获取失败，跳过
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
				PeriodMatch:       fmt.Sprintf("连续上涨"),
				Score:             roundTo(score, 4),
			})
		}
	}

	return results, nil
}

// evaluate 评估单只股票
func (s *MomentumStrategy) evaluate(klines []market_data.KLine) (float64, string) {
	n := len(klines)

	// 1. 计算连续上涨天数和累计涨幅
	consecutiveUp := 0
	cumulativeGainPct := 0.0

	for i := n - 1; i >= 1; i-- {
		prevClose := klines[i-1].Close
		if prevClose <= 0 {
			break
		}
		if klines[i].Close > prevClose {
			consecutiveUp++
			changePct := (klines[i].Close - prevClose) / prevClose * 100
			cumulativeGainPct += changePct
		} else {
			break
		}
	}

	// 至少连续3日上涨
	if consecutiveUp < 3 {
		return 0, ""
	}

	// 2. 20日均线斜率 - 检查斜率是否向上
	ma20 := calcSMA(klines, 20)
	if ma20 == nil {
		return 0, ""
	}

	// 比较最近5个交易日的MA20值来判断斜率
	ma20Now := ma20[n-1]
	ma20Before := ma20[n-6] // 5天前的MA20
	if ma20Before <= 0 {
		// 如果5天前无法计算MA20，使用最近可用的
		for j := n - 6; j >= 20; j-- {
			if ma20[j] > 0 {
				ma20Before = ma20[j]
				break
			}
		}
	}

	slopeUp := ma20Now > ma20Before

	// 3. 量能确认：最近一日成交量 > 5日均量
	avgVol5 := avgVolume(klines, 5)
	lastVol := float64(klines[n-1].Volume)
	volumeRatio := 1.0
	if avgVol5 > 0 {
		volumeRatio = lastVol / avgVol5
	}

	volumeConfirmed := lastVol > avgVol5

	// 4. 打分
	// (涨幅% * 0.4 + 连涨天数 * 0.3 + 量比 * 0.3) / 100
	rawScore := cumulativeGainPct*0.4 + float64(consecutiveUp)*0.3 + volumeRatio*0.3
	score := rawScore / 100.0

	// 如果不满足辅助条件，降低得分
	if !slopeUp || !volumeConfirmed {
		score *= 0.6
	}

	// 归一化到0-1（理论上除以100已足够，但确保不超过1）
	if score > 1.0 {
		score = 1.0
	}
	if score < 0 {
		score = 0
	}

	detail := fmt.Sprintf("连续%d日上涨，累计涨幅%.2f%%，20日均线斜率%s，量比%.2f",
		consecutiveUp, cumulativeGainPct,
		map[bool]string{true: "向上", false: "向下"}[slopeUp],
		volumeRatio)

	return score, detail
}
