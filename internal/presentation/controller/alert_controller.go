package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shangnings/lake/internal/domain/service"
)

type AlertController struct {
	svc *service.AlertService
}

func NewAlertController(svc *service.AlertService) *AlertController {
	return &AlertController{svc: svc}
}

func (c *AlertController) List(ctx *gin.Context) {
	unreadOnly := ctx.Query("unread_only") == "true"
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "100"))
	alerts, err := c.svc.List(ctx.Request.Context(), unreadOnly, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"total": len(alerts), "items": alerts})
}

func (c *AlertController) UnreadCount(ctx *gin.Context) {
	count, err := c.svc.GetUnreadCount(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"count": count})
}

func (c *AlertController) MarkRead(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	if err := c.svc.MarkRead(ctx.Request.Context(), uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (c *AlertController) MarkAllRead(ctx *gin.Context) {
	if err := c.svc.MarkAllRead(ctx.Request.Context()); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (c *AlertController) Delete(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	if err := c.svc.Delete(ctx.Request.Context(), uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
