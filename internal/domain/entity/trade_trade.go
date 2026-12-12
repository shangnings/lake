package entity

import "time"

// TradeTrade 交易中心成交记录（数据与 SimTrade 隔离）
type TradeTrade struct {
	ID        uint      `json:"id"         gorm:"primaryKey"`
	AccountID uint      `json:"account_id" gorm:"index;not null"`
	OrderID   uint      `json:"order_id"   gorm:"index;not null"`
	StockCode string    `json:"stock_code" gorm:"size:20;not null"`
	StockName string    `json:"stock_name" gorm:"size:100;not null"`
	Direction string    `json:"direction"  gorm:"size:10;not null"`           // buy / sell
	Price     float64   `json:"price"      gorm:"type:decimal(10,2);not null"` // 成交价
	Quantity  int       `json:"quantity"   gorm:"not null"`                     // 成交数量
	Amount    float64   `json:"amount"     gorm:"type:decimal(15,2)"`           // 成交金额
	TradeTime time.Time `json:"trade_time" gorm:"not null"`                     // 成交时间
	CreatedAt time.Time `json:"created_at"`
}

func (TradeTrade) TableName() string { return "trade_trade" }
