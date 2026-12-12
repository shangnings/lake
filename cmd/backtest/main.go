package main

import (
	"fmt"
	"os"
	"time"

	"github.com/shangnings/lake/internal/backtest"
)

func main() {
	fmt.Println("=== 股票策略回测系统 ===")
	fmt.Println()

	// 默认配置：回测 reversal 策略，自动随机选100只股票，最近3个月
	cfg := &backtest.BacktestConfig{
		StrategyName: "reversal",
		ForwardDays:  5,
		MaxKLines:    200,
		StartDate:    time.Now().AddDate(0, -3, 0).Format("2006-01-02"),
		EndDate:      time.Now().Format("2006-01-02"),
	}

	// 支持命令行参数覆盖策略名称
	if len(os.Args) > 1 {
		cfg.StrategyName = os.Args[1]
	}
	if len(os.Args) > 2 {
		cfg.ForwardDays = 0
		fmt.Sscanf(os.Args[2], "%d", &cfg.ForwardDays)
		if cfg.ForwardDays <= 0 {
			cfg.ForwardDays = 5
		}
	}

	fmt.Printf("策略: %s\n", cfg.StrategyName)
	fmt.Printf("持仓天数: %d 个交易日\n", cfg.ForwardDays)
	fmt.Printf("回测区间: %s ~ %s\n", cfg.StartDate, cfg.EndDate)
	fmt.Printf("K线数量: %d 根/只\n", cfg.MaxKLines)
	fmt.Println()

	startTime := time.Now()

	result, err := backtest.RunBacktest(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "回测失败: %v\n", err)
		os.Exit(1)
	}

	elapsed := time.Since(startTime)
	fmt.Printf("\n回测耗时: %v\n\n", elapsed.Round(time.Millisecond))

	backtest.PrintResult(result)

	// 简单总结
	fmt.Println()
	switch {
	case result.TotalSignals == 0:
		fmt.Println("结论: 没有产生交易信号，策略在当前市场条件下不活跃。")
	case result.WinRate > 0.5:
		fmt.Printf("结论: 策略胜率 %.1f%%，平均每笔收益 %.2f%%，表现%s。\n",
			result.WinRate*100, result.AvgReturn,
			map[bool]string{true: "良好", false: "一般"}[result.AvgReturn > 0])
	default:
		fmt.Printf("结论: 策略胜率 %.1f%%，平均每笔收益 %.2f%%，需进一步优化。\n",
			result.WinRate*100, result.AvgReturn)
	}
}
