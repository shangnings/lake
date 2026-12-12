package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shangnings/lake/internal/domain/service"
)

type DetailController struct {
	service *service.DetailService
}

func NewDetailController(svc *service.DetailService) *DetailController {
	return &DetailController{service: svc}
}

func (c *DetailController) GetIframeURL(ctx *gin.Context) {
	stockCode := ctx.Query("stock_code")
	platform := ctx.DefaultQuery("platform", "tonghuashun")
	url := c.service.GetIframeURL(stockCode, platform)
	ctx.JSON(http.StatusOK, gin.H{"url": url, "platform": platform})
}
