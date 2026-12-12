package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/service"
)

type PositionController struct {
	service *service.PositionService
}

func NewPositionController(service *service.PositionService) *PositionController {
	return &PositionController{service: service}
}

// Create 创建持仓记录
func (c *PositionController) Create(ctx *gin.Context) {
	var req struct {
		StockCode   string     `json:"stock_code" binding:"required"`
		StockName   string     `json:"stock_name" binding:"required"`
		Shares      int        `json:"shares" binding:"required"`
		CostPrice   float64    `json:"cost_price" binding:"required"`
		BuyDate     *time.Time `json:"buy_date"`
		StopPercent float64    `json:"stop_percent" binding:"required"`
		Memo        string     `json:"memo"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p := &entity.Position{
		StockCode:   req.StockCode,
		StockName:   req.StockName,
		Shares:      req.Shares,
		CostPrice:   req.CostPrice,
		BuyDate:     req.BuyDate,
		StopPercent: req.StopPercent,
		Memo:        req.Memo,
	}
	if err := c.service.Create(ctx.Request.Context(), p); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"message": "创建成功", "id": p.ID})
}

// List 获取持仓记录列表，支持 ?status=holding 过滤
func (c *PositionController) List(ctx *gin.Context) {
	status := ctx.Query("status")
	list, err := c.service.List(ctx.Request.Context(), status)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"total": len(list), "items": list})
}

// Get 获取持仓记录详情
func (c *PositionController) Get(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	p, err := c.service.GetByID(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}
	ctx.JSON(http.StatusOK, p)
}

// Update 修改持仓参数，重置状态为 holding
func (c *PositionController) Update(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var req struct {
		StockCode   string     `json:"stock_code" binding:"required"`
		StockName   string     `json:"stock_name" binding:"required"`
		Shares      int        `json:"shares" binding:"required"`
		CostPrice   float64    `json:"cost_price" binding:"required"`
		BuyDate     *time.Time `json:"buy_date"`
		StopPercent float64    `json:"stop_percent" binding:"required"`
		Memo        string     `json:"memo"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p := &entity.Position{
		ID:          uint(id),
		StockCode:   req.StockCode,
		StockName:   req.StockName,
		Shares:      req.Shares,
		CostPrice:   req.CostPrice,
		BuyDate:     req.BuyDate,
		StopPercent: req.StopPercent,
		Memo:        req.Memo,
	}
	if err := c.service.Update(ctx.Request.Context(), p); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "更新成功", "id": p.ID})
}

// Delete 删除持仓记录（改为提示使用平仓接口）
func (c *PositionController) Delete(ctx *gin.Context) {
	ctx.JSON(http.StatusBadRequest, gin.H{"error": "请使用平仓接口 POST /api/positions/:id/close"})
}

// Close 平仓
func (c *PositionController) Close(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var req struct {
		ClosePrice float64    `json:"close_price" binding:"required"`
		ClosedAt   *time.Time `json:"closed_at"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	closedAt := req.ClosedAt
	if closedAt == nil {
		now := time.Now()
		closedAt = &now
	}

	if err := c.service.Close(ctx.Request.Context(), uint(id), req.ClosePrice, *closedAt); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "平仓成功"})
}

// Stats 持仓统计概览
func (c *PositionController) Stats(ctx *gin.Context) {
	stats, err := c.service.GetStats(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, stats)
}

// ProfitTrend 收益走势数据
func (c *PositionController) ProfitTrend(ctx *gin.Context) {
	trend, err := c.service.GetProfitTrend(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, trend)
}
