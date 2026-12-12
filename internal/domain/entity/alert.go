package entity

import "time"

// Alert 系统告警
type Alert struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	Type      string     `gorm:"size:30;not null;index" json:"type"`         // stop_loss / take_profit / task_failed / provider_error / system
	Level     string     `gorm:"size:10;not null;default:info" json:"level"` // info / warning / error / critical
	Title     string     `gorm:"size:200;not null" json:"title"`
	Message   string     `gorm:"type:text" json:"message"`
	Source    string     `gorm:"size:50" json:"source"` // e.g. "sim:123", "task:456"
	IsRead    bool       `gorm:"default:false;index" json:"is_read"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
