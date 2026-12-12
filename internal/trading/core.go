package trading

import (
	"math"
	"sort"
	"time"
)

// TradeData 成交记录输入
type TradeData struct {
	StockCode string
	Direction string  // buy / sell
	Price     float64
	Quantity  int
	Amount    float64
}

// Holding 持仓
type Holding struct {
	StockCode string
	Shares    int
	CostPrice float64
}

// SignalResult 信号结果
type SignalResult struct {
	StockCode string
	Score     float64
}

// FilterConfig 筛选配置
type FilterConfig struct {
	TopN         int
	MinScore     float64
	MaxPositions int
}

// SellSignal 卖出信号
type SellSignal struct {
	StockCode string
	Quantity  int
	Reason    string // "stop_loss" / "take_profit"
}

// CalculateHoldings 从成交记录计算当前持仓
func CalculateHoldings(trades []TradeData) map[string]Holding {
	buyMap := make(map[string]struct{ buyQty int; buyAmt float64 })
	netMap := make(map[string]int)
	for _, t := range trades {
		if t.Direction == "buy" {
			h := buyMap[t.StockCode]
			h.buyQty += t.Quantity
			h.buyAmt += t.Amount
			buyMap[t.StockCode] = h
			netMap[t.StockCode] += t.Quantity
		} else {
			netMap[t.StockCode] -= t.Quantity
		}
	}
	result := make(map[string]Holding)
	for code, net := range netMap {
		if net <= 0 {
			continue
		}
		h := buyMap[code]
		costPrice := 0.0
		if h.buyQty > 0 {
			costPrice = h.buyAmt / float64(h.buyQty)
		}
		result[code] = Holding{
			StockCode: code,
			Shares:    net,
			CostPrice: costPrice,
		}
	}
	return result
}

// FilterSignals 信号排序筛选
func FilterSignals(results []SignalResult, cfg FilterConfig) []SignalResult {
	if len(results) == 0 {
		return nil
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
	if cfg.MinScore > 0 {
		var filtered []SignalResult
		for _, r := range results {
			if r.Score >= cfg.MinScore {
				filtered = append(filtered, r)
			}
		}
		results = filtered
	}
	if cfg.TopN > 0 && len(results) > cfg.TopN {
		results = results[:cfg.TopN]
	}
	if cfg.MaxPositions > 0 && len(results) > cfg.MaxPositions {
		results = results[:cfg.MaxPositions]
	}
	return results
}

// CheckStopTakeProfit 检查止盈止损
func CheckStopTakeProfit(holdings []Holding, currentPrices map[string]float64, stopPct, takePct float64) []SellSignal {
	var signals []SellSignal
	for _, h := range holdings {
		price, ok := currentPrices[h.StockCode]
		if !ok || h.CostPrice <= 0 {
			continue
		}
		profitPct := (price - h.CostPrice) / h.CostPrice * 100

		if profitPct <= stopPct {
			signals = append(signals, SellSignal{
				StockCode: h.StockCode,
				Quantity:  h.Shares,
				Reason:    "stop_loss",
			})
		} else if profitPct >= takePct {
			signals = append(signals, SellSignal{
				StockCode: h.StockCode,
				Quantity:  h.Shares,
				Reason:    "take_profit",
			})
		}
	}
	return signals
}

// CalcBuyAmount 计算买入数量
func CalcBuyAmount(cash, price, maxPct float64, defaultAmt float64) int {
	maxAmt := cash * maxPct / 100
	amt := defaultAmt
	if maxAmt < amt {
		amt = maxAmt
	}
	if amt > cash {
		amt = cash
	}
	qty := int(amt / price)
	if qty < 100 {
		qty = 100
	}
	return qty
}

// CalcSmartPrice 智能定价
func CalcSmartPrice(currentPrice float64, direction string, slippagePct float64) float64 {
	if direction == "buy" {
		return currentPrice * (1 - slippagePct/100)
	}
	return currentPrice * (1 + slippagePct/100)
}

// CalcPositionValue 计算持仓市值
func CalcPositionValue(holdings []Holding, prices map[string]float64) float64 {
	var total float64
	for _, h := range holdings {
		if p, ok := prices[h.StockCode]; ok {
			total += p * float64(h.Shares)
		}
	}
	return total
}

// ProfitPoint 盈亏时间点
type ProfitPoint struct {
	Date       string  `json:"date"`
	Profit     float64 `json:"profit"`      // 当日盈亏
	Cumulative float64 `json:"cumulative"`  // 累计盈亏
}

// MonthlyStat 月度统计
type MonthlyStat struct {
	Month    string  `json:"month"`     // "2026-04"
	Trades   int     `json:"trades"`    // 交易笔数
	Wins     int     `json:"wins"`      // 盈利笔数
	Profit   float64 `json:"profit"`    // 月度盈亏
	WinRate  float64 `json:"win_rate"`  // 月度胜率
}

// PerformanceReport 绩效报告
type PerformanceReport struct {
	TotalTrades  int           `json:"total_trades"`
	WonTrades    int           `json:"won_trades"`
	LostTrades   int           `json:"lost_trades"`
	WinRate      float64       `json:"win_rate"`
	TotalProfit  float64       `json:"total_profit"`
	AvgProfit    float64       `json:"avg_profit"`
	AvgWin       float64       `json:"avg_win"`
	AvgLoss      float64       `json:"avg_loss"`
	MaxDrawdown  float64       `json:"max_drawdown"`
	ProfitFactor float64       `json:"profit_factor"`
	SharpeRatio  float64       `json:"sharpe_ratio"`
	SortinoRatio float64       `json:"sortino_ratio"`
	CalmarRatio  float64       `json:"calmar_ratio"`
	ProfitCurve  []ProfitPoint `json:"profit_curve"`
	MonthlyStats []MonthlyStat `json:"monthly_stats"`
}

// TradeWithTime 带时间的成交记录，用于绩效计算
type TradeWithTime struct {
	StockCode string
	Direction string
	Price     float64
	Quantity  int
	Amount    float64
	TradeTime time.Time
}

// CalcPerformance 从成交记录计算绩效报告
func CalcPerformance(trades []TradeData, initialBalance float64) *PerformanceReport {
	if len(trades) == 0 {
		return &PerformanceReport{}
	}

	var totalBuyAmt, totalSellAmt float64
	var wonCount, lostCount int
	var totalWin, totalLoss float64
	var cumulativeProfit float64
	peak := 0.0
	maxDrawdown := 0.0

	// 简化处理：先计算所有 sell 的总利润
	for _, t := range trades {
		if t.Direction == "sell" {
			totalSellAmt += t.Amount
		} else {
			totalBuyAmt += t.Amount
		}
	}
	cumulativeProfit = totalSellAmt - totalBuyAmt

	// 为了生成 profit_curve，用每个 sell 交易作为数据点
	var sellTrades []TradeData
	for _, t := range trades {
		if t.Direction == "sell" {
			sellTrades = append(sellTrades, t)
		}
	}

	totalTrades := len(sellTrades)

	// 构建 profit_curve（按顺序累计）
	var profitCurve []ProfitPoint
	runningTotal := 0.0
	for i, t := range sellTrades {
		// 粗略估算单笔利润
		avgCost := 0.0
		if totalTrades > 0 && totalBuyAmt > 0 {
			avgCost = totalBuyAmt / float64(totalTrades)
		}
		profit := t.Amount - avgCost
		runningTotal += profit

		if profit > 0 {
			wonCount++
			totalWin += profit
		} else {
			lostCount++
			totalLoss += profit
		}

		if runningTotal > peak {
			peak = runningTotal
		}
		dd := 0.0
		if peak > 0 {
			dd = (peak - runningTotal) / peak * 100
		}
		if dd > maxDrawdown {
			maxDrawdown = dd
		}

		profitCurve = append(profitCurve, ProfitPoint{
			Date:       "",
			Profit:     math.Round(profit*100) / 100,
			Cumulative: math.Round(runningTotal*100) / 100,
		})
		_ = i
	}

	winRate := 0.0
	if totalTrades > 0 {
		winRate = math.Round(float64(wonCount)/float64(totalTrades)*10000) / 100
	}

	avgProfit := 0.0
	if totalTrades > 0 {
		avgProfit = math.Round(cumulativeProfit/float64(totalTrades)*100) / 100
	}

	avgWin := 0.0
	if wonCount > 0 {
		avgWin = math.Round(totalWin/float64(wonCount)*100) / 100
	}

	avgLoss := 0.0
	if lostCount > 0 {
		avgLoss = math.Round(totalLoss/float64(lostCount)*100) / 100
	}

	profitFactor := 0.0
	absLoss := totalLoss
	if absLoss < 0 {
		absLoss = -absLoss
	}
	if absLoss > 0 {
		profitFactor = math.Round(totalWin/absLoss*100) / 100
	}

	return &PerformanceReport{
		TotalTrades:  totalTrades,
		WonTrades:    wonCount,
		LostTrades:   lostCount,
		WinRate:      winRate,
		TotalProfit:  math.Round(cumulativeProfit*100) / 100,
		AvgProfit:    avgProfit,
		AvgWin:       avgWin,
		AvgLoss:      avgLoss,
		MaxDrawdown:  math.Round(maxDrawdown*100) / 100,
		ProfitFactor: profitFactor,
		ProfitCurve:  profitCurve,
		MonthlyStats: nil,
	}
}

// CalcPerformanceFromTrades 从带时间的成交记录计算绩效（更精确）
func CalcPerformanceFromTrades(trades []TradeWithTime, initialBalance float64) *PerformanceReport {
	if len(trades) == 0 {
		return &PerformanceReport{}
	}

	// 按时间排序
	sorted := make([]TradeWithTime, len(trades))
	copy(sorted, trades)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].TradeTime.Before(sorted[j].TradeTime)
	})

	// 用 map 跟踪每只股票的持仓
	type posInfo struct {
		quantity int
		amount   float64
	}
	positions := make(map[string]*posInfo)

	var wonCount, lostCount int
	var totalWin, totalLoss float64
	var sellTrades []struct {
		profit   float64
		month    string
		isWin    bool
	}

	var totalBuyAmt, totalSellAmt float64

	for _, t := range sorted {
		if t.Direction == "buy" {
			pi := positions[t.StockCode]
			if pi == nil {
				pi = &posInfo{}
				positions[t.StockCode] = pi
			}
			pi.quantity += t.Quantity
			pi.amount += t.Amount
			totalBuyAmt += t.Amount
		} else {
			// sell
			pi := positions[t.StockCode]
			buyAmount := 0.0
			if pi != nil && pi.quantity > 0 {
				// 按比例计算对应的买入成本
				ratio := float64(t.Quantity) / float64(pi.quantity)
				if ratio > 1 {
					ratio = 1
				}
				buyAmount = pi.amount * ratio
				pi.quantity -= t.Quantity
				pi.amount -= buyAmount
			}
			profit := t.Amount - buyAmount
			totalSellAmt += t.Amount

			month := t.TradeTime.Format("2006-01")
			isWin := profit > 0

			sellTrades = append(sellTrades, struct {
				profit float64
				month  string
				isWin  bool
			}{profit: profit, month: month, isWin: isWin})

			if isWin {
				wonCount++
				totalWin += profit
			} else {
				lostCount++
				totalLoss += profit
			}
		}
	}

	totalTrades := len(sellTrades)
	totalProfit := totalSellAmt - totalBuyAmt

	// 构建 profit_curve
	var profitCurve []ProfitPoint
	runningTotal := 0.0
	peak := 0.0
	maxDrawdown := 0.0
	// 月度统计
	monthlyData := make(map[string]*struct{ trades, wins int; profit float64 })

	for _, st := range sellTrades {
		runningTotal += st.profit

		if runningTotal > peak {
			peak = runningTotal
		}
		dd := 0.0
		if peak > 0 {
			dd = (peak - runningTotal) / peak * 100
		}
		if dd > maxDrawdown {
			maxDrawdown = dd
		}

		profitCurve = append(profitCurve, ProfitPoint{
			Date:       st.month,
			Profit:     math.Round(st.profit*100) / 100,
			Cumulative: math.Round(runningTotal*100) / 100,
		})

		// 月度统计
		md := monthlyData[st.month]
		if md == nil {
			md = &struct{ trades, wins int; profit float64 }{}
			monthlyData[st.month] = md
		}
		md.trades++
		md.profit += st.profit
		if st.isWin {
			md.wins++
		}
	}

	winRate := 0.0
	if totalTrades > 0 {
		winRate = math.Round(float64(wonCount)/float64(totalTrades)*10000) / 100
	}

	avgProfit := 0.0
	if totalTrades > 0 {
		avgProfit = math.Round(totalProfit/float64(totalTrades)*100) / 100
	}

	avgWin := 0.0
	if wonCount > 0 {
		avgWin = math.Round(totalWin/float64(wonCount)*100) / 100
	}

	avgLoss := 0.0
	if lostCount > 0 {
		avgLoss = math.Round(totalLoss/float64(lostCount)*100) / 100
	}

	profitFactor := 0.0
	absLoss := totalLoss
	if absLoss < 0 {
		absLoss = -absLoss
	}
	if absLoss > 0 {
		profitFactor = math.Round(totalWin/absLoss*100) / 100
	}

	// Calculate daily return series from profit curve for Sharpe/Sortino
	var dailyReturns []float64
	for i, pp := range profitCurve {
		if i == 0 {
			dailyReturns = append(dailyReturns, pp.Profit/initialBalance)
		} else {
			base := initialBalance + profitCurve[i-1].Cumulative
			if base > 0 {
				dailyReturns = append(dailyReturns, pp.Profit/base)
			}
		}
	}

	sharpeRatio := 0.0
	sortinoRatio := 0.0
	calmarRatio := 0.0

	if len(dailyReturns) > 1 {
		sumReturns := 0.0
		for _, r := range dailyReturns {
			sumReturns += r
		}
		meanReturn := sumReturns / float64(len(dailyReturns))

		var sumSquared, sumDownsideSquared float64
		for _, r := range dailyReturns {
			diff := r - meanReturn
			sumSquared += diff * diff
			if r < 0 {
				sumDownsideSquared += r * r
			}
		}
		stdDev := math.Sqrt(sumSquared / float64(len(dailyReturns)))
		downsideDev := math.Sqrt(sumDownsideSquared / float64(len(dailyReturns)))

		annualizedReturn := meanReturn * 252
		annualizedStd := stdDev * math.Sqrt(252)
		annualizedDownside := downsideDev * math.Sqrt(252)
		annualizedRiskFree := 0.02 / 100

		if annualizedStd > 0 {
			sharpeRatio = math.Round((annualizedReturn-annualizedRiskFree)/annualizedStd*100) / 100
		}
		if annualizedDownside > 0 {
			sortinoRatio = math.Round((annualizedReturn-annualizedRiskFree)/annualizedDownside*100) / 100
		}
		if maxDrawdown > 0 && annualizedReturn != 0 {
			calmarRatio = math.Round(annualizedReturn/(maxDrawdown/100)*100) / 100
		}
	}

	// 构建月度统计
	var monthlyStats []MonthlyStat
	months := make([]string, 0, len(monthlyData))
	for m := range monthlyData {
		months = append(months, m)
	}
	sort.Strings(months)
	for _, m := range months {
		md := monthlyData[m]
		mWinRate := 0.0
		if md.trades > 0 {
			mWinRate = math.Round(float64(md.wins)/float64(md.trades)*10000) / 100
		}
		monthlyStats = append(monthlyStats, MonthlyStat{
			Month:    m,
			Trades:   md.trades,
			Wins:     md.wins,
			Profit:   math.Round(md.profit*100) / 100,
			WinRate:  mWinRate,
		})
	}

	return &PerformanceReport{
		TotalTrades:  totalTrades,
		WonTrades:    wonCount,
		LostTrades:   lostCount,
		WinRate:      winRate,
		TotalProfit:  math.Round(totalProfit*100) / 100,
		AvgProfit:    avgProfit,
		AvgWin:       avgWin,
		AvgLoss:      avgLoss,
		MaxDrawdown:  math.Round(maxDrawdown*100) / 100,
		ProfitFactor: profitFactor,
		SharpeRatio:  sharpeRatio,
		SortinoRatio: sortinoRatio,
		CalmarRatio:  calmarRatio,
		ProfitCurve:  profitCurve,
		MonthlyStats: monthlyStats,
	}
}
