package entity

import (
	"time"

	"gorm.io/gorm"
)

// Sector 板块实体
type Sector struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"size:100;not null"`
	Code        string `gorm:"size:50;uniqueIndex"`
	Type        string `gorm:"size:20"` // industry/concept/region
	Status      string `gorm:"size:10"` // active/inactive
	Description string `gorm:"size:500"`
	ParentID    uint   `gorm:"index"`
	SortOrder   int    `gorm:"default:0"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Stock 股票实体
type Stock struct {
	ID             uint       `gorm:"primaryKey"`
	Code           string     `gorm:"size:20;uniqueIndex;not null"`
	FullCode       string     `gorm:"size:30;index"` // 带交易所后缀：600519.SH
	Name           string     `gorm:"size:100;not null"`
	NameEn         string     `gorm:"size:200"` // 英文名（A股）
	Region         string     `gorm:"size:10"`  // CN / US / HK
	InstrumentType string     `gorm:"size:20"`  // stock / etf / index / bond / fund
	SectorID       *uint      `gorm:"index"`    // 可空，从数据源导入时无板块信息
	ListingDate    *time.Time `gorm:"index"`
	Status         string     `gorm:"size:10;default:'active'"`
	Market         string     `gorm:"size:10"` // SH / SZ / BJ / US / HK
	Industry       string     `gorm:"size:100"`
	FloatShares    *float64   `gorm:"type:decimal(20,2)"` // 流通股本
	TotalShares    *float64   `gorm:"type:decimal(20,2)"` // 总股本
	TickSize       *float64   `gorm:"type:decimal(10,4)"` // 最小变动价位
	Description    string     `gorm:"size:500"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Task 任务实体
type Task struct {
	ID              uint    `json:"id" gorm:"primaryKey"`
	Name            string  `json:"name" gorm:"size:100;not null"`
	Description     string  `json:"description" gorm:"size:500"`
	ExecutorType    string  `json:"executor_type" gorm:"size:20;default:'go'"` // "go" 或 "python"
	StrategyID      string  `json:"strategy_id" gorm:"size:50;not null"`
	StrategyName    string  `json:"strategy_name" gorm:"size:100"`
	SectorID        *uint   `json:"sector_id" gorm:"index"`              // 可空，策略检测任务无板块限制
	PeriodType      string  `json:"period_type" gorm:"size:20;not null"` // day/1min/5min/30min
	PeriodValue     int     `json:"period_value" gorm:"default:1"`
	CronExpr        string  `json:"cron_expr" gorm:"size:50"` // cron表达式
	AtHour          int     `json:"at_hour" gorm:"default:9"`
	AtMinute        int     `json:"at_minute" gorm:"default:0"`
	KlineLevel      string  `json:"kline_level" gorm:"size:20;default:'day'"`    // K线周期
	StockScope      string  `json:"stock_scope" gorm:"size:20;default:'all'"`    // all / targets
	ExchangeFilter  string  `json:"exchange_filter" gorm:"size:100"`             // 逗号分隔：SH,SZ
	TargetStocks    string  `json:"target_stocks" gorm:"type:text"`              // JSON 股票列表
	StrategyConfig  string  `json:"strategy_config" gorm:"type:text"`            // JSON 策略配置
	StrategyIDs     string  `json:"strategy_ids" gorm:"type:text"`               // 逗号分隔，多策略时使用
	CombineMethod   string  `json:"combine_method" gorm:"size:20;default:union"` // union / intersection / weighted
	StrategyWeights string  `json:"strategy_weights" gorm:"type:text"`           // JSON: {"momentum": 0.4, "breakout": 0.6}
	Status          string  `json:"status" gorm:"size:10;default:'pending'"`     // pending/running/success/failed/disabled
	IsEnabled       bool    `json:"is_enabled" gorm:"default:true"`
	RetryCount      int     `json:"retry_count" gorm:"default:0"`
	MaxRetries      int     `json:"max_retries" gorm:"default:3"`
	SimAccountID    *uint   `json:"sim_account_id" gorm:"index"` // 绑定的模拟账户（空=不自动交易）
	DurationSeconds int     `json:"duration_seconds" gorm:"default:0"`
	MinScore        float64 `json:"min_score" gorm:"type:decimal(5,2);default:0"`
	TopN            int     `json:"top_n"     gorm:"default:0"`
	ResultCount     int     `json:"result_count" gorm:"default:0"`
	LastExecutedAt  *time.Time
	NextExecutedAt  *time.Time
	ErrorMessage    string         `json:"error_message" gorm:"type:text"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	CreatedBy       string         `json:"created_by" gorm:"size:50;default:'system'"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// TaskExecution 任务执行记录（非持久化）
type TaskExecution struct {
	TaskID       uint
	Status       string
	StartTime    time.Time
	EndTime      *time.Time
	DurationSec  int
	ResultCount  int
	ErrorMessage string
}

// TaskResult 任务结果实体
type TaskResult struct {
	ID                uint      `gorm:"primaryKey"`
	TaskID            uint      `gorm:"index;not null"`
	StockCode         string    `gorm:"size:20;not null;index:idx_stock_task"`
	FullCode          string    `gorm:"size:30;index"` // 带交易所后缀：600519.SH
	StockName         string    `gorm:"size:100;not null"`
	StrategyName      string    `gorm:"size:50;index:idx_strategy_result"` // 触发策略名称
	CalculationResult string    `gorm:"type:text;not null"`                // JSON 格式的策略指标
	PeriodMatch       string    `gorm:"size:100"`
	Score             float64   `gorm:"default:0"`
	MatchTime         time.Time `gorm:"index:idx_match_time"`
	CreatedAt         time.Time
}

// Watchlist 自选股票实体
type Watchlist struct {
	ID         uint      `json:"id"          gorm:"primaryKey"`
	UserID     string    `json:"user_id"     gorm:"size:50;not null;default:'default';uniqueIndex:uk_user_stock"`
	StockCode  string    `json:"stock_code"  gorm:"size:20;not null;index:uk_user_stock"`
	FullCode   string    `json:"full_code"   gorm:"size:30;not null;index:uk_user_stock"`
	StockName  string    `json:"stock_name"  gorm:"size:100;not null"`
	SectorName string    `json:"sector_name" gorm:"size:100"`
	AddedAt    time.Time `json:"added_at"    gorm:"autoCreateTime"`
	CreatedAt  time.Time `json:"created_at"`
}

// Provider 数据源提供者实体
type Provider struct {
	ID        uint      `json:"id"         gorm:"primaryKey"`
	Name      string    `json:"name"       gorm:"size:50;uniqueIndex;not null"` // tickflow, snowball, akshare
	Label     string    `json:"label"      gorm:"size:100;not null"`            // TickFlow, 雪球, AKShare
	IsActive  bool      `json:"is_active"  gorm:"default:false"`
	Config    string    `json:"config"     gorm:"type:text"` // JSON 配置
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Strategy 策略实体
type Strategy struct {
	ID          uint      `json:"id"          gorm:"primaryKey"`
	Code        string    `json:"code"        gorm:"size:50;uniqueIndex;not null"`
	Name        string    `json:"name"        gorm:"size:100;not null"`
	Version     string    `json:"version"     gorm:"size:20;default:'1.0'"`
	Description string    `json:"description" gorm:"size:500"`
	ConfigJSON  string    `json:"config_json" gorm:"type:text"`
	Formula     string    `json:"formula"     gorm:"type:text"`
	IsActive    bool      `json:"is_active"   gorm:"default:true"`
	Creator     string    `json:"creator"     gorm:"size:50"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
