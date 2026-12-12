package repository

import (
	"context"
	"time"

	"github.com/shangnings/lake/internal/domain/entity"
)

// SectorRepository 板块仓储接口
type SectorRepository interface {
	Create(ctx context.Context, sector *entity.Sector) error
	Update(ctx context.Context, sector *entity.Sector) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*entity.Sector, error)
	GetAll(ctx context.Context) ([]*entity.Sector, error)
	GetByType(ctx context.Context, sectorType string) ([]*entity.Sector, error)
}

// AlertRepository 告警仓储接口
type AlertRepository interface {
	Create(ctx context.Context, alert *entity.Alert) error
	GetAll(ctx context.Context, unreadOnly bool, limit int) ([]*entity.Alert, error)
	GetUnreadCount(ctx context.Context) (int64, error)
	MarkRead(ctx context.Context, id uint) error
	MarkAllRead(ctx context.Context) error
	Delete(ctx context.Context, id uint) error
}

// CalendarEventRepository 财经日历仓储接口
type CalendarEventRepository interface {
	UpsertBatch(ctx context.Context, events []*entity.CalendarEvent) error
	GetByDateRange(ctx context.Context, start, end time.Time) ([]*entity.CalendarEvent, error)
	Count(ctx context.Context) (int64, error)
}

// StockRepository 股票仓储接口
type StockRepository interface {
	Create(ctx context.Context, stock *entity.Stock) error
	Update(ctx context.Context, stock *entity.Stock) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*entity.Stock, error)
	GetAll(ctx context.Context) ([]*entity.Stock, error)
	GetBySectorID(ctx context.Context, sectorID uint) ([]*entity.Stock, error)
	GetActiveBySectorID(ctx context.Context, sectorID uint) ([]*entity.Stock, error)
	GetByMarket(ctx context.Context, markets []string) ([]*entity.Stock, error)
	GetByCode(ctx context.Context, code string) (*entity.Stock, error)
	Upsert(ctx context.Context, stock *entity.Stock) error
	BatchCreate(ctx context.Context, stocks []*entity.Stock) error
	Truncate(ctx context.Context) error
	Search(ctx context.Context, keyword string) ([]*entity.Stock, error)
	List(ctx context.Context, keyword string, page, size int) ([]*entity.Stock, int64, error)
}

// TaskRepository 任务仓储接口
type TaskRepository interface {
	Create(ctx context.Context, task *entity.Task) error
	Update(ctx context.Context, task *entity.Task) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*entity.Task, error)
	GetAll(ctx context.Context) ([]*entity.Task, error)
	List(ctx context.Context, page, size int) ([]*entity.Task, int64, error)
	GetByStatus(ctx context.Context, status string) ([]*entity.Task, error)
	GetEnabledTasks(ctx context.Context) ([]*entity.Task, error)
	GetNextExecutionTasks(ctx context.Context) ([]*entity.Task, error)
	UpdateStatus(ctx context.Context, id uint, status string) error
	UpdateTaskComplete(ctx context.Context, id uint, status string, duration int, resultCount int) error
	UpdateErrorMessage(ctx context.Context, id uint, message string) error
	GetLastExecution(ctx context.Context, taskID uint) (*entity.TaskExecution, error)
}

// TaskResultRepository 任务结果仓储接口
type TaskResultRepository interface {
	Create(ctx context.Context, result *entity.TaskResult) error
	GetByTaskID(ctx context.Context, taskID uint, page, size int) ([]*entity.TaskResult, int64, error)
	GetAll(ctx context.Context) ([]*entity.TaskResult, error)
	GetByStockCode(ctx context.Context, stockCode string) ([]*entity.TaskResult, error)
	GetByTimeRange(ctx context.Context, startTime, endTime time.Time) ([]*entity.TaskResult, error)
	DeleteByTaskID(ctx context.Context, taskID uint) error
	BatchCreate(ctx context.Context, results []*entity.TaskResult) error
}

// KLineRepository K线数据仓储接口
type KLineRepository interface {
	BatchCreate(ctx context.Context, klines []*entity.StockKLine) error
	GetByStockCode(ctx context.Context, stockCode string, limit int) ([]*entity.StockKLine, error)
	GetByDateRange(ctx context.Context, stockCode string, start, end time.Time) ([]*entity.StockKLine, error)
	GetLatestDate(ctx context.Context, stockCode string) (*time.Time, error)
	DeleteByStockCode(ctx context.Context, stockCode string) error
}

// WatchlistRepository 自选股仓储接口
type WatchlistRepository interface {
	Create(ctx context.Context, item *entity.Watchlist) error
	Delete(ctx context.Context, id uint) error
	DeleteAll(ctx context.Context, userID string) error
	GetAll(ctx context.Context, userID string) ([]*entity.Watchlist, error)
	GetByCode(ctx context.Context, userID string, stockCode string) (*entity.Watchlist, error)
}

// ProviderRepository 数据源提供者仓储接口
type ProviderRepository interface {
	Create(ctx context.Context, provider *entity.Provider) error
	Update(ctx context.Context, provider *entity.Provider) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*entity.Provider, error)
	GetAll(ctx context.Context) ([]*entity.Provider, error)
	GetActive(ctx context.Context) (*entity.Provider, error)
	GetByName(ctx context.Context, name string) (*entity.Provider, error)
	DeactivateAll(ctx context.Context) error
}

// StrategyRepository 策略仓储接口
type StrategyRepository interface {
	Create(ctx context.Context, strategy *entity.Strategy) error
	Update(ctx context.Context, strategy *entity.Strategy) error
	GetByID(ctx context.Context, id uint) (*entity.Strategy, error)
	GetByCode(ctx context.Context, code string) (*entity.Strategy, error)
	GetAll(ctx context.Context) ([]*entity.Strategy, error)
	GetAllActive(ctx context.Context) ([]*entity.Strategy, error)
}

// PositionRepository 持仓管理仓储接口
type PositionRepository interface {
	Create(ctx context.Context, p *entity.Position) error
	Update(ctx context.Context, p *entity.Position) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*entity.Position, error)
	GetByStockCode(ctx context.Context, stockCode string) (*entity.Position, error)
	GetHolding(ctx context.Context) ([]*entity.Position, error)
	GetAll(ctx context.Context, status string) ([]*entity.Position, error)
	GetClosedPositions(ctx context.Context) ([]*entity.Position, error)
}

// SimAccountRepository 交易账户仓储接口
type SimAccountRepository interface {
	Create(ctx context.Context, a *entity.SimAccount) error
	Update(ctx context.Context, a *entity.SimAccount) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*entity.SimAccount, error)
	GetAll(ctx context.Context) ([]*entity.SimAccount, error)
}

// SimOrderRepository 交易订单仓储接口
type SimOrderRepository interface {
	Create(ctx context.Context, o *entity.SimOrder) error
	Update(ctx context.Context, o *entity.SimOrder) error
	GetByID(ctx context.Context, id uint) (*entity.SimOrder, error)
	GetPending(ctx context.Context) ([]*entity.SimOrder, error)
	GetByAccount(ctx context.Context, accountID uint) ([]*entity.SimOrder, error)
	GetAll(ctx context.Context, status string) ([]*entity.SimOrder, error)
}

// SimTradeRepository 成交记录仓储接口
type SimTradeRepository interface {
	Create(ctx context.Context, t *entity.SimTrade) error
	GetByAccount(ctx context.Context, accountID uint) ([]*entity.SimTrade, error)
	GetByOrder(ctx context.Context, orderID uint) ([]*entity.SimTrade, error)
	GetAll(ctx context.Context) ([]*entity.SimTrade, error)
}

// TradeAccountRepository 交易中心账户仓储接口
type TradeAccountRepository interface {
	Create(ctx context.Context, a *entity.TradeAccount) error
	Update(ctx context.Context, a *entity.TradeAccount) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*entity.TradeAccount, error)
	GetAll(ctx context.Context) ([]*entity.TradeAccount, error)
}

// TradeOrderRepository 交易中心订单仓储接口
type TradeOrderRepository interface {
	Create(ctx context.Context, o *entity.TradeOrder) error
	Update(ctx context.Context, o *entity.TradeOrder) error
	GetByID(ctx context.Context, id uint) (*entity.TradeOrder, error)
	GetPending(ctx context.Context) ([]*entity.TradeOrder, error)
	GetByAccount(ctx context.Context, accountID uint) ([]*entity.TradeOrder, error)
	GetAll(ctx context.Context, status string) ([]*entity.TradeOrder, error)
}

// TradeTradeRepository 交易中心成交记录仓储接口
type TradeTradeRepository interface {
	Create(ctx context.Context, t *entity.TradeTrade) error
	GetByAccount(ctx context.Context, accountID uint) ([]*entity.TradeTrade, error)
	GetByOrder(ctx context.Context, orderID uint) ([]*entity.TradeTrade, error)
	GetAll(ctx context.Context) ([]*entity.TradeTrade, error)
}

// BacktestTaskRepository 回测任务仓储接口
type BacktestTaskRepository interface {
	Create(ctx context.Context, task *entity.BacktestTask) error
	Update(ctx context.Context, task *entity.BacktestTask) error
	GetByID(ctx context.Context, id uint) (*entity.BacktestTask, error)
	GetAll(ctx context.Context) ([]*entity.BacktestTask, error)
	Delete(ctx context.Context, id uint) error
}

// BacktestSignalRepository 回测信号详情仓储接口
type BacktestSignalRepository interface {
	BatchCreate(ctx context.Context, signals []*entity.BacktestSignal) error
	GetByTaskID(ctx context.Context, taskID uint) ([]*entity.BacktestSignal, error)
	DeleteByTaskID(ctx context.Context, taskID uint) error
}
