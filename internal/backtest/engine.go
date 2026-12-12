package backtest

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/shangnings/lake/internal/infrastructure/market_data"
)

// 常见A股列表（沪深300成分股及主要龙头股），用于随机抽样
var defaultStockPool = []string{
	"600519", "000858", "600036", "601318", "000333", "600276", "600887",
	"600900", "601166", "000001", "600030", "601398", "601939", "600028",
	"601857", "600585", "002415", "000725", "600104", "000651", "002304",
	"600690", "000002", "600016", "601328", "600000", "002142", "601288",
	"601668", "600048", "000069", "002007", "600196", "000538", "600809",
	"000568", "002714", "300750", "002475", "000063", "600703", "002230",
	"300124", "002241", "600309", "000100", "002236", "002456", "300433",
	"002352", "002602", "002466", "300059", "300498", "601012", "601899",
	"603259", "600745", "688981", "601728", "600941", "601225", "601088",
	"600438", "002129", "002371", "300274", "300760", "002812", "002920",
	"300015", "300122", "300347", "300413", "300450", "300661", "300782",
	"601766", "600031", "000157", "002050", "600150", "601989", "600893",
	"002013", "600760", "600862", "000768", "002179", "300699", "600118",
	"002025", "600685", "601615", "600905", "601985", "600011", "600023",
	"600025", "600886", "600795", "601016", "601985", "003816", "600170",
	"601390", "601618", "601800", "601186", "601669", "600340", "001979",
}

// extractCode 从股票代码中提取纯数字代码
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

// sortKLinesAsc 按时间升序排列K线
func sortKLinesAsc(klines []market_data.KLine) []market_data.KLine {
	sorted := make([]market_data.KLine, len(klines))
	copy(sorted, klines)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Time.Before(sorted[j].Time)
	})
	return sorted
}

// ---------------------------------------------------------------------------
// 技术指标函数（从 strategy/helpers.go 复制）
// ---------------------------------------------------------------------------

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
			sma[i] = 0
		}
	}
	return sma
}

// calcRSI 计算相对强弱指标
func calcRSI(klines []market_data.KLine, period int) []float64 {
	if len(klines) < period+1 {
		return nil
	}

	rsi := make([]float64, len(klines))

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

	avgGain := 0.0
	avgLoss := 0.0
	for i := 1; i <= period; i++ {
		avgGain += gains[i]
		avgLoss += losses[i]
	}
	avgGain /= float64(period)
	avgLoss /= float64(period)

	if avgLoss == 0 {
		rsi[period] = 100
	} else {
		rs := avgGain / avgLoss
		rsi[period] = 100 - (100 / (1 + rs))
	}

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

// ---------------------------------------------------------------------------
// 策略评估函数（从各策略文件复制 evaluate 逻辑）
// ---------------------------------------------------------------------------

// evaluateMomentum 评估动量策略
func evaluateMomentum(klines []market_data.KLine) (float64, string) {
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

	if consecutiveUp < 3 {
		return 0, ""
	}

	// 2. 20日均线斜率
	ma20 := calcSMA(klines, 20)
	if ma20 == nil {
		return 0, ""
	}

	ma20Now := ma20[n-1]
	ma20Before := ma20[n-6]
	if ma20Before <= 0 {
		for j := n - 6; j >= 20; j-- {
			if ma20[j] > 0 {
				ma20Before = ma20[j]
				break
			}
		}
	}

	slopeUp := ma20Now > ma20Before

	// 3. 量能确认
	avgVol5 := avgVolume(klines, 5)
	lastVol := float64(klines[n-1].Volume)
	volumeRatio := 1.0
	if avgVol5 > 0 {
		volumeRatio = lastVol / avgVol5
	}
	volumeConfirmed := lastVol > avgVol5

	// 4. 打分
	rawScore := cumulativeGainPct*0.4 + float64(consecutiveUp)*0.3 + volumeRatio*0.3
	score := rawScore / 100.0

	if !slopeUp || !volumeConfirmed {
		score *= 0.6
	}

	if score > 1.0 {
		score = 1.0
	}
	if score < 0 {
		score = 0
	}

	slope := "向下"
	if slopeUp {
		slope = "向上"
	}
	detail := fmt.Sprintf("连续%d日上涨，累计涨幅%.2f%%，20日均线斜率%s，量比%.2f",
		consecutiveUp, cumulativeGainPct, slope, volumeRatio)

	return score, detail
}

// evaluateBreakout 评估突破策略
func evaluateBreakout(klines []market_data.KLine) (float64, string) {
	n := len(klines)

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

	// 1. 突破20日均线（突破幅度 > 2%）
	breakoutAmplitude := (lastClose - ma20Val) / ma20Val
	if breakoutAmplitude <= 0.02 {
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

	// 3. 放量
	avgVol5 := avgVolume(klines, 5)
	lastVol := float64(klines[n-1].Volume)
	volumeRatio := 1.0
	if avgVol5 > 0 {
		volumeRatio = lastVol / avgVol5
	}
	if volumeRatio < 1.2 {
		return 0, ""
	}

	// 4. 60日均线加分
	ma60Breakout := lastClose > ma60Val
	ma60Bonus := 0.0
	ma60Detail := ""
	if ma60Breakout {
		ma60Bonus = 0.2
		ma60Detail = "，同时突破60日均线"
	}

	// 5. 打分
	score := breakoutAmplitude*0.5 + volumeRatio*0.3 + ma60Bonus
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

// evaluateReversal 评估反转策略
func evaluateReversal(klines []market_data.KLine) (float64, string) {
	n := len(klines)
	if n < 15 {
		return 0, ""
	}

	// 1. RSI超卖
	rsi := calcRSI(klines, 14)
	if rsi == nil {
		return 0, ""
	}

	lastRSI := rsi[n-1]
	if lastRSI >= 30 {
		return 0, ""
	}

	// 2. 连续下跌天数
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

	// 3. 最近一日收阳线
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
	rsiScore := (30 - lastRSI) / 30.0
	downDaysScore := float64(downDays) / 10.0
	bullishScore := bullishGainPct * 0.2

	score := rsiScore*0.5 + downDaysScore*0.3 + bullishScore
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

// evaluateByStrategy 根据策略名称调用对应的评估函数
func evaluateByStrategy(name string, klines []market_data.KLine) (float64, string) {
	switch name {
	case "momentum":
		return evaluateMomentum(klines)
	case "breakout":
		return evaluateBreakout(klines)
	case "reversal":
		return evaluateReversal(klines)
	default:
		return 0, ""
	}
}

// ---------------------------------------------------------------------------
// 核心回测逻辑
// ---------------------------------------------------------------------------

// RunBacktest 执行回测
func RunBacktest(cfg *BacktestConfig) (*BacktestResult, error) {
	if cfg == nil {
		cfg = &BacktestConfig{}
	}

	// 设置默认值
	if cfg.StrategyName == "" {
		cfg.StrategyName = "reversal"
	}
	if cfg.ForwardDays <= 0 {
		cfg.ForwardDays = 5
	}
	if cfg.MaxKLines <= 0 {
		cfg.MaxKLines = 200
	}
	if cfg.StartDate == "" {
		cfg.StartDate = time.Now().AddDate(0, -3, 0).Format("2006-01-02")
	}
	if cfg.EndDate == "" {
		cfg.EndDate = time.Now().Format("2006-01-02")
	}

	// 解析日期范围
	startDate, err := time.Parse("2006-01-02", cfg.StartDate)
	if err != nil {
		return nil, fmt.Errorf("解析开始日期失败: %w", err)
	}
	endDate, err := time.Parse("2006-01-02", cfg.EndDate)
	if err != nil {
		return nil, fmt.Errorf("解析结束日期失败: %w", err)
	}

	// 确定股票池
	stockPool := cfg.StockPool
	if len(stockPool) == 0 {
		// 从默认池中随机选100只
		stockPool = selectRandomStocks(defaultStockPool, 100)
	}

	// 创建行情数据提供者
	provider := market_data.NewSinaProvider()
	ctx := context.Background()

	// 第一步：对所有股票预拉K线数据
	type stockData struct {
		code   string
		klines []market_data.KLine
	}

	var allData []stockData
	totalStocks := len(stockPool)

	fmt.Printf("开始拉取 %d 只股票的K线数据（每只 %d 根）...\n", totalStocks, cfg.MaxKLines)

	for i, code := range stockPool {
		code = extractCode(code)
		if code == "" {
			continue
		}

		klines, err := provider.GetKLine(ctx, code, cfg.MaxKLines)
		if err != nil {
			fmt.Printf("  [%d/%d] %s: 获取数据失败 - %v\n", i+1, totalStocks, code, err)
			continue
		}

		if len(klines) < 60 {
			fmt.Printf("  [%d/%d] %s: 数据不足（%d根，至少需要60根），跳过\n", i+1, totalStocks, code, len(klines))
			continue
		}

		// 确保按时间升序排列
		klines = sortKLinesAsc(klines)

		allData = append(allData, stockData{code: code, klines: klines})
		fmt.Printf("  [%d/%d] %s: %d根K线 [%s ~ %s]\n",
			i+1, totalStocks, code, len(klines),
			klines[0].Time.Format("2006-01-02"),
			klines[len(klines)-1].Time.Format("2006-01-02"))
	}

	if len(allData) == 0 {
		return nil, fmt.Errorf("没有成功获取任何股票的K线数据")
	}

	fmt.Printf("\n成功获取 %d 只股票的数据，开始回测...\n\n", len(allData))

	// 第二步：对每只股票逐日回测
	var allSignals []SignalDetail

	for _, sd := range allData {
		klines := sd.klines
		code := sd.code

		// 最少需要60根K线才能计算MA20/RSI14等指标
		minBars := 60
		if len(klines) < minBars {
			continue
		}

		// 对每个交易日（从第60根开始），留出 forwardDays 作为出场
		for t := minBars; t < len(klines)-cfg.ForwardDays; t++ {
			tradeDate := klines[t].Time

			// 检查是否在回测日期范围内
			if tradeDate.Before(startDate) || tradeDate.After(endDate) {
				continue
			}

			// 用截至当日的历史K线评估策略
			history := klines[:t+1]
			score, _ := evaluateByStrategy(cfg.StrategyName, history)
			if score <= 0 {
				continue
			}

			// 入场价 = 当日收盘价
			entryPrice := klines[t].Close
			// 出场价 = N日后的收盘价
			exitPrice := klines[t+cfg.ForwardDays].Close

			if entryPrice <= 0 {
				continue
			}

			returnPct := (exitPrice - entryPrice) / entryPrice * 100

			allSignals = append(allSignals, SignalDetail{
				Date:       tradeDate.Format("2006-01-02"),
				StockCode:  code,
				Score:      roundTo(score, 4),
				EntryPrice: roundTo(entryPrice, 2),
				ExitPrice:  roundTo(exitPrice, 2),
				ReturnPct:  roundTo(returnPct, 2),
				IsWin:      exitPrice > entryPrice,
			})
		}
	}

	// 第三步：汇总统计
	result := &BacktestResult{
		StrategyName:  cfg.StrategyName,
		SignalDetails: allSignals,
		TotalSignals:  len(allSignals),
	}

	if result.TotalSignals == 0 {
		fmt.Println("未产生任何信号，请尝试扩大日期范围或使用其他策略。")
		return result, nil
	}

	// 统计胜率
	for _, sig := range allSignals {
		if sig.IsWin {
			result.WinCount++
		} else {
			result.LoseCount++
		}
	}
	result.WinRate = float64(result.WinCount) / float64(result.TotalSignals)

	// 计算平均收益率和累计收益率
	totalReturn := 0.0
	for _, sig := range allSignals {
		totalReturn += sig.ReturnPct
	}
	result.AvgReturn = totalReturn / float64(result.TotalSignals)
	result.TotalReturn = totalReturn

	// 计算最大回撤
	result.MaxDrawdown = calcMaxDrawdown(allSignals)

	return result, nil
}

// calcMaxDrawdown 根据信号计算最大回撤
func calcMaxDrawdown(signals []SignalDetail) float64 {
	if len(signals) == 0 {
		return 0
	}

	// 模拟资金曲线：初始资金1，按收益率复利
	cumulative := make([]float64, len(signals)+1)
	cumulative[0] = 1.0
	for i, sig := range signals {
		cumulative[i+1] = cumulative[i] * (1 + sig.ReturnPct/100)
	}

	maxDrawdown := 0.0
	peak := cumulative[0]

	for _, v := range cumulative[1:] {
		if v > peak {
			peak = v
		}
		dd := (peak - v) / peak
		if dd > maxDrawdown {
			maxDrawdown = dd
		}
	}

	return roundTo(maxDrawdown*100, 2)
}

// selectRandomStocks 从股票池中随机选择 n 只
func selectRandomStocks(pool []string, n int) []string {
	if n >= len(pool) {
		return pool
	}
	// 简单洗牌算法取前n个
	selected := make([]string, len(pool))
	copy(selected, pool)
	// Fisher-Yates 部分洗牌
	for i := 0; i < n && i < len(selected); i++ {
		j := i + int(math.Abs(float64(time.Now().UnixNano()%int64(len(selected)-i))))
		if j < len(selected) {
			selected[i], selected[j] = selected[j], selected[i]
		}
	}
	return selected[:n]
}
