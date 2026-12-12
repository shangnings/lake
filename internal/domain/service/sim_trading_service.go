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

	market_data "github.com/shangnings/lake/internal/infrastructure/market_data"
	"github.com/shangnings/lake/internal/trading"
)

// PlaceOrderRequest 下单请求
type PlaceOrderRequest struct {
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

// AccountSummary 账户概览
type AccountSummary struct {
	Account       *entity.SimAccount `json:"account"`
	TotalAsset    float64            `json:"total_asset"`     // 总资产 = cash + 持仓市值
	PositionValue float64            `json:"position_value"`  // 持仓市值
	TotalProfit   float64            `json:"total_profit"`    // 累计盈亏
	TradeCount    int                `json:"trade_count"`     // 成交笔数
}

// SimAccountDetail 账户详情
type SimAccountDetail struct {
	Account      *entity.SimAccount `json:"account"`
	TotalAsset   float64            `json:"total_asset"`
	PositionVal  float64            `json:"position_value"`
	TotalProfit  float64            `json:"total_profit"`
	WinRate      float64            `json:"win_rate"`
	TotalTrades  int                `json:"total_trades"`
	AvgReturn    float64            `json:"avg_return"`
	Holdings     []SimHoldingItem   `json:"holdings"`       // 当前持仓
	RecentTrades []*entity.SimTrade `json:"recent_trades"`
	Task         *entity.Task       `json:"task"`
}

// SimHoldingItem 持仓项
type SimHoldingItem struct {
	StockCode    string  `json:"stock_code"`
	StockName    string  `json:"stock_name"`
	Shares       int     `json:"shares"`
	CostPrice    float64 `json:"cost_price"`
	CurrentPrice float64 `json:"current_price"`
	MarketValue  float64 `json:"market_value"`
	ProfitPct    float64 `json:"profit_pct"`
}

// CreateAccountRequest 创建/更新账户请求
type CreateAccountRequest struct {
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

// DefaultTradeAmount 每信号固定投资额
const DefaultTradeAmount = 10000.0

// SimTradingService 交易服务
type SimTradingService struct {
	accountRepo      persistence.SimAccountRepository
	orderRepo        persistence.SimOrderRepository
	tradeRepo        persistence.SimTradeRepository
	resultRepo       persistence.TaskResultRepository
	taskRepo         persistence.TaskRepository
		stockRepo        persistence.StockRepository
	execution        ExecutionProvider
	marketDataSvc    market_data.MarketDataService
	executionService *StrategyExecutionService
	alertSvc         *AlertService
}

func NewSimTradingService(
	accountRepo persistence.SimAccountRepository,
	orderRepo persistence.SimOrderRepository,
	tradeRepo persistence.SimTradeRepository,
	resultRepo persistence.TaskResultRepository,
	taskRepo persistence.TaskRepository,
	stockRepo persistence.StockRepository,
	execution ExecutionProvider,
	marketDataSvc market_data.MarketDataService,
	executionService *StrategyExecutionService,
	alertSvc *AlertService,
) *SimTradingService {
	return &SimTradingService{
		accountRepo:      accountRepo,
		orderRepo:        orderRepo,
		tradeRepo:        tradeRepo,
		resultRepo:       resultRepo,
		taskRepo:         taskRepo,
		stockRepo:        stockRepo,
		execution:        execution,
		marketDataSvc:    marketDataSvc,
		executionService: executionService,
		alertSvc:         alertSvc,
	}
}

// ExecuteStrategy 执行策略并自动交易
func (s *SimTradingService) ExecuteStrategy(ctx context.Context, accountID uint) error {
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
		log.Info().Uint("account_id", accountID).Msg("[Sim] 无信号结果，跳过交易")
		return nil
	}

	for _, r := range result.Results {
		s.placeBuyOrder(ctx, account, r.StockCode, r.StockName)
	}
	return nil
}

// placeBuyOrder 根据策略结果下单买入
func (s *SimTradingService) placeBuyOrder(ctx context.Context, account *entity.SimAccount, stockCode, stockName string) {
	quote, err := s.marketDataSvc.GetLatestQuote(ctx, stockCode)
	if err != nil {
		log.Error().Err(err).Str("stock", stockCode).Msg("[Sim] 获取行情失败")
		return
	}
	price := quote.Current
	if price <= 0 {
		log.Error().Str("stock", stockCode).Float64("price", price).Msg("[Sim] 行情价格无效")
		return
	}

	// 计算买入金额（受单笔最大资金占比限制）
	quantity := trading.CalcBuyAmount(account.Cash, price, account.MaxPerPositionPct, DefaultTradeAmount)
	if quantity < 100 {
		quantity = 100 // A股最小100股
	}
	if float64(quantity)*price > account.Cash {
		log.Warn().Str("stock", stockCode).Msg("[Sim] 现金不足，跳过")
		return
	}

	order := &PlaceOrderRequest{
		AccountID:    account.ID,
		StockCode:    stockCode,
		StockName:    stockName,
		Direction:    "buy",
		OrderType:    "market",
		Quantity:     quantity,
		StrategyName: "auto_trade",
		Memo:         fmt.Sprintf("策略执行自动交易"),
	}

	if _, err := s.PlaceOrder(ctx, order); err != nil {
		log.Error().Err(err).Str("stock", stockCode).Msg("[Sim] 下单失败")
		return
	}

	log.Info().Str("stock", stockCode).Str("name", stockName).Int("qty", quantity).Float64("price", price).Msg("[Sim] 自动买入成功")
}

// CreateAccount 创建账户（同时创建绑定的自动交易任务）
func (s *SimTradingService) CreateAccount(ctx context.Context, req *CreateAccountRequest) (*entity.SimAccount, error) {
	account := &entity.SimAccount{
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
		account.TradeAmount = DefaultTradeAmount
	}
	if err := s.accountRepo.Create(ctx, account); err != nil {
		return nil, err
	}

	// 创建自动交易任务
	if req.StrategyID != "" {
		task := &entity.Task{
			Name:           fmt.Sprintf("%s-自动交易", req.Name),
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
			log.Error().Err(err).Msg("[Sim] 创建自动交易任务失败")
			// 不阻断，账户已创建成功
		}
	}

	return account, nil
}

// ListAccounts 获取账户列表
func (s *SimTradingService) ListAccounts(ctx context.Context) ([]*entity.SimAccount, error) {
	return s.accountRepo.GetAll(ctx)
}

// DeleteAccount 删除账户
func (s *SimTradingService) DeleteAccount(ctx context.Context, id uint) error {
	return s.accountRepo.Delete(ctx, id)
}

// UpdateAccount 更新账户配置
func (s *SimTradingService) UpdateAccount(ctx context.Context, req *CreateAccountRequest) (*entity.SimAccount, error) {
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
func (s *SimTradingService) ToggleAccount(ctx context.Context, id uint, enabled bool) error {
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
func (s *SimTradingService) GetAccountSummary(ctx context.Context, accountID uint) (*AccountSummary, error) {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("账户不存在: %w", err)
	}

	trades, err := s.tradeRepo.GetByAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}

	// 计算持仓市值
	tradeData := make([]trading.TradeData, len(trades))
	for i, t := range trades {
		tradeData[i] = trading.TradeData{StockCode: t.StockCode, Direction: t.Direction, Price: t.Price, Quantity: t.Quantity, Amount: t.Amount}
	}
	holdings := trading.CalculateHoldings(tradeData)

	// 批量获取行情（改用 BatchQuotes 一次获取所有持仓股票的行情）
	codes := make([]string, 0, len(holdings))
	for code := range holdings {
		codes = append(codes, code)
	}
	batchQuotes, _ := s.marketDataSvc.GetBatchQuotes(ctx, codes)
	quoteMap := make(map[string]float64)
	for _, bq := range batchQuotes {
		if bq.Success {
			quoteMap[bq.Ticker] = bq.Current
		}
	}

	var positionValue float64
	for code, h := range holdings {
		current, ok := quoteMap[code]
		if !ok {
			log.Error().Err(fmt.Errorf("no quote for %s", code)).Str("stock", code).Msg("[Sim] 获取行情失败")
			continue
		}
		positionValue += current * float64(h.Shares)
	}

	// 累计盈亏 = (现金 + 持仓市值) - 初始资金
	totalAsset := account.Cash + positionValue
	totalProfit := totalAsset - account.InitialBalance

	return &AccountSummary{
		Account:       account,
		TotalAsset:    math.Round(totalAsset*100) / 100,
		PositionValue: math.Round(positionValue*100) / 100,
		TotalProfit:   math.Round(totalProfit*100) / 100,
		TradeCount:    len(trades),
	}, nil
}

// GetAccountDetail 获取账户详情（含统计信息）
func (s *SimTradingService) GetAccountDetail(ctx context.Context, accountID uint) (*SimAccountDetail, error) {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("账户不存在: %w", err)
	}

	trades, err := s.tradeRepo.GetByAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}

	// 计算胜率相关统计
	buyTotals := make(map[string]struct{ buyQty int; buyAmt float64 })
	var totalBuyAmount float64
	var totalSellAmount float64
	var winCount int
	var sellCount int
	var totalReturn float64

	for _, t := range trades {
		if t.Direction == "buy" {
			b := buyTotals[t.StockCode]
			b.buyQty += t.Quantity
			b.buyAmt += t.Amount
			buyTotals[t.StockCode] = b
			totalBuyAmount += t.Amount
		} else {
			totalSellAmount += t.Amount
			sellCount++
			b := buyTotals[t.StockCode]
			avgCost := 0.0
			if b.buyQty > 0 {
				avgCost = b.buyAmt / float64(b.buyQty)
			}
			if avgCost > 0 && t.Price > avgCost {
				winCount++
			}
			totalReturn += (t.Price - avgCost) * float64(t.Quantity)
		}
	}

	// 计算持仓市值
	tradeData := make([]trading.TradeData, len(trades))
	for i, t := range trades {
		tradeData[i] = trading.TradeData{StockCode: t.StockCode, Direction: t.Direction, Price: t.Price, Quantity: t.Quantity, Amount: t.Amount}
	}
	holdings := trading.CalculateHoldings(tradeData)

	stockNames := make(map[string]string)
	for _, t := range trades {
		stockNames[t.StockCode] = t.StockName
	}

	// 批量获取行情（改用 BatchQuotes 一次获取所有持仓股票的行情）
	codes := make([]string, 0, len(holdings))
	for code := range holdings {
		codes = append(codes, code)
	}
	batchQuotes, _ := s.marketDataSvc.GetBatchQuotes(ctx, codes)
	quoteMap := make(map[string]float64)
	for _, bq := range batchQuotes {
		if bq.Success {
			quoteMap[bq.Ticker] = bq.Current
		}
	}

	var positionValue float64
	holdingItems := make([]SimHoldingItem, 0)
	for code, h := range holdings {
		current, ok := quoteMap[code]
		if !ok {
			log.Error().Err(fmt.Errorf("no quote for %s", code)).Str("stock", code).Msg("[Sim] 获取行情失败")
			continue
		}
		mv := current * float64(h.Shares)
		positionValue += mv
		costPrice := math.Round(h.CostPrice*100) / 100
		profitPct := 0.0
		if costPrice > 0 {
			profitPct = math.Round((current-costPrice)/costPrice*10000) / 100
		}
		holdingItems = append(holdingItems, SimHoldingItem{
			StockCode:    code,
			StockName:    stockNames[code],
			Shares:       h.Shares,
			CostPrice:    costPrice,
			CurrentPrice: current,
			MarketValue:  math.Round(mv*100) / 100,
			ProfitPct:    profitPct,
		})
	}

	totalAsset := account.Cash + positionValue
	totalProfit := totalAsset - account.InitialBalance

	// 胜率
	var winRate float64
	if sellCount > 0 {
		winRate = math.Round(float64(winCount)/float64(sellCount)*10000) / 100
	}

	// 平均收益率
	var avgReturn float64
	if sellCount > 0 {
		avgReturn = math.Round(totalReturn/float64(sellCount)*100) / 100
	}

	// 最近10笔成交
	recentTrades := trades
	if len(recentTrades) > 10 {
		recentTrades = recentTrades[len(recentTrades)-10:]
	}

	// 查找关联任务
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

	return &SimAccountDetail{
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
func (s *SimTradingService) PlaceOrder(ctx context.Context, req *PlaceOrderRequest) (*entity.SimOrder, error) {
	// 校验账户存在
	account, err := s.accountRepo.GetByID(ctx, req.AccountID)
	if err != nil {
		return nil, fmt.Errorf("账户不存在: %w", err)
	}

	// 校验股票代码非空
	if req.StockCode == "" {
		return nil, errors.New("股票代码不能为空")
	}

	// 校验方向和类型
	if req.Direction != "buy" && req.Direction != "sell" {
		return nil, errors.New("方向必须是 buy 或 sell")
	}
	if req.OrderType != "market" && req.OrderType != "limit" && req.OrderType != "stop" {
		return nil, errors.New("订单类型必须是 market / limit / stop")
	}

	// 创建订单
	order := &entity.SimOrder{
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
		log.Error().Err(err).Uint("order_id", order.ID).Msg("[Sim] 执行器下单失败")
	}

	// 市价单智能定价：用限价单替代
	if req.OrderType == "market" && account.SmartPricing {
		// 获取行情
		quote, err := s.marketDataSvc.GetLatestQuote(ctx, req.StockCode)
		if err != nil {
			log.Error().Err(err).Str("stock", req.StockCode).Msg("[Sim] 智能定价获取行情失败，使用原逻辑")
			// 回退原逻辑：市价单立即成交
			if err := s.immediateMatch(ctx, order, account); err != nil {
				log.Error().Err(err).Uint("order_id", order.ID).Msg("[Sim] 市价单成交失败")
			}
			return order, nil
		}
		price := quote.Current
		limitPrice := trading.CalcSmartPrice(price, req.Direction, account.SlippagePct)
		order.OrderType = "limit"
		order.Price = math.Round(limitPrice*100) / 100
		// 更新订单类型和价格为限价形式
		if err := s.orderRepo.Update(ctx, order); err != nil {
			log.Error().Err(err).Uint("order_id", order.ID).Msg("[Sim] 更新订单为限价失败")
		}
		log.Info().
			Uint("order_id", order.ID).
			Str("stock", req.StockCode).
			Str("direction", req.Direction).
			Float64("original_price", price).
			Float64("limit_price", order.Price).
			Msg("[Sim] 智能定价：市价单转为限价单")
	} else if req.OrderType == "market" {
		// 原逻辑：市价单立即成交
		if err := s.immediateMatch(ctx, order, account); err != nil {
			log.Error().Err(err).Uint("order_id", order.ID).Msg("[Sim] 市价单成交失败")
		}
	}

	return order, nil
}

// immediateMatch 市价单立即成交
func (s *SimTradingService) immediateMatch(ctx context.Context, order *entity.SimOrder, account *entity.SimAccount) error {
	quote, err := s.marketDataSvc.GetLatestQuote(ctx, order.StockCode)
	if err != nil {
		return fmt.Errorf("获取行情失败: %w", err)
	}

	return s.fillOrder(ctx, order, account, quote.Current)
}

// MatchPending 撮合引擎 - 处理所有待成交的限价/止损单
func (s *SimTradingService) MatchPending(ctx context.Context) {
	log.Info().Msg("[Sim] 开始检查待成交订单...")

	orders, err := s.orderRepo.GetPending(ctx)
	if err != nil {
		log.Error().Err(err).Msg("[Sim] 获取待成交订单失败")
		return
	}

	for _, order := range orders {
		account, err := s.accountRepo.GetByID(ctx, order.AccountID)
		if err != nil {
			log.Error().Err(err).Uint("account_id", order.AccountID).Msg("[Sim] 获取账户失败")
			continue
		}

		quote, err := s.marketDataSvc.GetLatestQuote(ctx, order.StockCode)
		if err != nil {
			log.Error().Err(err).Str("stock", order.StockCode).Msg("[Sim] 获取行情失败")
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
				log.Error().Err(err).Uint("order_id", order.ID).Msg("[Sim] 成交失败")
				continue
			}
			log.Info().
				Str("stock", order.StockCode).
				Str("type", order.OrderType).
				Str("direction", order.Direction).
				Float64("price", quote.Current).
				Msg("[Sim] 订单成交")
		}
	}

	// 超时检查：超过 OrderTimeoutMin 未成交的限价单 → 转市价
	for _, order := range orders {
		if order.OrderType != "limit" || order.Status != "pending" {
			continue
		}

		account, err := s.accountRepo.GetByID(ctx, order.AccountID)
		if err != nil {
			log.Error().Err(err).Uint("account_id", order.AccountID).Msg("[Sim] 超时转市价获取账户失败")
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
			Msg("[Sim] 限价单超时，转市价成交")

		remaining := order.Quantity - order.FilledQty
		if remaining <= 0 {
			continue
		}

		order.Status = "cancelled"
		order.UpdatedAt = time.Now()
		if err := s.orderRepo.Update(ctx, order); err != nil {
			log.Error().Err(err).Uint("order_id", order.ID).Msg("[Sim] 超时撤单失败")
			continue
		}

		marketOrder := &entity.SimOrder{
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
			log.Error().Err(err).Msg("[Sim] 创建超时市价单失败")
			continue
		}

		if err := s.immediateMatch(ctx, marketOrder, account); err != nil {
			log.Error().Err(err).Uint("order_id", marketOrder.ID).Msg("[Sim] 超时市价单成交失败")
		}
	}
}

// fillOrder 执行成交
func (s *SimTradingService) fillOrder(ctx context.Context, order *entity.SimOrder, account *entity.SimAccount, price float64) error {
	// 计算成交金额
	amount := math.Round(price*float64(order.Quantity)*100) / 100

	// 买入时校验现金是否充足
	if order.Direction == "buy" && account.Cash < amount {
		return fmt.Errorf("可用现金不足: 需要 %.2f, 可用 %.2f", amount, account.Cash)
	}

	// 更新账户现金
	if order.Direction == "buy" {
		account.Cash = math.Round((account.Cash-amount)*100) / 100
	} else {
		account.Cash = math.Round((account.Cash+amount)*100) / 100
	}
	if err := s.accountRepo.Update(ctx, account); err != nil {
		return fmt.Errorf("更新账户现金失败: %w", err)
	}

	// 更新订单
	now := time.Now()
	order.Status = "filled"
	order.FilledQty = order.Quantity
	order.AvgPrice = price
	order.UpdatedAt = now
	if err := s.orderRepo.Update(ctx, order); err != nil {
		return fmt.Errorf("更新订单失败: %w", err)
	}

	// 写入成交记录
	trade := &entity.SimTrade{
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
func (s *SimTradingService) CancelOrder(ctx context.Context, orderID uint) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("订单不存在: %w", err)
	}
	if order.Status != "pending" && order.Status != "partial" {
		return errors.New("只能撤销待成交或部分成交的订单")
	}

	// 调用执行器撤单
	if err := s.execution.CancelOrder(ctx, order); err != nil {
		return fmt.Errorf("执行器撤单失败: %w", err)
	}

	order.Status = "cancelled"
	order.UpdatedAt = time.Now()
	return s.orderRepo.Update(ctx, order)
}

// GetOrder 获取订单详情
func (s *SimTradingService) GetOrder(ctx context.Context, orderID uint) (*entity.SimOrder, error) {
	return s.orderRepo.GetByID(ctx, orderID)
}

// ListOrders 获取订单列表
func (s *SimTradingService) ListOrders(ctx context.Context, status string, accountID uint) ([]*entity.SimOrder, error) {
	if accountID > 0 {
		return s.orderRepo.GetByAccount(ctx, accountID)
	}
	return s.orderRepo.GetAll(ctx, status)
}

// ListTrades 获取成交记录
func (s *SimTradingService) ListTrades(ctx context.Context, accountID uint) ([]*entity.SimTrade, error) {
	if accountID > 0 {
		return s.tradeRepo.GetByAccount(ctx, accountID)
	}
	return s.tradeRepo.GetAll(ctx)
}

// GetPerformance 获取账户绩效报告
func (s *SimTradingService) GetPerformance(ctx context.Context, accountID uint) (*trading.PerformanceReport, error) {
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

// AutoTradeFromResults 将任务结果自动转为买入订单（带信号择优：排序筛选、仓位限制、板块分散）
func (s *SimTradingService) AutoTradeFromResults(ctx context.Context, accountID uint, taskID uint) {
	log.Info().Uint("account_id", accountID).Uint("task_id", taskID).Msg("[AutoTrade] 开始自动交易")

	// 1. 获取账户信息
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		log.Error().Err(err).Uint("account_id", accountID).Msg("[AutoTrade] 获取账户失败")
		return
	}

	// 2. 查 task_result 表获取本次结果
	results, _, err := s.resultRepo.GetByTaskID(ctx, taskID, 1, 99999)
	if err != nil {
		log.Error().Err(err).Uint("task_id", taskID).Msg("[AutoTrade] 获取任务结果失败")
		return
	}
	if len(results) == 0 {
		log.Info().Uint("task_id", taskID).Msg("[AutoTrade] 无信号结果，跳过")
		return
	}

	// 3. 获取已有订单（去重用）
	existingOrders, err := s.orderRepo.GetByAccount(ctx, accountID)
	if err != nil {
		log.Error().Err(err).Uint("account_id", accountID).Msg("[AutoTrade] 获取已有订单失败")
		return
	}
	alreadyBought := make(map[string]bool)
	for _, o := range existingOrders {
		if o.Direction == "buy" && (o.Status == "pending" || o.Status == "partial" || o.Status == "filled") {
			alreadyBought[o.StockCode] = true
		}
	}

	// 4. 获取当前持仓数（从 trades 计算）
	trades, err := s.tradeRepo.GetByAccount(ctx, accountID)
	if err != nil {
		log.Error().Err(err).Uint("account_id", accountID).Msg("[AutoTrade] 获取成交记录失败")
		return
	}
	holdings := make(map[string]int) // stockCode → net shares
	for _, t := range trades {
		if t.Direction == "buy" {
			holdings[t.StockCode] += t.Quantity
		} else {
			holdings[t.StockCode] -= t.Quantity
		}
	}
	currentPositionCount := 0
	for _, qty := range holdings {
		if qty > 0 {
			currentPositionCount++
		}
	}
	log.Info().Int("current_positions", currentPositionCount).Msg("[AutoTrade] 当前持仓数")

	// 5. ⭐ 排序筛选（核心逻辑）
	resultsForFilter := make([]trading.SignalResult, len(results))
	for i, r := range results {
		resultsForFilter[i] = trading.SignalResult{StockCode: r.StockCode, Score: r.Score}
	}
	filteredSignals := trading.FilterSignals(resultsForFilter, trading.FilterConfig{
		TopN:     account.TopN,
		MinScore: account.MinScore,
	})

	log.Info().Int("total_results", len(results)).Int("filtered", len(filteredSignals)).Msg("[AutoTrade] 信号筛选完成")

	// Build stock code to original result lookup
	resultByCode := make(map[string]*entity.TaskResult)
	for _, r := range results {
		resultByCode[r.StockCode] = r
	}

	// 6. 遍历下单
	for _, sig := range filteredSignals {
		result := resultByCode[sig.StockCode]
		if result == nil {
			continue
		}
		// 已达最大持仓 → 停止
		if account.MaxPositions > 0 && currentPositionCount >= account.MaxPositions {
			log.Info().Int("max_positions", account.MaxPositions).Msg("[AutoTrade] 已达最大持仓数，停止买入")
			break
		}
		// 已持有 → 跳过
		if alreadyBought[result.StockCode] {
			log.Debug().Str("stock", result.StockCode).Msg("[AutoTrade] 已存在买入订单，跳过")
			continue
		}
		// 板块分散
		if account.DiversifySectors {
			// 构建当前持仓的板块ID集合
			heldSectorIDs := make(map[uint]bool)
			for code, qty := range holdings {
				if qty <= 0 {
					continue
				}
				stock, err := s.stockRepo.GetByCode(ctx, code)
				if err != nil || stock.SectorID == nil {
					continue
				}
				heldSectorIDs[*stock.SectorID] = true
			}
			// 检查信号所在的板块是否已被持有
			stock, err := s.stockRepo.GetByCode(ctx, result.StockCode)
			if err == nil && stock.SectorID != nil && heldSectorIDs[*stock.SectorID] {
				log.Info().Str("stock", result.StockCode).Uint("sector_id", *stock.SectorID).Msg("[AutoTrade] 板块分散策略跳过（已有同板块持仓）")
				continue
			}
		}

		// 获取行情计算买入数量
		batchCodes := make([]string, 0, len(results))
		for _, r := range results {
			batchCodes = append(batchCodes, r.StockCode)
		}
		batchQuotes, _ := s.marketDataSvc.GetBatchQuotes(ctx, batchCodes)
		quoteMap := make(map[string]float64)
		for _, bq := range batchQuotes {
			if bq.Success {
				quoteMap[bq.Ticker] = bq.Current
			}
		}

		for _, result := range results {
			price, ok := quoteMap[result.StockCode]
			if !ok {
				log.Error().Str("stock", result.StockCode).Msg("[AutoTrade] 获取行情失败，跳过")
				continue
			}
			if price <= 0 {
				log.Error().Str("stock", result.StockCode).Float64("price", price).Msg("[AutoTrade] 行情价格无效，跳过")
				continue
			}

			// 计算买入金额（受单笔最大资金占比限制）
			quantity := trading.CalcBuyAmount(account.Cash, price, account.MaxPerPositionPct, DefaultTradeAmount)
			// 检查现金是否充足
			if float64(quantity)*price > account.Cash {
				log.Warn().Str("stock", result.StockCode).Msg("[AutoTrade] 现金不足，跳过")
				continue
			}

			order := &PlaceOrderRequest{
				AccountID:    accountID,
				StockCode:    result.StockCode,
				StockName:    result.StockName,
				Direction:    "buy",
				OrderType:    "market",
				Quantity:     quantity,
				StrategyName: "auto_trade",
				Memo:         fmt.Sprintf("策略任务#%d自动交易", taskID),
			}

			if _, err := s.PlaceOrder(ctx, order); err != nil {
				log.Error().Err(err).Str("stock", result.StockCode).Msg("[AutoTrade] 下单失败")
				continue
			}

			log.Info().Str("stock", result.StockCode).Str("name", result.StockName).Int("qty", quantity).Float64("price", price).Msg("[AutoTrade] 自动买入成功")
			currentPositionCount++
		}
	}

	log.Info().Uint("account_id", accountID).Uint("task_id", taskID).Int("results", len(results)).Msg("[AutoTrade] 自动交易完成")
}

// CheckPositions 扫描所有活跃账户的持仓，自动触发止损止盈
func (s *SimTradingService) CheckPositions(ctx context.Context) {
	// 1. 获取所有 running 状态的账户
	accounts, err := s.accountRepo.GetAll(ctx)
	if err != nil {
		log.Error().Err(err).Msg("[Sim] 获取账户列表失败")
		return
	}

	for _, account := range accounts {
		if account.Status != "running" {
			continue
		}

		// 2. 获取所有成交记录
		trades, err := s.tradeRepo.GetByAccount(ctx, account.ID)
		if err != nil || len(trades) == 0 {
			continue
		}

		// 3. 计算持仓并使用止盈止损逻辑
		tradeData := make([]trading.TradeData, len(trades))
		for i, t := range trades {
			tradeData[i] = trading.TradeData{StockCode: t.StockCode, Direction: t.Direction, Price: t.Price, Quantity: t.Quantity, Amount: t.Amount}
		}
		holdings := trading.CalculateHoldings(tradeData)

		currentPrices := make(map[string]float64)
		for code := range holdings {
			quote, err := s.marketDataSvc.GetLatestQuote(ctx, code)
			if err != nil {
				continue
			}
			currentPrices[code] = quote.Current
		}

		holdingList := make([]trading.Holding, 0, len(holdings))
		for _, h := range holdings {
			holdingList = append(holdingList, h)
		}

		sellSignals := trading.CheckStopTakeProfit(holdingList, currentPrices, account.StopPercent, account.TakeProfitPercent)
		for _, ss := range sellSignals {
			log.Warn().Str("stock", ss.StockCode).Str("reason", ss.Reason).Msg("[Sim] 触发自动卖出")
			if ss.Reason == "stop_loss" {
				s.alertSvc.StopLoss(ctx, "sim", account.ID, ss.StockCode, currentPrices[ss.StockCode], ss.Reason)
			} else if ss.Reason == "take_profit" {
				s.alertSvc.TakeProfit(ctx, "sim", account.ID, ss.StockCode, currentPrices[ss.StockCode])
			}
			s.placeSellOrder(ctx, account.ID, ss.StockCode, ss.Quantity)
		}
	}
}

// placeSellOrder 辅助方法：自动触发卖出
func (s *SimTradingService) placeSellOrder(ctx context.Context, accountID uint, stockCode string, quantity int) {
	order := &PlaceOrderRequest{
		AccountID: accountID,
		StockCode: stockCode,
		Direction: "sell",
		OrderType: "market",
		Quantity:  quantity,
		Memo:      "自动止盈止损",
	}
	s.PlaceOrder(ctx, order)
}

// StartCheckLoop 启动定时检查循环，每1分钟执行一次
func (s *SimTradingService) StartCheckLoop(ctx context.Context) {
	// 启动时先检查一次
	s.MatchPending(ctx)
	s.CheckPositions(ctx)

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("[Sim] 检查循环退出")
			return
		case <-ticker.C:
			s.MatchPending(ctx)
			s.CheckPositions(ctx)
		}
	}
}
