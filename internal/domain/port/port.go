package port

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/value_object"
)

// TaskExecutor 任务执行器接口
type TaskExecutor interface {
	Execute(ctx context.Context, task *entity.Task) *ExecuteResult
}

// ExecuteResult 执行结果
type ExecuteResult struct {
	Status       string // success / failed
	DurationSec  int
	ResultCount  int
	ErrorMessage string
}

// ExecuteParams 策略执行参数
type ExecuteParams struct {
	StrategyID     string
	StrategyIDs    string  // 逗号分隔的多策略ID
	CombineMethod  string  // union / intersection / weighted
	StockScope     string
	SectorID       *uint
	TargetStocks   string
	ExchangeFilter string
	MinScore       float64
	TopN           int
}

// StrategyExecutionService 策略执行服务接口
type StrategyExecutionService interface {
	Execute(ctx context.Context, taskID uint64, params *ExecuteParams) (*StrategyExecuteResult, error)
}

// StrategyExecuteResult 策略执行结果
type StrategyExecuteResult struct {
	Results       []value_object.Result
	TotalFound    int
	FilteredCount int
	StockCount    int
}
