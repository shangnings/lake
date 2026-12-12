package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shangnings/lake/internal/domain/service"
)

type ResultController struct {
	service *service.EngineService
}

func NewResultController(svc *service.EngineService) *ResultController {
	return &ResultController{service: svc}
}

func (c *ResultController) ListResults(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"total": 0, "items": []gin.H{}})
}

func (c *ResultController) GetResult(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"id": ctx.Param("id")})
}
