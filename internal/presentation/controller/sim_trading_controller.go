package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shangnings/lake/internal/domain/service"
)

type SimTradingController struct {
	service *service.SimTradingService
}

func NewSimTradingController(service *service.SimTradingService) *SimTradingController {
	return &SimTradingController{service: service}
}

// CreateAccount 创建交易账户
func (c *SimTradingController) CreateAccount(ctx *gin.Context) {
	var req struct {
		Name              string  `json:"name" binding:"required"`
		InitialBalance    float64 `json:"initial_balance" binding:"required"`
		StrategyID        string  `json:"strategy_id"`
		TradeAmount       float64 `json:"trade_amount"`
		ExchangeFilter    string  `json:"exchange_filter"`
		TopN              int     `json:"top_n"`
		MinScore          float64 `json:"min_score"`
		MaxPositions      int     `json:"max_positions"`
		MaxPerPositionPct float64 `json:"max_per_position_pct"`
		DiversifySectors  bool    `json:"diversify_sectors"`
		StopPercent       float64 `json:"stop_percent"`
		TakeProfitPercent float64 `json:"take_profit_percent"`
		SmartPricing      bool    `json:"smart_pricing"`
		SlippagePct       float64 `json:"slippage_pct"`
		OrderTimeoutMin   int     `json:"order_timeout_min"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	svcReq := &service.CreateAccountRequest{
		Name:              req.Name,
		InitialBalance:    req.InitialBalance,
		StrategyID:        req.StrategyID,
		TradeAmount:       req.TradeAmount,
		ExchangeFilter:    req.ExchangeFilter,
		TopN:              req.TopN,
		MinScore:          req.MinScore,
		MaxPositions:      req.MaxPositions,
		MaxPerPositionPct: req.MaxPerPositionPct,
		DiversifySectors:  req.DiversifySectors,
		StopPercent:       req.StopPercent,
		TakeProfitPercent: req.TakeProfitPercent,
		SmartPricing:      req.SmartPricing,
		SlippagePct:       req.SlippagePct,
		OrderTimeoutMin:   req.OrderTimeoutMin,
	}
	account, err := c.service.CreateAccount(ctx.Request.Context(), svcReq)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, account)
}

// ListAccounts 获取账户列表
func (c *SimTradingController) ListAccounts(ctx *gin.Context) {
	accounts, err := c.service.ListAccounts(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"total": len(accounts), "items": accounts})
}

// AccountSummary 获取账户概览
func (c *SimTradingController) AccountSummary(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	summary, err := c.service.GetAccountSummary(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, summary)
}

// AccountDetail 获取账户详情（含统计）
func (c *SimTradingController) AccountDetail(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	detail, err := c.service.GetAccountDetail(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, detail)
}

// UpdateAccount 更新账户
func (c *SimTradingController) UpdateAccount(ctx *gin.Context) {
	var req service.CreateAccountRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
		return
	}
	req.ID = uint(id)

	account, err := c.service.UpdateAccount(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "更新成功", "account": account})
}

// DeleteAccount 删除账户
func (c *SimTradingController) DeleteAccount(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := c.service.DeleteAccount(ctx.Request.Context(), uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// ToggleAccount 启用/停用账户
func (c *SimTradingController) ToggleAccount(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.service.ToggleAccount(ctx.Request.Context(), uint(id), req.Enabled); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "操作成功"})
}

// PlaceOrder 下单
func (c *SimTradingController) PlaceOrder(ctx *gin.Context) {
	var req struct {
		AccountID    uint    `json:"account_id" binding:"required"`
		StockCode    string  `json:"stock_code" binding:"required"`
		StockName    string  `json:"stock_name" binding:"required"`
		Direction    string  `json:"direction" binding:"required"`
		OrderType    string  `json:"order_type" binding:"required"`
		Price        float64 `json:"price"`
		Quantity     int     `json:"quantity" binding:"required"`
		StrategyName string  `json:"strategy_name"`
		Memo         string  `json:"memo"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	svcReq := &service.PlaceOrderRequest{
		AccountID:    req.AccountID,
		StockCode:    req.StockCode,
		StockName:    req.StockName,
		Direction:    req.Direction,
		OrderType:    req.OrderType,
		Price:        req.Price,
		Quantity:     req.Quantity,
		StrategyName: req.StrategyName,
		Memo:         req.Memo,
	}

	order, err := c.service.PlaceOrder(ctx.Request.Context(), svcReq)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, order)
}

// ListOrders 获取订单列表
func (c *SimTradingController) ListOrders(ctx *gin.Context) {
	status := ctx.Query("status")
	accountIDStr := ctx.Query("account_id")
	var accountID uint
	if accountIDStr != "" {
		id, err := strconv.ParseUint(accountIDStr, 10, 64)
		if err == nil {
			accountID = uint(id)
		}
	}

	orders, err := c.service.ListOrders(ctx.Request.Context(), status, accountID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"total": len(orders), "items": orders})
}

// GetOrder 获取订单详情
func (c *SimTradingController) GetOrder(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	order, err := c.service.GetOrder(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "订单不存在"})
		return
	}
	ctx.JSON(http.StatusOK, order)
}

// CancelOrder 撤单
func (c *SimTradingController) CancelOrder(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := c.service.CancelOrder(ctx.Request.Context(), uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "撤单成功"})
}

// ListTrades 获取成交记录
func (c *SimTradingController) ListTrades(ctx *gin.Context) {
	accountIDStr := ctx.Query("account_id")
	var accountID uint
	if accountIDStr != "" {
		id, err := strconv.ParseUint(accountIDStr, 10, 64)
		if err == nil {
			accountID = uint(id)
		}
	}

	trades, err := c.service.ListTrades(ctx.Request.Context(), accountID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"total": len(trades), "items": trades})
}

// Performance 获取账户绩效统计
func (c *SimTradingController) Performance(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	report, err := c.service.GetPerformance(ctx.Request.Context(), uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, report)
}
