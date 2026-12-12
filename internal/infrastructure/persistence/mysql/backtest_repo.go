package mysql

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

// BacktestTaskRepositoryImpl 回测任务仓储实现
type BacktestTaskRepositoryImpl struct {
	db *gorm.DB
}

// NewBacktestTaskRepository 创建回测任务仓储
func NewBacktestTaskRepository(db *gorm.DB) persistence.BacktestTaskRepository {
	return &BacktestTaskRepositoryImpl{db: db}
}

func (r *BacktestTaskRepositoryImpl) Create(ctx context.Context, task *entity.BacktestTask) error {
	return r.db.WithContext(ctx).Create(task).Error
}

func (r *BacktestTaskRepositoryImpl) Update(ctx context.Context, task *entity.BacktestTask) error {
	return r.db.WithContext(ctx).Save(task).Error
}

func (r *BacktestTaskRepositoryImpl) GetByID(ctx context.Context, id uint) (*entity.BacktestTask, error) {
	var task entity.BacktestTask
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&task).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *BacktestTaskRepositoryImpl) GetAll(ctx context.Context) ([]*entity.BacktestTask, error) {
	var tasks []*entity.BacktestTask
	if err := r.db.WithContext(ctx).Order("created_at desc").Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *BacktestTaskRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.BacktestTask{}).Error
}

// BacktestSignalRepositoryImpl 回测信号详情仓储实现
type BacktestSignalRepositoryImpl struct {
	db *gorm.DB
}

// NewBacktestSignalRepository 创建回测信号详情仓储
func NewBacktestSignalRepository(db *gorm.DB) persistence.BacktestSignalRepository {
	return &BacktestSignalRepositoryImpl{db: db}
}

func (r *BacktestSignalRepositoryImpl) BatchCreate(ctx context.Context, signals []*entity.BacktestSignal) error {
	if len(signals) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(signals).Error
}

func (r *BacktestSignalRepositoryImpl) GetByTaskID(ctx context.Context, taskID uint) ([]*entity.BacktestSignal, error) {
	var signals []*entity.BacktestSignal
	if err := r.db.WithContext(ctx).Where("task_id = ?", taskID).Order("signal_date asc").Find(&signals).Error; err != nil {
		return nil, err
	}
	return signals, nil
}

func (r *BacktestSignalRepositoryImpl) DeleteByTaskID(ctx context.Context, taskID uint) error {
	return r.db.WithContext(ctx).Where("task_id = ?", taskID).Delete(&entity.BacktestSignal{}).Error
}
