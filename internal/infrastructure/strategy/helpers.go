package strategy

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/shangnings/lake/internal/infrastructure/market_data"
)

// extractCode 从股票代码中提取纯数字代码
// 输入格式: "600519.SH" 或 "600519"
func extractCode(stockCode string) string {
	code := strings.TrimSpace(stockCode)
	if idx := strings.Index(code, "."); idx > 0 {
		code = code[:idx]
	}
	if len(code) < 6 {
		return ""
	}
	return code[:6]
}

// calcSMA 计算简单移动平均线
func calcSMA(klines []market_data.KLine, period int) []float64 {
	if len(klines) < period {
		return nil
	}
	sma := make([]float64, len(klines))
	sum := 0.0
	for i := 0; i < len(klines); i++ {
		sum += klines[i].Close
		if i >= period-1 {
			if i >= period {
				sum -= klines[i-period].Close
			}
			sma[i] = sum / float64(period)
		} else {
			sma[i] = 0 // 不足以计算
		}
	}
	return sma
}

// calcRSI 计算相对强弱指标 (14日)
func calcRSI(klines []market_data.KLine, period int) []float64 {
	if len(klines) < period+1 {
		return nil
	}

	rsi := make([]float64, len(klines))

	// 计算每日价格变化
	gains := make([]float64, len(klines))
	losses := make([]float64, len(klines))
	for i := 1; i < len(klines); i++ {
		diff := klines[i].Close - klines[i-1].Close
		if diff > 0 {
			gains[i] = diff
		} else {
			losses[i] = -diff
		}
	}

	// 初始平均涨幅和平均跌幅
	avgGain := 0.0
	avgLoss := 0.0
	for i := 1; i <= period; i++ {
		avgGain += gains[i]
		avgLoss += losses[i]
	}
	avgGain /= float64(period)
	avgLoss /= float64(period)

	// 第一个RSI值
	if avgLoss == 0 {
		rsi[period] = 100
	} else {
		rs := avgGain / avgLoss
		rsi[period] = 100 - (100 / (1 + rs))
	}

	// 后续RSI使用平滑计算
	for i := period + 1; i < len(klines); i++ {
		avgGain = (avgGain*float64(period-1) + gains[i]) / float64(period)
		avgLoss = (avgLoss*float64(period-1) + losses[i]) / float64(period)
		if avgLoss == 0 {
			rsi[i] = 100
		} else {
			rs := avgGain / avgLoss
			rsi[i] = 100 - (100 / (1 + rs))
		}
	}

	return rsi
}

// lastN 获取K线切片最后N个元素
func lastN(klines []market_data.KLine, n int) []market_data.KLine {
	if n <= 0 {
		return nil
	}
	if n >= len(klines) {
		return klines
	}
	return klines[len(klines)-n:]
}

// reverseKlines 反转K线切片（东方财富返回的顺序是从旧到新，保持不变即可）
func reverseKlines(klines []market_data.KLine) []market_data.KLine {
	reversed := make([]market_data.KLine, len(klines))
	copy(reversed, klines)
	sort.Slice(reversed, func(i, j int) bool {
		return reversed[i].Time.Before(reversed[j].Time)
	})
	return reversed
}

// avgVolume 计算最近N日的平均成交量
func avgVolume(klines []market_data.KLine, n int) float64 {
	if len(klines) < n {
		n = len(klines)
	}
	if n == 0 {
		return 0
	}
	sum := int64(0)
	for i := len(klines) - n; i < len(klines); i++ {
		sum += klines[i].Volume
	}
	return float64(sum) / float64(n)
}

// roundTo 将浮点数保留指定位数小数
func roundTo(f float64, places int) float64 {
	pow := 1.0
	for i := 0; i < places; i++ {
		pow *= 10
	}
	return float64(int(f*pow+0.5)) / pow
}

// calcEMA 计算指数移动平均线
func calcEMA(klines []market_data.KLine, period int) []float64 {
	if len(klines) < 1 {
		return nil
	}
	multiplier := 2.0 / float64(period+1)
	ema := make([]float64, len(klines))
	ema[0] = klines[0].Close
	for i := 1; i < len(klines); i++ {
		ema[i] = (klines[i].Close-ema[i-1])*multiplier + ema[i-1]
	}
	return ema
}

// calcEMAFromValues 计算浮点数切片的指数移动平均线
func calcEMAFromValues(values []float64, period int) []float64 {
	if len(values) < 1 {
		return nil
	}
	multiplier := 2.0 / float64(period+1)
	ema := make([]float64, len(values))
	ema[0] = values[0]
	for i := 1; i < len(values); i++ {
		ema[i] = (values[i]-ema[i-1])*multiplier + ema[i-1]
	}
	return ema
}

// calcMACD 计算MACD指标
// 返回 DIF, DEA, MACD柱状图
func calcMACD(klines []market_data.KLine, fastPeriod, slowPeriod, signalPeriod int) (dif, dea, macdHist []float64) {
	if len(klines) < 1 {
		return nil, nil, nil
	}

	fastEMA := calcEMA(klines, fastPeriod)
	slowEMA := calcEMA(klines, slowPeriod)
	if fastEMA == nil || slowEMA == nil {
		return nil, nil, nil
	}

	dif = make([]float64, len(klines))
	for i := 0; i < len(klines); i++ {
		dif[i] = fastEMA[i] - slowEMA[i]
	}

	dea = calcEMAFromValues(dif, signalPeriod)
	if dea == nil {
		return nil, nil, nil
	}

	macdHist = make([]float64, len(klines))
	for i := 0; i < len(klines); i++ {
		macdHist[i] = (dif[i] - dea[i]) * 2
	}

	return dif, dea, macdHist
}

// minInSlice 返回浮点数切片中的最小值
func minInSlice(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	minVal := values[0]
	for _, v := range values[1:] {
		if v < minVal {
			minVal = v
		}
	}
	return minVal
}

// maxInSlice 返回浮点数切片中的最大值
func maxInSlice(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	maxVal := values[0]
	for _, v := range values[1:] {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

// avgInSlice 返回浮点数切片的平均值
func avgInSlice(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// getFloat64 reads a float64 from a JSON string, returns default if missing/invalid
func getFloat64(jsonStr string, key string, defaultVal float64) float64 {
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &m); err != nil {
		return defaultVal
	}
	v, ok := m[key]
	if !ok {
		return defaultVal
	}
	f, ok := v.(float64)
	if !ok {
		return defaultVal
	}
	return f
}

// getInt reads an int from a JSON string, returns default if missing/invalid
func getInt(jsonStr string, key string, defaultVal int) int {
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &m); err != nil {
		return defaultVal
	}
	v, ok := m[key]
	if !ok {
		return defaultVal
	}
	f, ok := v.(float64)
	if !ok {
		return defaultVal
	}
	return int(f)
}

// getBool reads a bool from a JSON string, returns default if missing/invalid
func getBool(jsonStr string, key string, defaultVal bool) bool {
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &m); err != nil {
		return defaultVal
	}
	v, ok := m[key]
	if !ok {
		return defaultVal
	}
	b, ok := v.(bool)
	if !ok {
		return defaultVal
	}
	return b
}
