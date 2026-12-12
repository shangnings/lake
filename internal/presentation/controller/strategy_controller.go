package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/service"
)

type StrategyController struct {
	service *service.StrategyService
}

func NewStrategyController(svc *service.StrategyService) *StrategyController {
	return &StrategyController{service: svc}
}

func (c *StrategyController) ListStrategies(ctx *gin.Context) {
	list, err := c.service.List(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	items := make([]gin.H, len(list))
	for i, s := range list {
		items[i] = gin.H{
			"id":          s.ID,
			"code":        s.Code,
			"name":        s.Name,
			"version":     s.Version,
			"description": s.Description,
			"config_json": s.ConfigJSON,
			"formula":     s.Formula,
			"is_active":   s.IsActive,
			"created_at":  s.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}
	ctx.JSON(http.StatusOK, gin.H{"total": len(items), "items": items})
}

func (c *StrategyController) RegisterStrategy(ctx *gin.Context) {
	var req entity.Strategy
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.service.Create(ctx.Request.Context(), &req); err != nil {
		log.Error().Err(err).Msg("Failed to create strategy")
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"id": req.ID, "message": "注册成功"})
}

func (c *StrategyController) UpdateStrategy(ctx *gin.Context) {
	id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)

	existing, err := c.service.GetByID(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "策略不存在"})
		return
	}

	var req entity.Strategy
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.Code != "" {
		existing.Code = req.Code
	}
	if req.Version != "" {
		existing.Version = req.Version
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.ConfigJSON != "" {
		existing.ConfigJSON = req.ConfigJSON
	}
	if req.Formula != "" {
		existing.Formula = req.Formula
	}
	existing.IsActive = req.IsActive

	if err := c.service.Update(ctx.Request.Context(), existing); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}
