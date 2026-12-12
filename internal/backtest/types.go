package backtest

// BacktestConfig 回测配置
type BacktestConfig struct {
	StrategyName string   // "momentum", "breakout", "reversal"
	StartDate    string   // "2026-01-01"
	EndDate      string   // "2026-05-15"
	StockPool    []string // 要回测的股票代码列表（不填则随机抽100只）
	ForwardDays  int      // 持仓天数（默认5个交易日）
	MaxKLines    int      // 每只股票拉取的K线数量（默认200）
}

// BacktestResult 回测结果
type BacktestResult struct {
	StrategyName  string         // 策略名称
	TotalSignals  int            // 总信号数
	WinCount      int            // 盈利次数
	LoseCount     int            // 亏损次数
	WinRate       float64        // 胜率
	AvgReturn     float64        // 平均收益率
	TotalReturn   float64        // 累计收益率
	MaxDrawdown   float64        // 最大回撤
	SignalDetails []SignalDetail // 每笔信号详情
}

// SignalDetail 单次信号详情
type SignalDetail struct {
	Date       string  // 信号日期
	StockCode  string  // 股票代码
	Score      float64 // 策略评分
	EntryPrice float64 // 入场价（信号日收盘价）
	ExitPrice  float64 // 出场价（N日后收盘价）
	ReturnPct  float64 // 收益率
	IsWin      bool    // 是否盈利
}
