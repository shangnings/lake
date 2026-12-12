package strategy

import (
	"context"
	"fmt"
	"math"

	"github.com/shangnings/lake/internal/domain/value_object"
	"github.com/shangnings/lake/internal/infrastructure/market_data"
)

// MACDDivergenceStrategy MACD底背离策略
type MACDDivergenceStrategy struct {
	marketDataSvc         market_data.MarketDataService
	fastPeriod            int
	slowPeriod            int
	signalPeriod          int
	lookbackDays          int
	requireGoldenCross    bool
	requireVolumeSpike    bool
	volumeRatioThreshold  float64
	volumeMaDays          int
	minDivergenceStrength float64
}

// NewMACDDivergenceStrategy 创建MACD底背离策略
func NewMACDDivergenceStrategy(marketDataSvc market_data.MarketDataService, configJSON string) *MACDDivergenceStrategy {
	return &MACDDivergenceStrategy{
		marketDataSvc:         marketDataSvc,
		fastPeriod:            getInt(configJSON, "fast_period", 12),
		slowPeriod:            getInt(configJSON, "slow_period", 26),
		signalPeriod:          getInt(configJSON, "signal_period", 9),
		lookbackDays:          getInt(configJSON, "lookback_days", 10),
		requireGoldenCross:    getBool(configJSON, "require_golden_cross", false),
		requireVolumeSpike:    getBool(configJSON, "require_volume_spike", false),
		volumeRatioThreshold:  getFloat64(configJSON, "volume_ratio_threshold", 1.5),
		volumeMaDays:          getInt(configJSON, "volume_ma_days", 5),
		minDivergenceStrength: getFloat64(configJSON, "min_divergence_strength", 0.01),
	}
}

// Name 策略名称
func (s *MACDDivergenceStrategy) Name() string {
	return "macd_divergence"
}

// Version 策略版本
func (s *MACDDivergenceStrategy) Version() string {
	return "1.0"
}

// Execute 执行选股
func (s *MACDDivergenceStrategy) Execute(ctx context.Context, taskID uint64, stockIDs []string) ([]value_object.Result, error) {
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

		minKlines := s.slowPeriod + s.lookbackDays + s.volumeMaDays + 10
		klines, err := s.marketDataSvc.GetKLine(ctx, code, minKlines)
		if err != nil {
			continue
		}

		if len(klines) < minKlines {
			continue
		}

		klines = reverseKlines(klines)

		dif, dea, macdHist := calcMACD(klines, s.fastPeriod, s.slowPeriod, s.signalPeriod)
		if dif == nil || dea == nil || macdHist == nil {
			continue
		}

		startIdx := s.slowPeriod + 5
		if startIdx >= len(klines) {
			continue
		}

		for i := startIdx; i < len(klines); i++ {
			score, detail := s.checkBottomDivergence(klines, dif, dea, macdHist, i)
			if score > 0 {
				results = append(results, value_object.Result{
					StockCode:         code,
					CalculationResult: detail,
					PeriodMatch:       "MACD底背离",
					Score:             roundTo(score, 4),
				})
			}
		}
	}

	return results, nil
}

// checkBottomDivergence 检查底背离
func (s *MACDDivergenceStrategy) checkBottomDivergence(klines []market_data.KLine, dif, dea, macdHist []float64, index int) (float64, string) {
	if index < s.lookbackDays {
		return 0, ""
	}

	pastIdx := index - s.lookbackDays

	currentLow := klines[index].Low
	pastLow := klines[pastIdx].Low
	currentDIF := dif[index]
	pastDIF := dif[pastIdx]

	// 价格新低但DIF未新低
	priceLower := currentLow < pastLow
	difHigher := currentDIF > pastDIF
	difBelowZero := currentDIF < 0

	if !priceLower || !difHigher || !difBelowZero {
		return 0, ""
	}

	// 背离强度
	absPastDIF := math.Abs(pastDIF)
	if absPastDIF < 0.0001 {
		return 0, ""
	}
	divergenceStrength := (currentDIF - pastDIF) / absPastDIF
	if divergenceStrength < s.minDivergenceStrength {
		return 0, ""
	}

	// 可选条件：MACD金叉
	goldenCross := false
	if s.requireGoldenCross {
		goldenCross = s.checkGoldenCross(dif, dea, index)
		if !goldenCross {
			return 0, ""
		}
	}

	// 可选条件：放量
	volumeSpike := false
	if s.requireVolumeSpike {
		volumeSpike = s.checkVolumeSpike(klines, index)
		if !volumeSpike {
			return 0, ""
		}
	}

	priceChangeRatio := (currentLow - pastLow) / pastLow * 100
	difChangeRatio := (currentDIF - pastDIF) / absPastDIF * 100

	volRatio := 0.0
	if s.requireVolumeSpike && s.volumeMaDays > 0 {
		volRatio = s.computeVolRatio(klines, index)
	}

	detail := fmt.Sprintf("MACD底背离 前低=%.2f 现低=%.2f(%.2f%%) 前DIF=%.4f 现DIF=%.4f(%.2f%%) 强度=%.4f",
		pastLow, currentLow, priceChangeRatio,
		pastDIF, currentDIF, difChangeRatio,
		divergenceStrength)

	if goldenCross {
		detail += " MACD金叉"
	}
	if volRatio > 0 {
		detail += fmt.Sprintf(" 量比=%.2f", volRatio)
	}

	return divergenceStrength, detail
}

// checkGoldenCross 判断MACD金叉（DIF上穿DEA）
func (s *MACDDivergenceStrategy) checkGoldenCross(dif, dea []float64, index int) bool {
	if index < 1 {
		return dif[index] > dea[index]
	}
	return dif[index] > dea[index] && dif[index-1] <= dea[index-1]
}

// checkVolumeSpike 判断是否放量
func (s *MACDDivergenceStrategy) checkVolumeSpike(klines []market_data.KLine, index int) bool {
	if index < s.volumeMaDays {
		return false
	}

	var sum int64 = 0
	for i := index - s.volumeMaDays; i < index; i++ {
		sum += klines[i].Volume
	}
	avgVol := float64(sum) / float64(s.volumeMaDays)
	if avgVol <= 0 {
		return false
	}
	return float64(klines[index].Volume) >= avgVol*s.volumeRatioThreshold
}

// computeVolRatio 计算成交量比值
func (s *MACDDivergenceStrategy) computeVolRatio(klines []market_data.KLine, index int) float64 {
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
