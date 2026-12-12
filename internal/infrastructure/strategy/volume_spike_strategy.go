package strategy

import (
	"context"
	"fmt"
	"math"

	"github.com/shangnings/lake/internal/domain/value_object"
	"github.com/shangnings/lake/internal/infrastructure/market_data"
)

// VolumeSpikeStrategy 放量检测策略
type VolumeSpikeStrategy struct {
	marketDataSvc market_data.MarketDataService
	volumeRatio   float64
}

// NewVolumeSpikeStrategy 创建放量检测策略
func NewVolumeSpikeStrategy(marketDataSvc market_data.MarketDataService, configJSON string) *VolumeSpikeStrategy {
	return &VolumeSpikeStrategy{
		marketDataSvc: marketDataSvc,
		volumeRatio:   getFloat64(configJSON, "volume_ratio", 1.2),
	}
}

// Name 策略名称
func (s *VolumeSpikeStrategy) Name() string {
	return "simple_volume_spike"
}

// Version 策略版本
func (s *VolumeSpikeStrategy) Version() string {
	return "1.0"
}

// Execute 执行选股
func (s *VolumeSpikeStrategy) Execute(ctx context.Context, taskID uint64, stockIDs []string) ([]value_object.Result, error) {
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

		klines, err := s.marketDataSvc.GetKLine(ctx, code, 60)
		if err != nil {
			continue
		}

		if len(klines) < 2 {
			continue
		}

		klines = reverseKlines(klines)

		score, detail := s.evaluate(klines)
		if score > 0 {
			results = append(results, value_object.Result{
				StockCode:         code,
				CalculationResult: detail,
				PeriodMatch:       "放量",
				Score:             roundTo(score, 4),
			})
		}
	}

	return results, nil
}

// evaluate 评估单只股票
func (s *VolumeSpikeStrategy) evaluate(klines []market_data.KLine) (float64, string) {
	n := len(klines)
	last := klines[n-1]
	prev := klines[n-2]

	klineHeight := last.High - last.Low
	if klineHeight < 0.0001 || prev.Volume <= 0 {
		return 0, ""
	}

	body := math.Abs(last.Close - last.Open)
	bodyRatio := body / klineHeight

	currentVol := float64(last.Volume)
	prevVol := float64(prev.Volume)
	volChangeRatio := currentVol / prevVol

	// 成交量放大条件：当前量/前量 >= 实体占比 * 量比阈值
	if volChangeRatio < bodyRatio*s.volumeRatio {
		return 0, ""
	}

	spikeRatio := currentVol / (prevVol * bodyRatio)

	detail := fmt.Sprintf("放量检测，量比%.2f，实体占比%.2f，成交额比%.2f",
		spikeRatio, bodyRatio, volChangeRatio)

	return spikeRatio, detail
}
