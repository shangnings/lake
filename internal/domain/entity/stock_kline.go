package entity

import "time"

// StockKLine K线数据持久化
type StockKLine struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	StockCode string    `gorm:"size:20;not null;uniqueIndex:idx_stock_kline_date" json:"stock_code"`
	TradeDate time.Time `gorm:"not null;uniqueIndex:idx_stock_kline_date" json:"trade_date"`
	Open      float64   `gorm:"type:decimal(12,4);not null" json:"open"`
	High      float64   `gorm:"type:decimal(12,4);not null" json:"high"`
	Low       float64   `gorm:"type:decimal(12,4);not null" json:"low"`
	Close     float64   `gorm:"type:decimal(12,4);not null" json:"close"`
	Volume    int64     `gorm:"not null" json:"volume"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
