package controller

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shangnings/lake/internal/domain/service"
)

type CalendarController struct {
	svc *service.CalendarService
}

func NewCalendarController(svc *service.CalendarService) *CalendarController {
	return &CalendarController{svc: svc}
}

func (c *CalendarController) HandleEvent(ctx *gin.Context) {
	// 读取查询参数，默认今天和7天后
	now := time.Now()
	today := now.Format("2006-01-02")
	sevenDaysLater := now.AddDate(0, 0, 7).Format("2006-01-02")

	start := ctx.DefaultQuery("start", today)
	end := ctx.DefaultQuery("end", sevenDaysLater)
	refresh := ctx.Query("refresh") == "1" || ctx.Query("refresh") == "true"

	// 验证日期格式
	if _, err := time.Parse("2006-01-02", start); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid start date format, expected YYYY-MM-DD"})
		return
	}
	if _, err := time.Parse("2006-01-02", end); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid end date format, expected YYYY-MM-DD"})
		return
	}

	if refresh {
		if _, err := c.svc.SyncEvents(ctx.Request.Context(), start, end); err != nil {
			ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
	}

	events, err := c.svc.FetchEvents(ctx.Request.Context(), start, end)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"items": events, "total": len(events), "refreshed": refresh})
}
