package entity

import "time"

// BacktestTask 回测任务
type BacktestTask struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Name         string     `gorm:"size:100" json:"name"`
	StrategyID   string     `gorm:"size:50;not null" json:"strategy_id"` // e.g. "momentum", "shadow_line"
	StartDate    string     `gorm:"size:20" json:"start_date"`
	EndDate      string     `gorm:"size:20" json:"end_date"`
	StockPool    string     `gorm:"type:text" json:"stock_pool"` // JSON array of stock codes, empty = random 100
	ForwardDays  int        `gorm:"default:5" json:"forward_days"`
	MaxKLines    int        `gorm:"default:200" json:"max_klines"`
	MaxSignals   int        `gorm:"default:0" json:"max_signals"` // 0 = unlimited
	Status       string     `gorm:"size:20;default:pending" json:"status"` // pending/running/success/failed
	TotalSignals int        `json:"total_signals"`
	WinCount     int        `json:"win_count"`
	LoseCount    int        `json:"lose_count"`
	WinRate      float64    `gorm:"type:decimal(5,2)" json:"win_rate"`
	AvgReturn    float64    `gorm:"type:decimal(10,4)" json:"avg_return"`
	TotalReturn  float64    `gorm:"type:decimal(10,4)" json:"total_return"`
	MaxDrawdown  float64    `gorm:"type:decimal(10,4)" json:"max_drawdown"`
	StartedAt    *time.Time `json:"started_at"`
	CompletedAt  *time.Time `json:"completed_at"`
	ErrorMessage string     `gorm:"type:text" json:"error_message,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// BacktestSignal 回测信号详情
type BacktestSignal struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	TaskID     uint      `gorm:"index;not null" json:"task_id"`
	SignalDate string    `gorm:"size:20" json:"signal_date"`
	StockCode  string    `gorm:"size:20" json:"stock_code"`
	Score      float64   `gorm:"type:decimal(8,4)" json:"score"`
	EntryPrice float64   `gorm:"type:decimal(12,4)" json:"entry_price"`
	ExitPrice  float64   `gorm:"type:decimal(12,4)" json:"exit_price"`
	ReturnPct  float64   `gorm:"type:decimal(10,4)" json:"return_pct"`
	IsWin      bool      `json:"is_win"`
	CreatedAt  time.Time `json:"created_at"`
}
