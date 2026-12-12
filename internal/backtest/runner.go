package backtest

import "fmt"

// PrintResult 格式化输出回测结果
func PrintResult(result *BacktestResult) {
	fmt.Println("==========================================")
	fmt.Printf("  回测报告 - %s 策略\n", result.StrategyName)
	fmt.Println("==========================================")
	fmt.Printf("  总信号数:     %d\n", result.TotalSignals)
	fmt.Printf("  盈利次数:     %d\n", result.WinCount)
	fmt.Printf("  亏损次数:     %d\n", result.LoseCount)

	if result.TotalSignals > 0 {
		fmt.Printf("  胜率:         %.1f%%\n", result.WinRate*100)
		fmt.Printf("  平均收益率:   %.2f%%\n", result.AvgReturn)
		fmt.Printf("  累计收益率:   %.2f%%\n", result.TotalReturn)
		fmt.Printf("  最大回撤:     %.2f%%\n", result.MaxDrawdown)
	}

	fmt.Println("==========================================")

	if len(result.SignalDetails) > 0 {
		fmt.Println("\n信号详情（前10笔）:")
		fmt.Println("--------------------------------------------------")
		fmt.Printf("%-12s %-8s %-6s %-10s %-10s %-8s %-4s\n",
			"日期", "代码", "评分", "入场价", "出场价", "收益率", "胜")
		fmt.Println("--------------------------------------------------")
		limit := 10
		if len(result.SignalDetails) < limit {
			limit = len(result.SignalDetails)
		}
		for i := 0; i < limit; i++ {
			sig := result.SignalDetails[i]
			winMark := "✓"
			if !sig.IsWin {
				winMark = "✗"
			}
			fmt.Printf("%-12s %-8s %-6.4f %-10.2f %-10.2f %-+8.2f%% %-4s\n",
				sig.Date, sig.StockCode, sig.Score,
				sig.EntryPrice, sig.ExitPrice, sig.ReturnPct, winMark)
		}
		if len(result.SignalDetails) > 10 {
			fmt.Printf("  ... 还有 %d 笔信号\n", len(result.SignalDetails)-10)
		}
	}
}
