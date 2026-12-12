package mysql

import (
	"context"
	"time"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

// TaskResultRepositoryImpl 任务结果仓储实现
type TaskResultRepositoryImpl struct {
	db *gorm.DB
}

// NewTaskResultRepository 创建任务结果仓储
func NewTaskResultRepository(db *gorm.DB) persistence.TaskResultRepository {
	return &TaskResultRepositoryImpl{db: db}
}

// Create 创建任务结果
func (r *TaskResultRepositoryImpl) Create(ctx context.Context, result *entity.TaskResult) error {
	return r.db.WithContext(ctx).Create(result).Error
}

// GetByTaskID 根据任务 ID 获取结果（分页）
func (r *TaskResultRepositoryImpl) GetByTaskID(ctx context.Context, taskID uint, page, size int) ([]*entity.TaskResult, int64, error) {
	var results []*entity.TaskResult
	var total int64

	if err := r.db.WithContext(ctx).Model(&entity.TaskResult{}).Where("task_id = ?", taskID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * size
	if err := r.db.WithContext(ctx).Where("task_id = ?", taskID).Order("match_time DESC").Offset(offset).Limit(size).Find(&results).Error; err != nil {
		return nil, 0, err
	}

	return results, total, nil
}

// GetAll 获取所有结果
func (r *TaskResultRepositoryImpl) GetAll(ctx context.Context) ([]*entity.TaskResult, error) {
	var results []*entity.TaskResult
	if err := r.db.WithContext(ctx).Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// GetByStockCode 根据股票代码获取结果
func (r *TaskResultRepositoryImpl) GetByStockCode(ctx context.Context, stockCode string) ([]*entity.TaskResult, error) {
	var results []*entity.TaskResult
	if err := r.db.WithContext(ctx).Where("stock_code = ?", stockCode).Order("match_time DESC").Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// GetByTimeRange 根据时间范围获取结果
func (r *TaskResultRepositoryImpl) GetByTimeRange(ctx context.Context, startTime, endTime time.Time) ([]*entity.TaskResult, error) {
	var results []*entity.TaskResult
	if err := r.db.WithContext(ctx).Where("match_time BETWEEN ? AND ?", startTime, endTime).Order("match_time DESC").Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// DeleteByTaskID 删除任务的所有结果
func (r *TaskResultRepositoryImpl) DeleteByTaskID(ctx context.Context, taskID uint) error {
	return r.db.WithContext(ctx).Where("task_id = ?", taskID).Delete(&entity.TaskResult{}).Error
}

// BatchCreate 批量创建任务结果
func (r *TaskResultRepositoryImpl) BatchCreate(ctx context.Context, results []*entity.TaskResult) error {
	if len(results) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(results, 200).Error
}
