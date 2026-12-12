package strategy

import (
	"context"
	"fmt"
	"math"

	"github.com/shangnings/lake/internal/domain/value_object"
	"github.com/shangnings/lake/internal/infrastructure/market_data"
)

// GoldenNeedleStrategy 金针探底策略
type GoldenNeedleStrategy struct {
	marketDataSvc        market_data.MarketDataService
	minShadowToBodyRatio float64
	maxBodyRatio         float64
	volumeRatio          float64
	volumeMaDays         int
	lookbackDays         int
}

// NewGoldenNeedleStrategy 创建金针探底策略
func NewGoldenNeedleStrategy(marketDataSvc market_data.MarketDataService, configJSON string) *GoldenNeedleStrategy {
	return &GoldenNeedleStrategy{
		marketDataSvc:          marketDataSvc,
		minShadowToBodyRatio:   getFloat64(configJSON, "min_shadow_to_body_ratio", 0.8),
		maxBodyRatio:           getFloat64(configJSON, "max_body_ratio", 0.2),
		volumeRatio:            getFloat64(configJSON, "volume_ratio", 1.5),
		volumeMaDays:           getInt(configJSON, "volume_ma_days", 5),
		lookbackDays:           getInt(configJSON, "lookback_days", 9),
	}
}

// Name 策略名称
func (s *GoldenNeedleStrategy) Name() string {
	return "golden_needle"
}

// Version 策略版本
func (s *GoldenNeedleStrategy) Version() string {
	return "1.0"
}

// Execute 执行选股
func (s *GoldenNeedleStrategy) Execute(ctx context.Context, taskID uint64, stockIDs []string) ([]value_object.Result, error) {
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

		minKlines := s.lookbackDays + s.volumeMaDays + 20
		klines, err := s.marketDataSvc.GetKLine(ctx, code, minKlines)
		if err != nil {
			continue
		}

		if len(klines) < minKlines {
			continue
		}

		klines = reverseKlines(klines)

		for i := s.lookbackDays; i < len(klines); i++ {
			isMatch, shadowToBody := s.isGoldenNeedle(klines[i])
			if !isMatch {
				continue
			}
			if !s.isNewLow(klines, i) {
				continue
			}
			if !s.isVolumeEnlarged(klines, i) {
				continue
			}

			detail := fmt.Sprintf("金针探底，下影线/实体=%.2f，实体占比%.2f，量比%.2f",
				shadowToBody, s.computeBodyRatio(klines[i]),
				s.computeVolumeRatio(klines, i))

			results = append(results, value_object.Result{
				StockCode:         code,
				CalculationResult: detail,
				PeriodMatch:       "金针探底",
				Score:             roundTo(shadowToBody, 4),
			})
		}
	}

	return results, nil
}

// isGoldenNeedle 判断是否为金针探底形态
func (s *GoldenNeedleStrategy) isGoldenNeedle(k market_data.KLine) (bool, float64) {
	body := math.Abs(k.Close - k.Open)
	if body < 0.0001 {
		return false, 0
	}

	klineHeight := k.High - k.Low
	if klineHeight < 0.0001 {
		return false, 0
	}

	bodyBottom := math.Min(k.Open, k.Close)
	shadowToBody := (bodyBottom - k.Low) / body
	bodyRatio := body / klineHeight

	if shadowToBody >= s.minShadowToBodyRatio && bodyRatio <= s.maxBodyRatio {
		return true, shadowToBody
	}
	return false, 0
}

// isNewLow 判断当前K线是否为近期新低
func (s *GoldenNeedleStrategy) isNewLow(klines []market_data.KLine, index int) bool {
	if index < s.lookbackDays {
		return false
	}
	currentLow := klines[index].Low
	minLow := klines[index-s.lookbackDays].Low
	for i := index - s.lookbackDays + 1; i < index; i++ {
		if klines[i].Low < minLow {
			minLow = klines[i].Low
		}
	}
	return currentLow <= minLow
}

// isVolumeEnlarged 判断当前K线是否放量
func (s *GoldenNeedleStrategy) isVolumeEnlarged(klines []market_data.KLine, index int) bool {
	if index < s.volumeMaDays {
		return false
	}
	var sum int64 = 0
	for i := index - s.volumeMaDays; i < index; i++ {
		sum += klines[i].Volume
	}
	avgVol := float64(sum) / float64(s.volumeMaDays)
	return float64(klines[index].Volume) >= avgVol*s.volumeRatio
}

// computeBodyRatio 计算实体占比
func (s *GoldenNeedleStrategy) computeBodyRatio(k market_data.KLine) float64 {
	klineHeight := k.High - k.Low
	if klineHeight < 0.0001 {
		return 0
	}
	body := math.Abs(k.Close - k.Open)
	return body / klineHeight
}

// computeVolumeRatio 计算当前量与前N日均量的比值
func (s *GoldenNeedleStrategy) computeVolumeRatio(klines []market_data.KLine, index int) float64 {
	if index < s.volumeMaDays {
		return 0
	}
	var sum int64 = 0
	for i := index - s.volumeMaDays; i < index; i++ {
		sum += klines[i].Volume
	}
	avgVol := float64(sum) / float64(s.volumeMaDays)
	if avgVol <= 0 {
		return 0
	}
	return float64(klines[index].Volume) / avgVol
}
