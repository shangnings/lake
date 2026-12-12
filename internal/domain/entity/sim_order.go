package entity

import "time"

// SimOrder 交易订单
type SimOrder struct {
	ID            uint      `json:"id"             gorm:"primaryKey"`
	AccountID     uint      `json:"account_id"     gorm:"index;not null"`
	StockCode     string    `json:"stock_code"     gorm:"size:20;not null"`
	StockName     string    `json:"stock_name"     gorm:"size:100;not null"`
	Direction     string    `json:"direction"      gorm:"size:10;not null"`         // buy / sell
	OrderType     string    `json:"order_type"     gorm:"size:20;not null"`         // market / limit / stop
	Price         float64   `json:"price"          gorm:"type:decimal(10,2)"`       // 限价或止损触发价
	Quantity      int       `json:"quantity"       gorm:"not null"`                 // 委托数量
	FilledQty     int       `json:"filled_qty"     gorm:"default:0"`                // 已成交数量
	AvgPrice      float64   `json:"avg_price"      gorm:"type:decimal(10,2)"`       // 成交均价
	Status        string    `json:"status"         gorm:"size:20;default:'pending'"` // pending / partial / filled / cancelled
	StrategyName  string    `json:"strategy_name"  gorm:"size:50"`                  // 来源策略名（可选）
	ExecutionType string    `json:"execution_type" gorm:"size:20;default:'simulated'"` // simulated / broker
	Memo          string    `json:"memo"           gorm:"size:200"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (SimOrder) TableName() string { return "sim_order" }
