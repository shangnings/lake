package entity

import "time"

// TradeAccount 交易中心账户（数据与 SimAccount 隔离）
type TradeAccount struct {
	ID                uint      `json:"id"                gorm:"primaryKey"`
	Name              string    `json:"name"              gorm:"size:100;not null"`
	InitialBalance    float64   `json:"initial_balance"   gorm:"type:decimal(15,2)"`
	Cash              float64   `json:"cash"              gorm:"type:decimal(15,2)"`
	StrategyID        string    `json:"strategy_id"       gorm:"size:50"`
	StockScope        string    `json:"stock_scope"       gorm:"size:20;default:all"`
	SectorID          *uint     `json:"sector_id"         gorm:"index"`
	TargetStocks      string    `json:"target_stocks"     gorm:"type:text"`
	ExchangeFilter    string    `json:"exchange_filter"   gorm:"size:100"`
	KlineLevel        string    `json:"kline_level"       gorm:"size:20;default:day"`
	TradeAmount       float64   `json:"trade_amount"      gorm:"type:decimal(15,2);default:10000"`
	Status            string    `json:"status"            gorm:"size:20;default:'running'"`
	TopN              int       `json:"top_n"             gorm:"default:3"`
	MinScore          float64   `json:"min_score"         gorm:"type:decimal(5,2);default:0"`
	MaxPositions      int       `json:"max_positions"     gorm:"default:5"`
	MaxPerPositionPct float64   `json:"max_per_position_pct" gorm:"type:decimal(5,2);default:20"`
	DiversifySectors  bool      `json:"diversify_sectors" gorm:"default:false"`
	StopPercent       float64   `json:"stop_percent"      gorm:"type:decimal(5,2);default:-5"`
	TakeProfitPercent float64   `json:"take_profit_percent" gorm:"type:decimal(5,2);default:10"`
	SmartPricing      bool      `json:"smart_pricing"        gorm:"default:true"`
	SlippagePct       float64   `json:"slippage_pct"         gorm:"type:decimal(5,2);default:0.3"`
	OrderTimeoutMin   int       `json:"order_timeout_min"    gorm:"default:5"`
	TotalProfit       float64   `json:"total_profit"      gorm:"type:decimal(15,2);default:0"`
	WinRate           float64   `json:"win_rate"          gorm:"type:decimal(5,2);default:0"`
	TotalTrades       int       `json:"total_trades"      gorm:"default:0"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (TradeAccount) TableName() string { return "trade_account" }
