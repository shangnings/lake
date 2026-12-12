package entity

import "time"

// CalendarEvent 财经日历事件（来自东方财富）
type CalendarEvent struct {
	ID          uint      `json:"-" gorm:"primaryKey"`
	StartDate   time.Time `json:"start_date" gorm:"index;not null"`
	EndDate     time.Time `json:"end_date" gorm:"index;not null"`
	EventCode   string    `json:"event_code" gorm:"size:100;uniqueIndex;not null"`
	EventName   string    `json:"event_name" gorm:"size:500;not null"`
	EventType   string    `json:"event_type" gorm:"size:50;index"`
	Content     string    `json:"content" gorm:"type:text"`
	SponsorName string    `json:"sponsor_name" gorm:"size:500"`
	City        string    `json:"city" gorm:"size:100"`
	EventDays   []string  `json:"event_days" gorm:"-"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
}

// CalendarEventsByDate 按日期分组的事件
type CalendarEventsByDate struct {
	Date   string          `json:"date"` // YYYY-MM-DD
	Events []CalendarEvent `json:"events"`
}

// EastMoneyAPIResponse 东方财富 API 原始响应
type EastMoneyAPIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Code    int    `json:"code"`
	Result  struct {
		Pages int                      `json:"pages"`
		Count int                      `json:"count"`
		Data  []map[string]interface{} `json:"data"`
	} `json:"result"`
}
