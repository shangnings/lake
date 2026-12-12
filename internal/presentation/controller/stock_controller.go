package controller

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/service"
	"github.com/shangnings/lake/internal/infrastructure/market_data"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"github.com/shangnings/lake/internal/infrastructure/seed"
	"gorm.io/gorm"
)

type StockController struct {
	service      *service.SectorService
	db           *gorm.DB
	providerRepo persistence.ProviderRepository
	fuyaoAPIKey  string
}

func NewStockController(svc *service.SectorService, db *gorm.DB, providerRepo persistence.ProviderRepository, fuyaoAPIKey string) *StockController {
	return &StockController{service: svc, db: db, providerRepo: providerRepo, fuyaoAPIKey: fuyaoAPIKey}
}

func (c *StockController) ListStocks(ctx *gin.Context) {
	market, validMarket := normalizeStockMarket(ctx.Query("market"))
	if !validMarket {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "unsupported market, expected SH, SZ or BJ"})
		return
	}
	page := parsePositiveInt(ctx.DefaultQuery("page", "1"), 1, 0)
	size := parsePositiveInt(ctx.DefaultQuery("size", "20"), 20, 200)

	stocks, total, err := c.service.ListStocksByMarket(ctx.Request.Context(), market, page, size)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"total": total, "items": stockResponses(stocks)})
}

func (c *StockController) SearchStocks(ctx *gin.Context) {
	keyword := strings.TrimSpace(ctx.Query("keyword"))
	if keyword == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "keyword is required"})
		return
	}
	page := parsePositiveInt(ctx.DefaultQuery("page", "1"), 1, 0)
	size := parsePositiveInt(ctx.DefaultQuery("size", "20"), 20, 200)

	stocks, total, err := c.service.SearchStocksPaginated(ctx.Request.Context(), keyword, page, size)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"total": total, "items": stockResponses(stocks)})
}

func stockResponses(stocks []*entity.Stock) []gin.H {
	items := make([]gin.H, len(stocks))
	for i, s := range stocks {
		items[i] = gin.H{
			"id": s.ID, "code": s.Code, "full_code": s.FullCode,
			"name": s.Name, "name_en": s.NameEn,
			"region": s.Region, "instrument_type": s.InstrumentType,
			"sector_id": s.SectorID, "market": s.Market,
			"industry": s.Industry, "status": s.Status,
			"listing_date": s.ListingDate,
			"float_shares": s.FloatShares, "total_shares": s.TotalShares,
			"tick_size":  s.TickSize,
			"created_at": s.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}
	return items
}

func normalizeStockMarket(value string) (string, bool) {
	market := strings.ToUpper(strings.TrimSpace(value))
	switch market {
	case "", "ALL":
		return "", true
	case "SH", "SZ", "BJ":
		return market, true
	default:
		return "", false
	}
}

func parsePositiveInt(value string, fallback, max int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return fallback
	}
	if max > 0 && parsed > max {
		return max
	}
	return parsed
}

func (c *StockController) CreateStock(ctx *gin.Context) {
	var req entity.Stock
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := c.service.CreateStock(ctx.Request.Context(), &req); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"id": req.ID})
}

func (c *StockController) GetStock(ctx *gin.Context) {
	id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
	s, err := c.service.GetStock(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"id": s.ID, "code": s.Code, "full_code": s.FullCode,
		"name": s.Name, "name_en": s.NameEn,
		"region": s.Region, "instrument_type": s.InstrumentType,
		"market": s.Market, "industry": s.Industry, "status": s.Status,
		"listing_date": s.ListingDate,
		"float_shares": s.FloatShares, "total_shares": s.TotalShares, "tick_size": s.TickSize,
	})
}

func (c *StockController) GetStockName(ctx *gin.Context) {
	code := ctx.Param("id")
	if code == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "stock code is required"})
		return
	}

	if c.fuyaoAPIKey != "" {
		name, err := market_data.NewTongHuaShunProvider(c.fuyaoAPIKey).GetStockName(ctx.Request.Context(), code)
		if err == nil && name != "" {
			ctx.JSON(http.StatusOK, gin.H{"code": code, "name": name})
			return
		}
	}

	quote, err := market_data.NewEastMoneyProvider().GetLatestQuote(ctx.Request.Context(), code)
	if err != nil || quote.Name == "" {
		ctx.JSON(http.StatusNotFound, gin.H{"code": code, "name": "", "error": "stock name not found"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"code": code, "name": quote.Name})
}

func (c *StockController) UpdateStock(ctx *gin.Context) {
	id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
	var req entity.Stock
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = uint(id)
	if err := c.service.UpdateStock(ctx.Request.Context(), &req); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (c *StockController) ManualUpdate(ctx *gin.Context) {
	id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err := c.service.ManualUpdate(ctx.Request.Context(), uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "update triggered"})
}

// UpdateStocks 更新股票数据（全量替换，包含北交所）
func (c *StockController) UpdateStocks(ctx *gin.Context) {
	baseURL := "https://fuyao.aicubes.cn"

	// 调用同花顺接口获取全部 A 股（含北交所）并全量替换
	count, err := seed.UpdateStocks(c.db, c.fuyaoAPIKey, baseURL)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("股票数据更新成功，共 %d 条", count),
		"count":   count,
	})
}
