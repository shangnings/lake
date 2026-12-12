package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/port"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"github.com/shangnings/lake/internal/trading"

	market_data "github.com/shangnings/lake/internal/infrastructure/market_data"
)

// TradePlaceOrderRequest 交易中心下单请求
type TradePlaceOrderRequest struct {
	AccountID    uint    `json:"account_id"`
	StockCode    string  `json:"stock_code"`
	StockName    string  `json:"stock_name"`
	Direction    string  `json:"direction"`     // buy / sell
	OrderType    string  `json:"order_type"`    // market / limit / stop
	Price        float64 `json:"price"`         // 限价单/止损单用
	Quantity     int     `json:"quantity"`
	StrategyName string  `json:"strategy_name"`
	Memo         string  `json:"memo"`
}

// TradeAccountSummary 交易中心账户概览
type TradeAccountSummary struct {
	Account       *entity.TradeAccount `json:"account"`
	TotalAsset    float64              `json:"total_asset"`
	PositionValue float64              `json:"position_value"`
	TotalProfit   float64              `json:"total_profit"`
	TradeCount    int                  `json:"trade_count"`
}

// TradeAccountDetail 交易中心账户详情
type TradeAccountDetail struct {
	Account      *entity.TradeAccount `json:"account"`
	TotalAsset   float64              `json:"total_asset"`
	PositionVal  float64              `json:"position_value"`
	TotalProfit  float64              `json:"total_profit"`
	WinRate      float64              `json:"win_rate"`
	TotalTrades  int                  `json:"total_trades"`
	AvgReturn    float64              `json:"avg_return"`
	Holdings     []TradeHoldingItem   `json:"holdings"`
	RecentTrades []*entity.TradeTrade `json:"recent_trades"`
	Task         *entity.Task         `json:"task"`
}

// TradeHoldingItem 交易中心持仓项
type TradeHoldingItem struct {
	StockCode    string  `json:"stock_code"`
	StockName    string  `json:"stock_name"`
	Shares       int     `json:"shares"`
	CostPrice    float64 `json:"cost_price"`
	CurrentPrice float64 `json:"current_price"`
	MarketValue  float64 `json:"market_value"`
	ProfitPct    float64 `json:"profit_pct"`
}

// CreateAccountTradeRequest 交易中心创建/更新账户请求
type CreateAccountTradeRequest struct {
	ID                uint    `json:"id"`
	Name              string  `json:"name"`
	InitialBalance    float64 `json:"initial_balance"`
	StrategyID        string  `json:"strategy_id"`
	TradeAmount       float64 `json:"trade_amount"`
	ExchangeFilter    string  `json:"exchange_filter"`
	StockScope        string  `json:"stock_scope"`
	TargetStocks      string  `json:"target_stocks"`
	KlineLevel        string  `json:"kline_level"`
	SectorID          *uint   `json:"sector_id"`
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

// TradeExecutionProvider 交易中心执行器接口
type TradeExecutionProvider interface {
	PlaceOrder(ctx context.Context, account *entity.TradeAccount, order *entity.TradeOrder) error
	CancelOrder(ctx context.Context, order *entity.TradeOrder) error
}

// TradeTradingService 交易中心服务
type TradeTradingService struct {
	accountRepo      persistence.TradeAccountRepository
	orderRepo        persistence.TradeOrderRepository
	tradeRepo        persistence.TradeTradeRepository
	resultRepo       persistence.TaskResultRepository
	taskRepo         persistence.TaskRepository
	execution        TradeExecutionProvider
	marketDataSvc    market_data.MarketDataService
	executionService *StrategyExecutionService
}

func NewTradeTradingService(
	accountRepo persistence.TradeAccountRepository,
	orderRepo persistence.TradeOrderRepository,
	tradeRepo persistence.TradeTradeRepository,
	resultRepo persistence.TaskResultRepository,
	taskRepo persistence.TaskRepository,
	execution TradeExecutionProvider,
	marketDataSvc market_data.MarketDataService,
	executionService *StrategyExecutionService,
) *TradeTradingService {
	return &TradeTradingService{
		accountRepo:      accountRepo,
		orderRepo:        orderRepo,
		tradeRepo:        tradeRepo,
		resultRepo:       resultRepo,
		taskRepo:         taskRepo,
		execution:        execution,
		marketDataSvc:    marketDataSvc,
		executionService: executionService,
	}
}

// ExecuteStrategy 执行策略并自动交易
func (s *TradeTradingService) ExecuteStrategy(ctx context.Context, accountID uint) error {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return err
	}

	params := &port.ExecuteParams{
		StrategyID:     account.StrategyID,
		StockScope:     account.StockScope,
		SectorID:       account.SectorID,
		TargetStocks:   account.TargetStocks,
		ExchangeFilter: account.ExchangeFilter,
		MinScore:       float64(account.MinScore),
		TopN:           account.TopN,
	}

	result, err := s.executionService.Execute(ctx, 0, params)
	if err != nil {
		return err
	}

	if len(result.Results) == 0 {
		log.Info().Uint("account_id", accountID).Msg("[Trade] 无信号结果，跳过交易")
		return nil
	}

	for _, r := range result.Results {
		s.placeBuyOrder(ctx, account, r.StockCode, r.StockName)
	}
	return nil
}

// placeBuyOrder 根据策略结果下单买入
func (s *TradeTradingService) placeBuyOrder(ctx context.Context, account *entity.TradeAccount, stockCode, stockName string) {
	quote, err := s.marketDataSvc.GetLatestQuote(ctx, stockCode)
	if err != nil {
		log.Error().Err(err).Str("stock", stockCode).Msg("[Trade] 获取行情失败")
		return
	}
	price := quote.Current
	if price <= 0 {
		log.Error().Str("stock", stockCode).Float64("price", price).Msg("[Trade] 行情价格无效")
		return
	}

	quantity := trading.CalcBuyAmount(account.Cash, price, account.MaxPerPositionPct, account.TradeAmount)

	if float64(quantity)*price > account.Cash {
		log.Warn().Str("stock", stockCode).Msg("[Trade] 现金不足，跳过")
		return
	}

	order := &TradePlaceOrderRequest{
		AccountID:    account.ID,
		StockCode:    stockCode,
		StockName:    stockName,
		Direction:    "buy",
		OrderType:    "market",
		Quantity:     quantity,
		StrategyName: "auto_trade",
		Memo:         "策略执行自动交易",
	}

	if _, err := s.PlaceOrder(ctx, order); err != nil {
		log.Error().Err(err).Str("stock", stockCode).Msg("[Trade] 下单失败")
		return
	}

	log.Info().Str("stock", stockCode).Str("name", stockName).Int("qty", quantity).Float64("price", price).Msg("[Trade] 自动买入成功")
}

// CreateAccount 创建账户（同时创建绑定的自动交易任务）
func (s *TradeTradingService) CreateAccount(ctx context.Context, req *CreateAccountTradeRequest) (*entity.TradeAccount, error) {
	account := &entity.TradeAccount{
		Name:              req.Name,
		InitialBalance:    req.InitialBalance,
		Cash:              req.InitialBalance,
		StrategyID:        req.StrategyID,
		TradeAmount:       req.TradeAmount,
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
		Status:            "running",
	}
	if account.TradeAmount <= 0 {
		account.TradeAmount = 10000
	}
	if err := s.accountRepo.Create(ctx, account); err != nil {
		return nil, err
	}

	// 创建自动交易任务
	if req.StrategyID != "" {
		task := &entity.Task{
			Name:           fmt.Sprintf("%s-交易中心", req.Name),
			ExecutorType:   "go",
			StrategyID:     req.StrategyID,
			SimAccountID:   &account.ID,
			StockScope:     "all",
			ExchangeFilter: req.ExchangeFilter,
			PeriodType:     "day",
			IsEnabled:      true,
			Status:         "pending",
		}
		if task.ExchangeFilter == "" {
			task.ExchangeFilter = "SH,SZ"
		}
		if err := s.taskRepo.Create(ctx, task); err != nil {
			log.Error().Err(err).Msg("[Trade] 创建自动交易任务失败")
		}
	}

	return account, nil
}

// ListAccounts 获取账户列表
func (s *TradeTradingService) ListAccounts(ctx context.Context) ([]*entity.TradeAccount, error) {
	return s.accountRepo.GetAll(ctx)
}

// DeleteAccount 删除账户
func (s *TradeTradingService) DeleteAccount(ctx context.Context, id uint) error {
	return s.accountRepo.Delete(ctx, id)
}

// UpdateAccount 更新账户配置
func (s *TradeTradingService) UpdateAccount(ctx context.Context, req *CreateAccountTradeRequest) (*entity.TradeAccount, error) {
	account, err := s.accountRepo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("账户不存在: %w", err)
	}

	if req.Name != "" {
		account.Name = req.Name
	}
	if req.StrategyID != "" {
		account.StrategyID = req.StrategyID
	}
	if req.TradeAmount > 0 {
		account.TradeAmount = req.TradeAmount
	}
	if req.ExchangeFilter != "" {
		account.ExchangeFilter = req.ExchangeFilter
	}
	if req.StockScope != "" {
		account.StockScope = req.StockScope
	}
	if req.KlineLevel != "" {
		account.KlineLevel = req.KlineLevel
	}
	account.TargetStocks = req.TargetStocks
	account.SectorID = req.SectorID
	account.TopN = req.TopN
	account.MinScore = req.MinScore
	account.MaxPositions = req.MaxPositions
	account.MaxPerPositionPct = req.MaxPerPositionPct
	account.DiversifySectors = req.DiversifySectors
	account.StopPercent = req.StopPercent
	account.TakeProfitPercent = req.TakeProfitPercent
	account.SmartPricing = req.SmartPricing
	account.SlippagePct = req.SlippagePct
	account.OrderTimeoutMin = req.OrderTimeoutMin

	if err := s.accountRepo.Update(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

// ToggleAccount 启用/停用账户
func (s *TradeTradingService) ToggleAccount(ctx context.Context, id uint, enabled bool) error {
	account, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if enabled {
		account.Status = "running"
	} else {
		account.Status = "paused"
	}
	return s.accountRepo.Update(ctx, account)
}

// GetAccountSummary 获取账户概览
func (s *TradeTradingService) GetAccountSummary(ctx context.Context, accountID uint) (*TradeAccountSummary, error) {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("账户不存在: %w", err)
	}

	trades, err := s.tradeRepo.GetByAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}

	type holding struct {
		quantity int
		cost     float64
		code     string
		name     string
	}
	holdings := make(map[string]*holding)

	var tradeCount int
	for _, t := range trades {
		tradeCount++
		h, ok := holdings[t.StockCode]
		if !ok {
			h = &holding{code: t.StockCode, name: t.StockName}
			holdings[t.StockCode] = h
		}
		if t.Direction == "buy" {
			h.quantity += t.Quantity
			h.cost += t.Amount
		} else {
			h.quantity -= t.Quantity
			h.cost -= t.Amount
		}
	}

	var positionValue float64
	for _, h := range holdings {
		if h.quantity <= 0 {
			continue
		}
		quote, err := s.marketDataSvc.GetLatestQuote(ctx, h.code)
		if err != nil {
			log.Error().Err(err).Str("stock", h.code).Msg("[Trade] 获取行情失败")
			continue
		}
		positionValue += quote.Current * float64(h.quantity)
	}

	totalAsset := account.Cash + positionValue
	totalProfit := totalAsset - account.InitialBalance

	return &TradeAccountSummary{
		Account:       account,
		TotalAsset:    math.Round(totalAsset*100) / 100,
		PositionValue: math.Round(positionValue*100) / 100,
		TotalProfit:   math.Round(totalProfit*100) / 100,
		TradeCount:    tradeCount,
	}, nil
}

// GetAccountDetail 获取账户详情（含统计信息）
func (s *TradeTradingService) GetAccountDetail(ctx context.Context, accountID uint) (*TradeAccountDetail, error) {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("账户不存在: %w", err)
	}

	trades, err := s.tradeRepo.GetByAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}

	type holding struct {
		quantity int
		amount   float64
		code     string
		name     string
	}
	holdings := make(map[string]*holding)

	var totalBuyAmount float64
	var totalSellAmount float64
	var winCount int
	var sellCount int
	var totalReturn float64

	for _, t := range trades {
		h, ok := holdings[t.StockCode]
		if !ok {
			h = &holding{code: t.StockCode, name: t.StockName}
			holdings[t.StockCode] = h
		}
		if t.Direction == "buy" {
			h.quantity += t.Quantity
			h.amount += t.Amount
			totalBuyAmount += t.Amount
		} else {
			h.quantity -= t.Quantity
			h.amount -= t.Amount
			totalSellAmount += t.Amount

			sellCount++
			avgCost := 0.0
			prevQty := h.quantity + t.Quantity
			if prevQty > 0 {
				avgCost = h.amount / float64(prevQty)
			}
			if avgCost > 0 && t.Price > avgCost {
				winCount++
			}
			totalReturn += (t.Price - avgCost) * float64(t.Quantity)
		}
	}

	var positionValue float64
	holdingItems := make([]TradeHoldingItem, 0)
	for _, h := range holdings {
		if h.quantity <= 0 {
			continue
		}
		quote, err := s.marketDataSvc.GetLatestQuote(ctx, h.code)
		if err != nil {
			log.Error().Err(err).Str("stock", h.code).Msg("[Trade] 获取行情失败")
			continue
		}
		mv := quote.Current * float64(h.quantity)
		positionValue += mv
		costPrice := 0.0
		if h.quantity > 0 {
			costPrice = math.Round(h.amount/float64(h.quantity)*100) / 100
		}
		profitPct := 0.0
		if costPrice > 0 {
			profitPct = math.Round((quote.Current-costPrice)/costPrice*10000) / 100
		}
		holdingItems = append(holdingItems, TradeHoldingItem{
			StockCode:    h.code,
			StockName:    h.name,
			Shares:       h.quantity,
			CostPrice:    costPrice,
			CurrentPrice: quote.Current,
			MarketValue:  math.Round(mv*100) / 100,
			ProfitPct:    profitPct,
		})
	}

	totalAsset := account.Cash + positionValue
	totalProfit := totalAsset - account.InitialBalance

	var winRate float64
	if sellCount > 0 {
		winRate = math.Round(float64(winCount)/float64(sellCount)*10000) / 100
	}

	var avgReturn float64
	if sellCount > 0 {
		avgReturn = math.Round(totalReturn/float64(sellCount)*100) / 100
	}

	recentTrades := trades
	if len(recentTrades) > 10 {
		recentTrades = recentTrades[len(recentTrades)-10:]
	}

	var boundTask *entity.Task
	tasks, err := s.taskRepo.GetAll(ctx)
	if err == nil {
		for _, t := range tasks {
			if t.SimAccountID != nil && *t.SimAccountID == accountID {
				boundTask = t
				break
			}
		}
	}

	return &TradeAccountDetail{
		Account:      account,
		TotalAsset:   math.Round(totalAsset*100) / 100,
		PositionVal:  math.Round(positionValue*100) / 100,
		TotalProfit:  math.Round(totalProfit*100) / 100,
		WinRate:      winRate,
		TotalTrades:  sellCount,
		AvgReturn:    avgReturn,
		Holdings:     holdingItems,
		RecentTrades: recentTrades,
		Task:         boundTask,
	}, nil
}

// PlaceOrder 下单
func (s *TradeTradingService) PlaceOrder(ctx context.Context, req *TradePlaceOrderRequest) (*entity.TradeOrder, error) {
	account, err := s.accountRepo.GetByID(ctx, req.AccountID)
	if err != nil {
		return nil, fmt.Errorf("账户不存在: %w", err)
	}

	if req.StockCode == "" {
		return nil, errors.New("股票代码不能为空")
	}
	if req.Direction != "buy" && req.Direction != "sell" {
		return nil, errors.New("方向必须是 buy 或 sell")
	}
	if req.OrderType != "market" && req.OrderType != "limit" && req.OrderType != "stop" {
		return nil, errors.New("订单类型必须是 market / limit / stop")
	}

	order := &entity.TradeOrder{
		AccountID:    req.AccountID,
		StockCode:    req.StockCode,
		StockName:    req.StockName,
		Direction:    req.Direction,
		OrderType:    req.OrderType,
		Price:        req.Price,
		Quantity:     req.Quantity,
		Status:       "pending",
		StrategyName: req.StrategyName,
		Memo:         req.Memo,
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}

	// 调用执行器
	if err := s.execution.PlaceOrder(ctx, account, order); err != nil {
		log.Error().Err(err).Uint("order_id", order.ID).Msg("[Trade] 执行器下单失败")
	}

	// 市价单智能定价
	if req.OrderType == "market" && account.SmartPricing {
		quote, err := s.marketDataSvc.GetLatestQuote(ctx, req.StockCode)
		if err != nil {
			log.Error().Err(err).Str("stock", req.StockCode).Msg("[Trade] 智能定价获取行情失败，使用原逻辑")
			if err := s.immediateMatch(ctx, order, account); err != nil {
				log.Error().Err(err).Uint("order_id", order.ID).Msg("[Trade] 市价单成交失败")
			}
			return order, nil
		}
		limitPrice := trading.CalcSmartPrice(quote.Current, req.Direction, account.SlippagePct)
		order.OrderType = "limit"
		order.Price = math.Round(limitPrice*100) / 100
		if err := s.orderRepo.Update(ctx, order); err != nil {
			log.Error().Err(err).Uint("order_id", order.ID).Msg("[Trade] 更新订单为限价失败")
		}
		log.Info().
			Uint("order_id", order.ID).
			Str("stock", req.StockCode).
			Str("direction", req.Direction).
			Float64("original_price", quote.Current).
			Float64("limit_price", order.Price).
			Msg("[Trade] 智能定价：市价单转为限价单")
	} else if req.OrderType == "market" {
		if err := s.immediateMatch(ctx, order, account); err != nil {
			log.Error().Err(err).Uint("order_id", order.ID).Msg("[Trade] 市价单成交失败")
		}
	}

	return order, nil
}

// immediateMatch 市价单立即成交
func (s *TradeTradingService) immediateMatch(ctx context.Context, order *entity.TradeOrder, account *entity.TradeAccount) error {
	quote, err := s.marketDataSvc.GetLatestQuote(ctx, order.StockCode)
	if err != nil {
		return fmt.Errorf("获取行情失败: %w", err)
	}
	return s.fillOrder(ctx, order, account, quote.Current)
}

// fillOrder 执行成交
func (s *TradeTradingService) fillOrder(ctx context.Context, order *entity.TradeOrder, account *entity.TradeAccount, price float64) error {
	amount := math.Round(price*float64(order.Quantity)*100) / 100

	if order.Direction == "buy" && account.Cash < amount {
		return fmt.Errorf("可用现金不足: 需要 %.2f, 可用 %.2f", amount, account.Cash)
	}

	if order.Direction == "buy" {
		account.Cash = math.Round((account.Cash-amount)*100) / 100
	} else {
		account.Cash = math.Round((account.Cash+amount)*100) / 100
	}
	if err := s.accountRepo.Update(ctx, account); err != nil {
		return fmt.Errorf("更新账户现金失败: %w", err)
	}

	now := time.Now()
	order.Status = "filled"
	order.FilledQty = order.Quantity
	order.AvgPrice = price
	order.UpdatedAt = now
	if err := s.orderRepo.Update(ctx, order); err != nil {
		return fmt.Errorf("更新订单失败: %w", err)
	}

	trade := &entity.TradeTrade{
		AccountID: order.AccountID,
		OrderID:   order.ID,
		StockCode: order.StockCode,
		StockName: order.StockName,
		Direction: order.Direction,
		Price:     price,
		Quantity:  order.Quantity,
		Amount:    amount,
		TradeTime: now,
	}
	if err := s.tradeRepo.Create(ctx, trade); err != nil {
		return fmt.Errorf("创建成交记录失败: %w", err)
	}

	return nil
}

// CancelOrder 撤单
func (s *TradeTradingService) CancelOrder(ctx context.Context, orderID uint) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("订单不存在: %w", err)
	}
	if order.Status != "pending" && order.Status != "partial" {
		return errors.New("只能撤销待成交或部分成交的订单")
	}

	if err := s.execution.CancelOrder(ctx, order); err != nil {
		return fmt.Errorf("执行器撤单失败: %w", err)
	}

	order.Status = "cancelled"
	order.UpdatedAt = time.Now()
	return s.orderRepo.Update(ctx, order)
}

// GetOrder 获取订单详情
func (s *TradeTradingService) GetOrder(ctx context.Context, orderID uint) (*entity.TradeOrder, error) {
	return s.orderRepo.GetByID(ctx, orderID)
}

// ListOrders 获取订单列表
func (s *TradeTradingService) ListOrders(ctx context.Context, status string, accountID uint) ([]*entity.TradeOrder, error) {
	if accountID > 0 {
		return s.orderRepo.GetByAccount(ctx, accountID)
	}
	return s.orderRepo.GetAll(ctx, status)
}

// ListTrades 获取成交记录
func (s *TradeTradingService) ListTrades(ctx context.Context, accountID uint) ([]*entity.TradeTrade, error) {
	if accountID > 0 {
		return s.tradeRepo.GetByAccount(ctx, accountID)
	}
	return s.tradeRepo.GetAll(ctx)
}

// GetPerformance 获取账户绩效报告
func (s *TradeTradingService) GetPerformance(ctx context.Context, accountID uint) (*trading.PerformanceReport, error) {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("账户不存在: %w", err)
	}

	trades, err := s.tradeRepo.GetByAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}

	// 转换为 TradeWithTime（带时间字段）
	tradeData := make([]trading.TradeWithTime, len(trades))
	for i, t := range trades {
		tradeData[i] = trading.TradeWithTime{
			StockCode: t.StockCode,
			Direction: t.Direction,
			Price:     t.Price,
			Quantity:  t.Quantity,
			Amount:    t.Amount,
			TradeTime: t.TradeTime,
		}
	}

	return trading.CalcPerformanceFromTrades(tradeData, account.InitialBalance), nil
}

// AutoTradeFromResults 将任务结果自动转为买入订单（使用核心库进行信号排序筛选）
func (s *TradeTradingService) AutoTradeFromResults(ctx context.Context, accountID uint, taskID uint) {
	log.Info().Uint("account_id", accountID).Uint("task_id", taskID).Msg("[Trade] 开始自动交易")

	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		log.Error().Err(err).Uint("account_id", accountID).Msg("[Trade] 获取账户失败")
		return
	}

	results, _, err := s.resultRepo.GetByTaskID(ctx, taskID, 1, 99999)
	if err != nil {
		log.Error().Err(err).Uint("task_id", taskID).Msg("[Trade] 获取任务结果失败")
		return
	}
	if len(results) == 0 {
		log.Info().Uint("task_id", taskID).Msg("[Trade] 无信号结果，跳过")
		return
	}

	// 获取已有订单（去重用）
	existingOrders, err := s.orderRepo.GetByAccount(ctx, accountID)
	if err != nil {
		log.Error().Err(err).Uint("account_id", accountID).Msg("[Trade] 获取已有订单失败")
		return
	}
	alreadyBought := make(map[string]bool)
	for _, o := range existingOrders {
		if o.Direction == "buy" && (o.Status == "pending" || o.Status == "partial" || o.Status == "filled") {
			alreadyBought[o.StockCode] = true
		}
	}

	// 获取当前持仓数
	trades, err := s.tradeRepo.GetByAccount(ctx, accountID)
	if err != nil {
		log.Error().Err(err).Uint("account_id", accountID).Msg("[Trade] 获取成交记录失败")
		return
	}

	// ⭐ 使用核心库计算持仓
	tradeData := make([]trading.TradeData, len(trades))
	for i, t := range trades {
		tradeData[i] = trading.TradeData{
			StockCode: t.StockCode,
			Direction: t.Direction,
			Price:     t.Price,
			Quantity:  t.Quantity,
			Amount:    t.Amount,
		}
	}
	holdings := trading.CalculateHoldings(tradeData)
	currentPositionCount := len(holdings)
	log.Info().Int("current_positions", currentPositionCount).Msg("[Trade] 当前持仓数")

	// ⭐ 使用核心库进行信号排序筛选
	signalResults := make([]trading.SignalResult, len(results))
	for i, r := range results {
		signalResults[i] = trading.SignalResult{
			StockCode: r.StockCode,
			Score:     r.Score,
		}
	}
	filterCfg := trading.FilterConfig{
		TopN:         account.TopN,
		MinScore:     account.MinScore,
		MaxPositions: account.MaxPositions,
	}
	filtered := trading.FilterSignals(signalResults, filterCfg)

	log.Info().Int("total_results", len(results)).Int("filtered", len(filtered)).Msg("[Trade] 信号筛选完成")

	for _, sr := range filtered {
		if account.MaxPositions > 0 && currentPositionCount >= account.MaxPositions {
			log.Info().Int("max_positions", account.MaxPositions).Msg("[Trade] 已达最大持仓数，停止买入")
			break
		}
		if alreadyBought[sr.StockCode] {
			log.Debug().Str("stock", sr.StockCode).Msg("[Trade] 已存在买入订单，跳过")
			continue
		}
		if account.DiversifySectors {
			// 未来：检查板块分散
		}

		quote, err := s.marketDataSvc.GetLatestQuote(ctx, sr.StockCode)
		if err != nil {
			log.Error().Err(err).Str("stock", sr.StockCode).Msg("[Trade] 获取行情失败，跳过")
			continue
		}
		price := quote.Current
		if price <= 0 {
			log.Error().Str("stock", sr.StockCode).Float64("price", price).Msg("[Trade] 行情价格无效，跳过")
			continue
		}

		// ⭐ 使用核心库计算买入数量
		quantity := trading.CalcBuyAmount(account.Cash, price, account.MaxPerPositionPct, account.TradeAmount)

		// 查找对应结果获取名称
		stockName := ""
		for _, r := range results {
			if r.StockCode == sr.StockCode {
				stockName = r.StockName
				break
			}
		}

		order := &TradePlaceOrderRequest{
			AccountID:    accountID,
			StockCode:    sr.StockCode,
			StockName:    stockName,
			Direction:    "buy",
			OrderType:    "market",
			Quantity:     quantity,
			StrategyName: "auto_trade",
			Memo:         fmt.Sprintf("交易中心策略任务#%d自动交易", taskID),
		}

		if _, err := s.PlaceOrder(ctx, order); err != nil {
			log.Error().Err(err).Str("stock", sr.StockCode).Msg("[Trade] 下单失败")
			continue
		}

		log.Info().Str("stock", sr.StockCode).Str("name", stockName).Int("qty", quantity).Float64("price", price).Msg("[Trade] 自动买入成功")
		currentPositionCount++
	}

	log.Info().Uint("account_id", accountID).Uint("task_id", taskID).Msg("[Trade] 自动交易完成")
}

// CheckPositions 扫描所有活跃账户的持仓，自动触发止损止盈
func (s *TradeTradingService) CheckPositions(ctx context.Context) {
	accounts, err := s.accountRepo.GetAll(ctx)
	if err != nil {
		log.Error().Err(err).Msg("[Trade] 获取账户列表失败")
		return
	}

	for _, account := range accounts {
		if account.Status != "running" {
			continue
		}

		trades, err := s.tradeRepo.GetByAccount(ctx, account.ID)
		if err != nil || len(trades) == 0 {
			continue
		}

		// 使用核心库计算持仓
		tradeData := make([]trading.TradeData, len(trades))
		for i, t := range trades {
			tradeData[i] = trading.TradeData{
				StockCode: t.StockCode,
				Direction: t.Direction,
				Price:     t.Price,
				Quantity:  t.Quantity,
				Amount:    t.Amount,
			}
		}
		holdings := trading.CalculateHoldings(tradeData)

		// 批量获取行情（改用 BatchQuotes 一次获取所有持仓股票的行情）
		codes := make([]string, 0, len(holdings))
		for code := range holdings {
			codes = append(codes, code)
		}
		batchQuotes, _ := s.marketDataSvc.GetBatchQuotes(ctx, codes)
		currentPrices := make(map[string]float64)
		for _, bq := range batchQuotes {
			if bq.Success {
				currentPrices[bq.ThsCode] = bq.Current
			}
		}

		// 使用核心库检查止盈止损
		holdingList := make([]trading.Holding, 0, len(holdings))
		for _, h := range holdings {
			holdingList = append(holdingList, h)
		}
		sellSignals := trading.CheckStopTakeProfit(holdingList, currentPrices, account.StopPercent, account.TakeProfitPercent)

		for _, ss := range sellSignals {
			log.Warn().
				Str("stock", ss.StockCode).
				Str("reason", ss.Reason).
				Msg("[Trade] 触发自动卖出")

			order := &TradePlaceOrderRequest{
				AccountID: account.ID,
				StockCode: ss.StockCode,
				Direction: "sell",
				OrderType: "market",
				Quantity:  ss.Quantity,
				Memo:      fmt.Sprintf("自动%s", ss.Reason),
			}
			if _, err := s.PlaceOrder(ctx, order); err != nil {
				log.Error().Err(err).Str("stock", ss.StockCode).Msg("[Trade] 自动卖出失败")
			}
		}
	}
}

// MatchPending 撮合引擎 - 处理所有待成交订单
func (s *TradeTradingService) MatchPending(ctx context.Context) {
	log.Info().Msg("[Trade] 开始检查待成交订单...")

	orders, err := s.orderRepo.GetPending(ctx)
	if err != nil {
		log.Error().Err(err).Msg("[Trade] 获取待成交订单失败")
		return
	}

	for _, order := range orders {
		account, err := s.accountRepo.GetByID(ctx, order.AccountID)
		if err != nil {
			log.Error().Err(err).Uint("account_id", order.AccountID).Msg("[Trade] 获取账户失败")
			continue
		}

		quote, err := s.marketDataSvc.GetLatestQuote(ctx, order.StockCode)
		if err != nil {
			log.Error().Err(err).Str("stock", order.StockCode).Msg("[Trade] 获取行情失败")
			continue
		}

		matched := false
		switch order.OrderType {
		case "limit":
			if (order.Direction == "buy" && quote.Current <= order.Price) ||
				(order.Direction == "sell" && quote.Current >= order.Price) {
				matched = true
			}
		case "stop":
			if order.Direction == "sell" && quote.Current <= order.Price {
				matched = true
			}
		}

		if matched {
			if err := s.fillOrder(ctx, order, account, quote.Current); err != nil {
				log.Error().Err(err).Uint("order_id", order.ID).Msg("[Trade] 成交失败")
				continue
			}
			log.Info().
				Str("stock", order.StockCode).
				Str("type", order.OrderType).
				Str("direction", order.Direction).
				Float64("price", quote.Current).
				Msg("[Trade] 订单成交")
		}
	}

	// 超时检查
	for _, order := range orders {
		if order.OrderType != "limit" || order.Status != "pending" {
			continue
		}

		account, err := s.accountRepo.GetByID(ctx, order.AccountID)
		if err != nil {
			log.Error().Err(err).Uint("account_id", order.AccountID).Msg("[Trade] 超时转市价获取账户失败")
			continue
		}

		elapsed := time.Since(order.CreatedAt)
		if elapsed < time.Duration(account.OrderTimeoutMin)*time.Minute {
			continue
		}

		log.Info().
			Uint("order_id", order.ID).
			Str("stock", order.StockCode).
			Str("direction", order.Direction).
			Float64("limit_price", order.Price).
			Dur("elapsed", elapsed).
			Msg("[Trade] 限价单超时，转市价成交")

		remaining := order.Quantity - order.FilledQty
		if remaining <= 0 {
			continue
		}

		order.Status = "cancelled"
		order.UpdatedAt = time.Now()
		if err := s.orderRepo.Update(ctx, order); err != nil {
			log.Error().Err(err).Uint("order_id", order.ID).Msg("[Trade] 超时撤单失败")
			continue
		}

		marketOrder := &entity.TradeOrder{
			AccountID:    order.AccountID,
			StockCode:    order.StockCode,
			StockName:    order.StockName,
			Direction:    order.Direction,
			OrderType:    "market",
			Price:        0,
			Quantity:     remaining,
			StrategyName: order.StrategyName,
			Memo:         "超时转市价",
			Status:       "pending",
		}
		if err := s.orderRepo.Create(ctx, marketOrder); err != nil {
			log.Error().Err(err).Msg("[Trade] 创建超时市价单失败")
			continue
		}

		if err := s.immediateMatch(ctx, marketOrder, account); err != nil {
			log.Error().Err(err).Uint("order_id", marketOrder.ID).Msg("[Trade] 超时市价单成交失败")
		}
	}
}

// StartCheckLoop 启动定时检查循环，每1分钟执行一次
func (s *TradeTradingService) StartCheckLoop(ctx context.Context) {
	s.MatchPending(ctx)
	s.CheckPositions(ctx)

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("[Trade] 检查循环退出")
			return
		case <-ticker.C:
			s.MatchPending(ctx)
			s.CheckPositions(ctx)
		}
	}
}
