package mysql

import (
	"context"
	"time"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

// TaskRepositoryImpl 任务仓储实现
type TaskRepositoryImpl struct {
	db *gorm.DB
}

// NewTaskRepository 创建任务仓储
func NewTaskRepository(db *gorm.DB) persistence.TaskRepository {
	return &TaskRepositoryImpl{db: db}
}

// Create 创建任务
func (r *TaskRepositoryImpl) Create(ctx context.Context, task *entity.Task) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// Update 更新任务
func (r *TaskRepositoryImpl) Update(ctx context.Context, task *entity.Task) error {
	return r.db.WithContext(ctx).Model(&entity.Task{}).Where("id = ?", task.ID).Updates(map[string]interface{}{
		"name":            task.Name,
		"description":     task.Description,
		"executor_type":   task.ExecutorType,
		"strategy_id":     task.StrategyID,
		"strategy_name":   task.StrategyName,
		"period_type":     task.PeriodType,
		"kline_level":     task.KlineLevel,
		"stock_scope":     task.StockScope,
		"exchange_filter": task.ExchangeFilter,
		"target_stocks":   task.TargetStocks,
		"strategy_config": task.StrategyConfig,
		"at_hour":         task.AtHour,
		"at_minute":       task.AtMinute,
		"cron_expr":       task.CronExpr,
		"is_enabled":      task.IsEnabled,
	}).Error
}

// Delete 删除任务
func (r *TaskRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.Task{}).Error
}

// GetByID 根据 ID 获取任务
func (r *TaskRepositoryImpl) GetByID(ctx context.Context, id uint) (*entity.Task, error) {
	var task entity.Task
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&task).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

// GetAll 获取所有任务
func (r *TaskRepositoryImpl) GetAll(ctx context.Context) ([]*entity.Task, error) {
	var tasks []*entity.Task
	if err := r.db.WithContext(ctx).Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *TaskRepositoryImpl) List(ctx context.Context, page, size int) ([]*entity.Task, int64, error) {
	var tasks []*entity.Task
	var total int64
	query := r.db.WithContext(ctx).Model(&entity.Task{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * size
	if err := query.Offset(offset).Limit(size).Order("id DESC").Find(&tasks).Error; err != nil {
		return nil, 0, err
	}
	return tasks, total, nil
}

// GetByStatus 根据状态获取任务
func (r *TaskRepositoryImpl) GetByStatus(ctx context.Context, status string) ([]*entity.Task, error) {
	var tasks []*entity.Task
	if err := r.db.WithContext(ctx).Where("status = ?", status).Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// GetEnabledTasks 获取启用的任务
func (r *TaskRepositoryImpl) GetEnabledTasks(ctx context.Context) ([]*entity.Task, error) {
	var tasks []*entity.Task
	if err := r.db.WithContext(ctx).Where("is_enabled = ? AND status != ?", true, "running").Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// GetNextExecutionTasks 获取即将执行的任务
func (r *TaskRepositoryImpl) GetNextExecutionTasks(ctx context.Context) ([]*entity.Task, error) {
	var tasks []*entity.Task
	now := time.Now()
	if err := r.db.WithContext(ctx).Where("is_enabled = ? AND next_executed_at <= ? AND status != ?", 
		true, now, "running").Order("next_executed_at ASC").Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// UpdateStatus 更新任务状态
func (r *TaskRepositoryImpl) UpdateStatus(ctx context.Context, id uint, status string) error {
	return r.db.WithContext(ctx).Model(&entity.Task{}).Where("id = ?", id).Update("status", status).Error
}

// UpdateTaskComplete 更新任务完成信息
func (r *TaskRepositoryImpl) UpdateTaskComplete(ctx context.Context, id uint, status string, duration int, resultCount int) error {
	data := map[string]interface{}{
		"status":           status,
		"last_executed_at": time.Now(),
		"duration_seconds": duration,
		"result_count":     resultCount,
	}
	return r.db.WithContext(ctx).Model(&entity.Task{}).Where("id = ?", id).Updates(data).Error
}

// UpdateErrorMessage 更新错误信息
func (r *TaskRepositoryImpl) UpdateErrorMessage(ctx context.Context, id uint, message string) error {
	return r.db.WithContext(ctx).Model(&entity.Task{}).Where("id = ?", id).Update("error_message", message).Error
}

// GetLastExecution 获取最近执行记录
func (r *TaskRepositoryImpl) GetLastExecution(ctx context.Context, taskID uint) (*entity.TaskExecution, error) {
	var task entity.Task
	if err := r.db.WithContext(ctx).Where("id = ?", taskID).First(&task).Error; err != nil {
		return nil, err
	}

	return &entity.TaskExecution{
		TaskID:        task.ID,
		Status:        task.Status,
		StartTime:     task.CreatedAt,
		EndTime:       task.LastExecutedAt,
		DurationSec:   task.DurationSeconds,
		ResultCount:   task.ResultCount,
		ErrorMessage:  task.ErrorMessage,
	}, nil
}
