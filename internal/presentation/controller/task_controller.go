package controller

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/service"
)

// TaskController 任务控制器
type TaskController struct {
	taskService *service.TaskService
}

// NewTaskController 创建任务控制器
func NewTaskController(taskService *service.TaskService) *TaskController {
	return &TaskController{taskService: taskService}
}

// GetTaskByID 辅助方法
func (c *TaskController) GetTaskByID(ctx context.Context, taskID uint) (*entity.Task, error) {
	return c.taskService.GetByID(ctx, taskID)
}

// DeleteTaskByID 辅助方法
func (c *TaskController) DeleteTaskByID(ctx context.Context, taskID uint) error {
	return c.taskService.Delete(ctx, taskID)
}

// ListTasks 获取任务列表（分页）
func (c *TaskController) ListTasks(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(ctx.DefaultQuery("size", "20"))

	tasks, total, err := c.taskService.ListTasksPaginated(ctx.Request.Context(), page, size)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	taskList := make([]gin.H, len(tasks))
	for i, task := range tasks {
		taskList[i] = gin.H{
			"id":              task.ID,
			"name":            task.Name,
			"description":     task.Description,
			"strategy_id":     task.StrategyID,
			"strategy_name":   task.StrategyName,
			"period_type":     task.PeriodType,
			"period_value":    task.PeriodValue,
			"cron_expr":       task.CronExpr,
			"at_hour":         task.AtHour,
			"at_minute":       task.AtMinute,
			"kline_level":     task.KlineLevel,
			"stock_scope":     task.StockScope,
			"exchange_filter": task.ExchangeFilter,
			"status":          task.Status,
			"is_enabled":      task.IsEnabled,
			"result_count":    task.ResultCount,
			"sim_account_id":  task.SimAccountID,
			"created_at":      task.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total": total,
		"items": taskList,
	})
}

// CreateTask 创建任务
func (c *TaskController) CreateTask(ctx *gin.Context) {
	var task entity.Task
	if err := ctx.ShouldBindJSON(&task); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.taskService.CreateTask(ctx.Request.Context(), &task); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"id":      task.ID,
		"message": "Task created successfully",
	})
}

// GetTask 获取任务详情
func (c *TaskController) GetTask(ctx *gin.Context) {
	taskID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	task, err := c.GetTaskByID(ctx.Request.Context(), uint(taskID))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":              task.ID,
		"name":            task.Name,
		"description":     task.Description,
		"strategy_id":     task.StrategyID,
		"strategy_name":   task.StrategyName,
		"sector_id":       task.SectorID,
		"period_type":     task.PeriodType,
		"period_value":    task.PeriodValue,
		"cron_expr":       task.CronExpr,
		"at_hour":         task.AtHour,
		"at_minute":       task.AtMinute,
		"kline_level":     task.KlineLevel,
		"stock_scope":     task.StockScope,
		"exchange_filter": task.ExchangeFilter,
		"target_stocks":   task.TargetStocks,
		"strategy_config": task.StrategyConfig,
		"status":          task.Status,
		"is_enabled":      task.IsEnabled,
		"result_count":    task.ResultCount,
		"sim_account_id":  task.SimAccountID,
		"created_at":      task.CreatedAt.Format("2006-01-02 15:04:05"),
	})
}

// UpdateTask 更新任务
func (c *TaskController) UpdateTask(ctx *gin.Context) {
	taskID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	existing, err := c.taskService.GetByID(ctx.Request.Context(), uint(taskID))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	var req entity.Task
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.StrategyID != "" {
		existing.StrategyID = req.StrategyID
	}
	if req.StrategyName != "" {
		existing.StrategyName = req.StrategyName
	}
	if req.PeriodType != "" {
		existing.PeriodType = req.PeriodType
	}
	if req.PeriodValue != 0 {
		existing.PeriodValue = req.PeriodValue
	}
	if req.AtHour > 0 {
		existing.AtHour = req.AtHour
	}
	if req.AtMinute >= 0 {
		existing.AtMinute = req.AtMinute
	}
	if req.KlineLevel != "" {
		existing.KlineLevel = req.KlineLevel
	}
	if req.StockScope != "" {
		existing.StockScope = req.StockScope
	}
	if req.ExchangeFilter != "" {
		existing.ExchangeFilter = req.ExchangeFilter
	}
	if len(req.TargetStocks) > 0 {
		existing.TargetStocks = req.TargetStocks
	}
	if req.StrategyConfig != "" {
		existing.StrategyConfig = req.StrategyConfig
	}
	if req.ExecutorType != "" {
		existing.ExecutorType = req.ExecutorType
	}

	// SimAccountID 可设置为 null（解除绑定）或具体值
	existing.SimAccountID = req.SimAccountID

	if err := c.taskService.UpdateTask(ctx.Request.Context(), existing); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteTask 删除任务
func (c *TaskController) DeleteTask(ctx *gin.Context) {
	taskID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	if err := c.DeleteTaskByID(ctx.Request.Context(), uint(taskID)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

// RetryTask 重试失败任务
func (c *TaskController) RetryTask(ctx *gin.Context) {
	taskID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	if err := c.taskService.ExecuteTask(ctx.Request.Context(), taskID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Task retry initiated"})
}

// ToggleTask 切换任务启用状态
func (c *TaskController) ToggleTask(ctx *gin.Context) {
	taskID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	task, err := c.taskService.GetByID(ctx.Request.Context(), uint(taskID))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	task.IsEnabled = !task.IsEnabled
	if err := c.taskService.UpdateTask(ctx.Request.Context(), task); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"is_enabled": task.IsEnabled})
}

// ExecuteTask 执行任务（通过 TaskService 统一调度）
func (c *TaskController) ExecuteTask(ctx *gin.Context) {
	taskID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	// 委托 TaskService 统一调度（根据任务的 executor_type 分发到 go 或 python）
	go func(id uint64) {
		if err := c.taskService.ExecuteTask(context.Background(), id); err != nil {
			log.Error().Uint64("taskID", id).Err(err).Msg("Task execution failed")
		}
	}(taskID)

	ctx.JSON(http.StatusOK, gin.H{"message": "任务已触发执行", "task_id": taskID})
}

// GetTaskResults 获取任务结果
func (c *TaskController) GetTaskResults(ctx *gin.Context) {
	taskID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(ctx.DefaultQuery("size", "20"))

	detail, err := c.taskService.GetTaskResults(ctx.Request.Context(), taskID, page, size)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"task":          detail.Task,
		"execution":     detail.Execution,
		"results":       detail.Results,
		"total_results": detail.TotalResults,
	})
}
