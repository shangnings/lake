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

type BacktestController struct {
	svc *service.BacktestService
}

func NewBacktestController(svc *service.BacktestService) *BacktestController {
	return &BacktestController{svc: svc}
}

// CreateTask POST /api/backtest/tasks — 触发新回测
func (c *BacktestController) CreateTask(ctx *gin.Context) {
	var req struct {
		Name        string `json:"name"`
		StrategyID  string `json:"strategy_id" binding:"required"`
		StartDate   string `json:"start_date"`
		EndDate     string `json:"end_date"`
		StockPool   string `json:"stock_pool"`
		ForwardDays int    `json:"forward_days"`
		MaxKLines   int    `json:"max_klines"`
		MaxSignals  int    `json:"max_signals"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task := &entity.BacktestTask{
		Name:        req.Name,
		StrategyID:  req.StrategyID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		StockPool:   req.StockPool,
		ForwardDays: req.ForwardDays,
		MaxKLines:   req.MaxKLines,
		MaxSignals:  req.MaxSignals,
	}

	if err := c.svc.CreateTask(ctx.Request.Context(), task); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 异步执行回测（使用 background context，避免 HTTP 请求结束导致上下文取消）
	go func() {
		bgCtx := context.Background()
		if err := c.svc.RunTask(bgCtx, task); err != nil {
			log.Warn().Err(err).Uint("task_id", task.ID).Msg("[Backtest] 回测执行失败")
		}
	}()

	ctx.JSON(http.StatusCreated, task)
}

// ListTasks GET /api/backtest/tasks — 回测任务列表
func (c *BacktestController) ListTasks(ctx *gin.Context) {
	tasks, err := c.svc.GetAllTasks(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"total": len(tasks), "items": tasks})
}

// GetTask GET /api/backtest/tasks/:id — 任务详情（含信号）
func (c *BacktestController) GetTask(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	task, err := c.svc.GetTaskByID(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "回测任务不存在"})
		return
	}

	signals, err := c.svc.GetSignalsByTaskID(ctx.Request.Context(), task.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"task":    task,
		"signals": signals,
	})
}

// DeleteTask DELETE /api/backtest/tasks/:id — 删除回测任务
func (c *BacktestController) DeleteTask(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := c.svc.DeleteTask(ctx.Request.Context(), uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
