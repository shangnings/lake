package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/service"
	"github.com/shangnings/lake/internal/infrastructure/seed"
	"gorm.io/gorm"
)

type SectorController struct {
	service       *service.SectorService
	db            *gorm.DB
	fuyaoAPIKey   string
}

func NewSectorController(svc *service.SectorService, db *gorm.DB, fuyaoAPIKey string) *SectorController {
	return &SectorController{service: svc, db: db, fuyaoAPIKey: fuyaoAPIKey}
}

func (c *SectorController) ListSectors(ctx *gin.Context) {
	sectors, err := c.service.ListSectors(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	items := make([]gin.H, len(sectors))
	for i, s := range sectors {
		items[i] = gin.H{
			"id": s.ID, "name": s.Name, "code": s.Code,
			"type": s.Type, "status": s.Status,
			"created_at": s.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}
	ctx.JSON(http.StatusOK, gin.H{"total": len(items), "items": items})
}

func (c *SectorController) CreateSector(ctx *gin.Context) {
	var req entity.Sector
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := c.service.CreateSector(ctx.Request.Context(), &req); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"id": req.ID})
}

func (c *SectorController) GetSector(ctx *gin.Context) {
	id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
	s, err := c.service.GetSector(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"id": s.ID, "name": s.Name, "code": s.Code,
		"type": s.Type, "status": s.Status,
	})
}

func (c *SectorController) UpdateSector(ctx *gin.Context) {
	id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
	var req entity.Sector
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = uint(id)
	if err := c.service.UpdateSector(ctx.Request.Context(), &req); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (c *SectorController) DeleteSector(ctx *gin.Context) {
	id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err := c.service.DeleteSector(ctx.Request.Context(), uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "ok"})
}

// UpdateSectors 更新板块数据（全量替换）
func (c *SectorController) UpdateSectors(ctx *gin.Context) {
	// 直接读取控制器中的 API Key
	baseURL := "https://fuyao.aicubes.cn"

	// 调用同花顺接口获取板块数据并全量替换
	count, err := seed.UpdateSectors(c.db, c.fuyaoAPIKey, baseURL)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("板块数据更新成功，共 %d 条", count),
		"count":   count,
	})
}
