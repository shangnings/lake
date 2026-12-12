package executor

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/port"
	"github.com/shangnings/lake/internal/domain/value_object"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

// GoStrategyExecutor Go 策略执行器
// 使用 StrategyRegistry 中的 Go 原生策略执行选股
type GoStrategyExecutor struct {
	strategyRegistry *value_object.StrategyRegistry
	stockRepo        persistence.StockRepository
	resultRepo       persistence.TaskResultRepository
	executionService port.StrategyExecutionService
}

// NewGoStrategyExecutor 创建 Go 策略执行器
func NewGoStrategyExecutor(
	strategyRegistry *value_object.StrategyRegistry,
	stockRepo persistence.StockRepository,
	resultRepo persistence.TaskResultRepository,
	executionService port.StrategyExecutionService,
) *GoStrategyExecutor {
	return &GoStrategyExecutor{
		strategyRegistry: strategyRegistry,
		stockRepo:        stockRepo,
		resultRepo:       resultRepo,
		executionService: executionService,
	}
}

// Execute 执行 Go 策略选股
func (e *GoStrategyExecutor) Execute(ctx context.Context, task *entity.Task) *port.ExecuteResult {
	startTime := time.Now()
	log.Info().Uint("taskID", task.ID).Str("strategy", task.StrategyID).Msg("[GoExecutor] 开始执行 Go 策略")

	// 构建执行参数
	params := &port.ExecuteParams{
		StrategyID:     task.StrategyID,
		StrategyIDs:    task.StrategyIDs,
		CombineMethod:  task.CombineMethod,
		StockScope:     task.StockScope,
		SectorID:       task.SectorID,
		TargetStocks:   task.TargetStocks,
		ExchangeFilter: task.ExchangeFilter,
		MinScore:       float64(task.MinScore),
		TopN:           task.TopN,
	}

	// 委托给执行服务执行
	result, err := e.executionService.Execute(ctx, uint64(task.ID), params)
	if err != nil {
		return &port.ExecuteResult{
			Status:       "failed",
			DurationSec:  int(time.Since(startTime).Seconds()),
			ResultCount:  0,
			ErrorMessage: fmt.Sprintf("策略执行失败: %v", err),
		}
	}

	// 先清除旧结果
	_ = e.resultRepo.DeleteByTaskID(ctx, task.ID)

	// 保存新结果
	if len(result.Results) > 0 {
		entities := make([]*entity.TaskResult, len(result.Results))
		for i, r := range result.Results {
			entities[i] = &entity.TaskResult{
				TaskID:            task.ID,
				StockCode:         r.StockCode,
				FullCode:          deriveFullCode(r.StockCode),
				StockName:         r.StockName,
				StrategyName:      "",
				CalculationResult: r.CalculationResult,
				PeriodMatch:       r.PeriodMatch,
				Score:             math.Round(r.Score*100) / 100,
				MatchTime:         time.Now(),
			}
		}

		if err := e.resultRepo.BatchCreate(ctx, entities); err != nil {
			log.Error().Err(err).Uint("taskID", task.ID).Msg("[GoExecutor] 保存结果失败")
			return &port.ExecuteResult{
				Status:       "failed",
				DurationSec:  int(time.Since(startTime).Seconds()),
				ResultCount:  0,
				ErrorMessage: fmt.Sprintf("保存结果失败: %v", err),
			}
		}

		log.Info().Uint("taskID", task.ID).Int("count", len(result.Results)).Msg("[GoExecutor] 结果已保存")
	}

	duration := int(time.Since(startTime).Seconds())
	log.Info().
		Uint("taskID", task.ID).
		Int("results", len(result.Results)).
		Int("duration", duration).
		Msg("[GoExecutor] Go 策略执行完成")

	return &port.ExecuteResult{
		Status:       "success",
		DurationSec:  duration,
		ResultCount:  len(result.Results),
		ErrorMessage: "",
	}
}

// deriveFullCode 根据股票代码推导带交易所后缀的完整代码
func deriveFullCode(code string) string {
	if len(code) < 6 {
		return code
	}
	prefix := ""
	first := code[0]
	if first >= '0' && first <= '2' {
		prefix = "SH"
	} else if first >= '3' {
		prefix = "SZ"
	}
	return prefix + code
}
