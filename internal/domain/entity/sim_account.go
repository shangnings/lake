package entity

import "time"

// SimAccount 交易账户
type SimAccount struct {
	ID                uint      `json:"id"                gorm:"primaryKey"`
	Name              string    `json:"name"              gorm:"size:100;not null"`
	InitialBalance    float64   `json:"initial_balance"   gorm:"type:decimal(15,2)"`
	Cash              float64   `json:"cash"              gorm:"type:decimal(15,2)"`
	StrategyID        string    `json:"strategy_id"       gorm:"size:50"`                         // 绑定的策略ID
	StockScope        string    `json:"stock_scope"       gorm:"size:20;default:all"`
	SectorID          *uint     `json:"sector_id"         gorm:"index"`
	TargetStocks      string    `json:"target_stocks"     gorm:"type:text"`
	ExchangeFilter    string    `json:"exchange_filter"   gorm:"size:100"`
	KlineLevel        string    `json:"kline_level"       gorm:"size:20;default:day"`
	TradeAmount       float64   `json:"trade_amount"      gorm:"type:decimal(15,2);default:10000"` // 每信号投资额
	Status            string    `json:"status"            gorm:"size:20;default:'running'"`        // running / paused / stopped
	TopN              int       `json:"top_n"             gorm:"default:3"`                        // 取前N个信号（0=不限制）
	MinScore          float64   `json:"min_score"         gorm:"type:decimal(5,2);default:0"`      // 最小分数阈值
	MaxPositions      int       `json:"max_positions"     gorm:"default:5"`                        // 最大同时持仓数
	MaxPerPositionPct float64   `json:"max_per_position_pct" gorm:"type:decimal(5,2);default:20"`  // 单笔最大资金占比(%)
	DiversifySectors  bool      `json:"diversify_sectors" gorm:"default:false"`                    // 是否板块分散
	StopPercent       float64   `json:"stop_percent"      gorm:"type:decimal(5,2);default:-5"`     // 止损百分比（-5表示跌5%止损）
	TakeProfitPercent float64   `json:"take_profit_percent" gorm:"type:decimal(5,2);default:10"`   // 止盈百分比（10表示涨10%止盈）
	SmartPricing      bool      `json:"smart_pricing"        gorm:"default:true"`                     // 启用智能定价
	SlippagePct       float64   `json:"slippage_pct"         gorm:"type:decimal(5,2);default:0.3"`    // 滑点优化百分比
	OrderTimeoutMin   int       `json:"order_timeout_min"    gorm:"default:5"`                        // 限价单超时（分钟）
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (SimAccount) TableName() string { return "sim_account" }
