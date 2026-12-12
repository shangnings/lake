package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/service"
)

type WatchlistController struct {
	service *service.WatchlistService
}

func NewWatchlistController(service *service.WatchlistService) *WatchlistController {
	return &WatchlistController{service: service}
}

func (c *WatchlistController) List(ctx *gin.Context) {
	userID := ctx.DefaultQuery("user_id", "default")
	items, err := c.service.List(ctx.Request.Context(), userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	result := make([]gin.H, len(items))
	for i, item := range items {
		result[i] = gin.H{
			"id":          item.ID,
			"stock_code":  item.StockCode,
			"full_code":   item.FullCode,
			"stock_name":  item.StockName,
			"sector_name": item.SectorName,
			"added_at":    item.AddedAt.Format("2006-01-02"),
		}
	}

	ctx.JSON(http.StatusOK, gin.H{"total": len(result), "items": result})
}

func (c *WatchlistController) Add(ctx *gin.Context) {
	var req entity.Watchlist
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := ctx.DefaultQuery("user_id", "default")
	if err := c.service.Add(ctx.Request.Context(), userID, &req); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"message": "添加成功"})
}

func (c *WatchlistController) Remove(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := c.service.Remove(ctx.Request.Context(), uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "移除成功"})
}

func (c *WatchlistController) Clear(ctx *gin.Context) {
	userID := ctx.DefaultQuery("user_id", "default")
	if err := c.service.Clear(ctx.Request.Context(), userID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "已清空"})
}
