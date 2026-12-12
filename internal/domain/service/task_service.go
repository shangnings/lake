package service

import (
	"context"
	"time"

	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/port"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"github.com/shangnings/lake/internal/domain/value_object"
)

// TaskService 任务服务
type TaskService struct {
	taskRepo         persistence.TaskRepository
	resultRepo       persistence.TaskResultRepository
	strategyRegistry *value_object.StrategyRegistry
	goExecutor       port.TaskExecutor
	pythonExecutor   port.TaskExecutor
	tradingSvc       *SimTradingService
}

// NewTaskService 创建任务服务
func NewTaskService(
	taskRepo persistence.TaskRepository,
	resultRepo persistence.TaskResultRepository,
	strategyRegistry *value_object.StrategyRegistry,
	goExecutor port.TaskExecutor,
	pythonExecutor port.TaskExecutor,
	tradingSvc *SimTradingService,
) *TaskService {
	return &TaskService{
		taskRepo:         taskRepo,
		resultRepo:       resultRepo,
		strategyRegistry: strategyRegistry,
		goExecutor:       goExecutor,
		pythonExecutor:   pythonExecutor,
		tradingSvc:       tradingSvc,
	}
}

func (s *TaskService) GetAll(ctx context.Context) ([]*entity.Task, error) {
	return s.taskRepo.GetAll(ctx)
}

func (s *TaskService) GetByID(ctx context.Context, id uint) (*entity.Task, error) {
	return s.taskRepo.GetByID(ctx, id)
}

func (s *TaskService) Create(ctx context.Context, task *entity.Task) error {
	return s.taskRepo.Create(ctx, task)
}

func (s *TaskService) Update(ctx context.Context, task *entity.Task) error {
	return s.taskRepo.Update(ctx, task)
}

func (s *TaskService) Delete(ctx context.Context, id uint) error {
	return s.taskRepo.Delete(ctx, id)
}

// ListTasksPaginated 分页获取任务列表
func (s *TaskService) ListTasksPaginated(ctx context.Context, page, size int) ([]*entity.Task, int64, error) {
	return s.taskRepo.List(ctx, page, size)
}

// CreateTask 创建任务
func (s *TaskService) CreateTask(ctx context.Context, task *entity.Task) error {
	return s.taskRepo.Create(ctx, task)
}

// UpdateTask 更新任务
func (s *TaskService) UpdateTask(ctx context.Context, task *entity.Task) error {
	return s.taskRepo.Update(ctx, task)
}

// TaskInfo 调度任务信息
type TaskInfo struct {
	ID         uint
	PeriodType string
	AtHour     int
	AtMinute   int
	CronExpr   string
}

// GetEnabledTasks 获取已启用的任务列表
func (s *TaskService) GetEnabledTasks(ctx context.Context) ([]*TaskInfo, error) {
	tasks, err := s.taskRepo.GetEnabledTasks(ctx)
	if err != nil {
		return nil, err
	}
	infos := make([]*TaskInfo, len(tasks))
	for i, t := range tasks {
		infos[i] = &TaskInfo{
			ID:         t.ID,
			PeriodType: t.PeriodType,
			AtHour:     t.AtHour,
			AtMinute:   t.AtMinute,
			CronExpr:   t.CronExpr,
		}
	}
	return infos, nil
}

// TaskResultDetail 任务结果详情
type TaskResultDetail struct {
	Task         *entity.Task          `json:"task"`
	Execution    *entity.TaskExecution `json:"execution"`
	Results      []*entity.TaskResult  `json:"results"`
	TotalResults int64                 `json:"total_results"`
}

// GetTaskResults 获取任务结果
func (s *TaskService) GetTaskResults(ctx context.Context, taskID uint64, page, size int) (*TaskResultDetail, error) {
	task, err := s.taskRepo.GetByID(ctx, uint(taskID))
	if err != nil {
		return nil, err
	}

	results, total, err := s.resultRepo.GetByTaskID(ctx, uint(taskID), page, size)
	if err != nil {
		return nil, err
	}

	return &TaskResultDetail{
		Task:         task,
		Results:      results,
		TotalResults: total,
	}, nil
}

// ExecuteTask 执行指定任务
func (s *TaskService) ExecuteTask(ctx context.Context, taskID uint64) error {
	task, err := s.taskRepo.GetByID(ctx, uint(taskID))
	if err != nil {
		return err
	}

	// 更新状态为 running
	task.Status = "running"
	_ = s.taskRepo.Update(ctx, task)

	// 根据执行器类型选择执行器
	var result *port.ExecuteResult
	if task.ExecutorType == "python" {
		result = s.pythonExecutor.Execute(ctx, task)
	} else {
		result = s.goExecutor.Execute(ctx, task)
	}

	// 更新任务状态
	now := time.Now()
	task.Status = result.Status
	task.ResultCount = result.ResultCount
	task.DurationSeconds = result.DurationSec
	task.LastExecutedAt = &now

	if result.ErrorMessage != "" {
		task.ErrorMessage = result.ErrorMessage
	}

	// 更新任务的下次执行时间（如果有周期）
	if task.PeriodValue > 0 {
		next := calcNextExecTime(task.AtHour, task.AtMinute, task.PeriodType, task.PeriodValue)
		task.NextExecutedAt = &next
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return err
	}

	// 如果任务执行成功且绑定了模拟交易账户，触发自动交易
	if result.Status == "success" && task.SimAccountID != nil {
		go s.tradingSvc.AutoTradeFromResults(ctx, *task.SimAccountID, task.ID)
	}

	return nil
}

// calcNextExecTime 计算下次执行时间
func calcNextExecTime(atHour, atMinute int, periodType string, periodValue int) time.Time {
	now := time.Now()

	switch periodType {
	case "minute":
		return now.Add(time.Duration(periodValue) * time.Minute)
	case "hour":
		return now.Add(time.Duration(periodValue) * time.Hour)
	case "day":
		next := time.Date(now.Year(), now.Month(), now.Day(), atHour, atMinute, 0, 0, now.Location())
		if now.After(next) {
			next = next.AddDate(0, 0, periodValue)
		}
		return next
	case "week":
		next := time.Date(now.Year(), now.Month(), now.Day(), atHour, atMinute, 0, 0, now.Location())
		for now.After(next) {
			next = next.AddDate(0, 0, 7*periodValue)
		}
		return next
	default:
		return now.Add(24 * time.Hour)
	}
}
