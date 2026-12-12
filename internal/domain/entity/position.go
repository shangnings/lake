package entity

import (
	"time"
)

// Position 持仓管理记录
type Position struct {
	ID             uint       `json:"id"              gorm:"primaryKey"`
	StockCode      string     `json:"stock_code"      gorm:"size:20;not null;index"`
	StockName      string     `json:"stock_name"      gorm:"size:100;not null"`
	Shares         int        `json:"shares"          gorm:"not null"`                    // 持仓数量（股）
	CostPrice      float64    `json:"cost_price"      gorm:"type:decimal(10,2);not null"` // 持仓成本价
	BuyDate        *time.Time `json:"buy_date"`                                           // 买入时间（可选）
	StopPercent    float64    `json:"stop_percent"    gorm:"type:decimal(5,2);not null"`  // 止损百分比，如 -5
	StopPrice      float64    `json:"stop_price"      gorm:"type:decimal(10,2);not null"` // 止损价 = cost_price * (1 + stop_percent/100)
	Status         string     `json:"status"          gorm:"size:20;default:'holding'"`   // holding / stopped / closed
	TriggeredPrice *float64   `json:"triggered_price" gorm:"type:decimal(10,2)"`          // 触发时的市价
	TriggeredAt    *time.Time `json:"triggered_at"`                                       // 触发时间
	ClosePrice     *float64   `json:"close_price"     gorm:"type:decimal(10,2)"`          // 平仓价
	ClosedAt       *time.Time `json:"closed_at"`                                           // 平仓时间
	Profit         *float64   `json:"profit"          gorm:"type:decimal(10,2)"`            // 盈亏 = (closePrice - costPrice) * shares
	Memo           string     `json:"memo"            gorm:"size:200"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
