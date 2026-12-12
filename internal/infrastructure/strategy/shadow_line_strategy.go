package strategy

import (
	"context"
	"fmt"
	"math"

	"github.com/shangnings/lake/internal/domain/value_object"
	"github.com/shangnings/lake/internal/infrastructure/market_data"
)

// ShadowLineStrategy 长下影线策略
type ShadowLineStrategy struct {
	marketDataSvc       market_data.MarketDataService
	minShadowRatio      float64
	maxUpperShadowRatio float64
	maxBodyRatio        float64
}

// NewShadowLineStrategy 创建长下影线策略
func NewShadowLineStrategy(marketDataSvc market_data.MarketDataService, configJSON string) *ShadowLineStrategy {
	return &ShadowLineStrategy{
		marketDataSvc:       marketDataSvc,
		minShadowRatio:      getFloat64(configJSON, "min_shadow_ratio", 0.5),
		maxUpperShadowRatio: getFloat64(configJSON, "max_upper_shadow_ratio", 0.3),
		maxBodyRatio:        getFloat64(configJSON, "max_body_ratio", 0.5),
	}
}

// Name 策略名称
func (s *ShadowLineStrategy) Name() string {
	return "shadow_line"
}

// Version 策略版本
func (s *ShadowLineStrategy) Version() string {
	return "1.0"
}

// Execute 执行选股
func (s *ShadowLineStrategy) Execute(ctx context.Context, taskID uint64, stockIDs []string) ([]value_object.Result, error) {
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

		for _, kline := range klines {
			isMatch, shadowRatio, upperRatio, bodyRatio := s.isShadowLine(kline)
			if isMatch {
				score := shadowRatio
				detail := fmt.Sprintf("长下影线形态，下影线占比%.2f，上影线占比%.2f，实体占比%.2f",
					shadowRatio, upperRatio, bodyRatio)
				results = append(results, value_object.Result{
					StockCode:         code,
					CalculationResult: detail,
					PeriodMatch:       "长下影线",
					Score:             roundTo(score, 4),
				})
			}
		}
	}

	return results, nil
}

// isShadowLine 判断是否为长下影线形态
func (s *ShadowLineStrategy) isShadowLine(k market_data.KLine) (bool, float64, float64, float64) {
	klineHeight := k.High - k.Low
	if klineHeight < 0.0001 {
		return false, 0, 0, 0
	}

	body := math.Abs(k.Close - k.Open)
	bodyBottom := math.Min(k.Open, k.Close)
	bodyTop := math.Max(k.Open, k.Close)
	lowerShadow := bodyBottom - k.Low
	upperShadow := k.High - bodyTop

	shadowRatio := lowerShadow / klineHeight
	upperShadowRatio := upperShadow / klineHeight
	bodyRatio := body / klineHeight

	if shadowRatio >= s.minShadowRatio && upperShadowRatio <= s.maxUpperShadowRatio && bodyRatio <= s.maxBodyRatio {
		return true, shadowRatio, upperShadowRatio, bodyRatio
	}
	return false, 0, 0, 0
}
