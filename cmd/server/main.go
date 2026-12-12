package main

import (
	"context"
	"fmt"
	stdlog "log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/shangnings/lake/internal/config"
	"github.com/shangnings/lake/internal/domain/service"
	"github.com/shangnings/lake/internal/infrastructure/execution"
	"github.com/shangnings/lake/internal/infrastructure/executor"
	market_data "github.com/shangnings/lake/internal/infrastructure/market_data"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"github.com/shangnings/lake/internal/infrastructure/persistence/mysql"
	"github.com/shangnings/lake/internal/infrastructure/scheduler"
	"github.com/shangnings/lake/internal/infrastructure/seed"
	"github.com/shangnings/lake/internal/infrastructure/strategy"
	"github.com/shangnings/lake/internal/presentation/controller"
	"github.com/shangnings/lake/internal/presentation/middleware"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
	gormMysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		stdlog.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	initLogger()
	log.Info().Msg("Starting Stock Screening System")

	// 初始化数据库
	db, err := initDB(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize database")
	}
	log.Info().Msg("Database initialized successfully")

	// 初始化仓储层
	sectorRepo := mysql.NewSectorRepository(db)
	stockRepo := mysql.NewStockRepository(db)
	taskRepo := mysql.NewTaskRepository(db)
	resultRepo := mysql.NewTaskResultRepository(db)

	// 初始化自选股仓储
	watchlistRepo := mysql.NewWatchlistRepository(db)
	strategyRepo := mysql.NewStrategyRepository(db)
	providerRepo := mysql.NewProviderRepository(db)

	// 初始化市场数据服务（支持运行时热切换）
	var switchingProvider *market_data.SwitchingProvider
	rawProvider, err := market_data.NewSwitchingProvider(context.Background(), providerRepo)
	var marketDataSvc market_data.MarketDataService
	if err != nil {
		log.Warn().Err(err).Msg("从DB读取数据源失败，使用默认新浪数据源")
		marketDataSvc = market_data.NewSinaProvider()
	} else {
		switchingProvider = rawProvider
		marketDataSvc = switchingProvider
	}

	// 初始化策略服务
	strategyService := service.NewStrategyService(strategyRepo)

	// 首次启动时 seed 策略默认配置
	seedDefaultStrategies(db)

	// 启动时初始化板块、股票、数据源
	if err := seed.SeedInitialData(db, providerRepo, cfg.Fuyao.APIKey); err != nil {
		log.Warn().Err(err).Msg("板块/股票/数据源初始化失败（可后续手动更新）")
	}

	strategyRegistry, err := strategyService.LoadFromDB(context.Background(), marketDataSvc)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load strategies from DB")
	}

	// 初始化持仓管理仓储
	positionRepo := mysql.NewPositionRepository(db)

	// 初始化模拟交易仓储
	simAccountRepo := mysql.NewSimAccountRepository(db)
	simOrderRepo := mysql.NewSimOrderRepository(db)
	simTradeRepo := mysql.NewSimTradeRepository(db)

	// 初始化交易中心仓储
	tradeAccountRepo := mysql.NewTradeAccountRepository(db)
	tradeOrderRepo := mysql.NewTradeOrderRepository(db)
	tradeTradeRepo := mysql.NewTradeTradeRepository(db)
	calendarEventRepo := mysql.NewCalendarEventRepository(db)

	// 初始化策略执行服务
	executionService := service.NewStrategyExecutionService(strategyRegistry, stockRepo, watchlistRepo)

	// 初始化执行器
	goExecutor := executor.NewGoStrategyExecutor(strategyRegistry, stockRepo, resultRepo, executionService)
	pythonExecutor := executor.NewPythonScriptExecutor(taskRepo)

	// 初始化模拟交易执行器
	simExec := execution.NewSimExecution(marketDataSvc)

	// 初始化交易中心执行器
	tradeSimExec := execution.NewTradeSimExecution(marketDataSvc)

	// 初始化告警系统
	alertRepo := mysql.NewAlertRepository(db)
	alertSvc := service.NewAlertService(alertRepo)

	// 初始化模拟交易服务
	tradingSvc := service.NewSimTradingService(simAccountRepo, simOrderRepo, simTradeRepo, resultRepo, taskRepo, stockRepo, simExec, marketDataSvc, executionService, alertSvc)

	// 初始化交易中心服务
	tradeTradingSvc := service.NewTradeTradingService(tradeAccountRepo, tradeOrderRepo, tradeTradeRepo, resultRepo, taskRepo, tradeSimExec, marketDataSvc, executionService)

	// 初始化服务层
	taskService := service.NewTaskService(taskRepo, resultRepo, strategyRegistry, goExecutor, pythonExecutor, tradingSvc)
	sectorService := service.NewSectorService(sectorRepo, stockRepo)
	engineService := service.NewEngineService(taskRepo, stockRepo, resultRepo, strategyRegistry)
	detailService := service.NewDetailService()
	watchlistService := service.NewWatchlistService(watchlistRepo)
	providerService := service.NewProviderService(providerRepo)
	positionSvc := service.NewPositionService(positionRepo, marketDataSvc)

	// 初始化财经日历服务
	calendarSvc := service.NewCalendarServiceWithStore(calendarEventRepo)

	// 初始化默认数据源提供者
	seedProviders(db, cfg.Fuyao.APIKey)

	// 初始化调度器
	schedManager := scheduler.NewGocronManager(taskService)

	if cfg.Scheduler.Enabled {
		// 注册每日09:00财经日历推送任务
		schedManager.RegisterCalendarPushJob(calendarSvc, alertSvc)
		// 每6小时同步财经日历到数据库
		schedManager.RegisterCalendarSyncJob(calendarSvc)
	}

	// 初始化 HTTP 服务
	gin.SetMode(cfg.Server.Mode)
	// 初始化回测仓储 & 服务
	backtestTaskRepo := mysql.NewBacktestTaskRepository(db)
	backtestSignalRepo := mysql.NewBacktestSignalRepository(db)
	backtestSvc := service.NewBacktestService(backtestTaskRepo, backtestSignalRepo, stockRepo, strategyRegistry, marketDataSvc)

	r := initRouter(taskService, sectorService, db, providerRepo, engineService, detailService, watchlistService, strategyService, providerService, positionSvc, tradingSvc, tradeTradingSvc, backtestSvc, alertSvc, switchingProvider, calendarSvc, cfg.Fuyao.APIKey, cfg.ChanService.URL)
	r.GET("/ready", readinessHandler(db, cfg.ChanService))

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 启动持仓检查循环
	go positionSvc.StartCheckLoop(context.Background())

	// 启动交易撮合循环（模拟交易）
	go tradingSvc.StartCheckLoop(context.Background())

	// 启动交易中心撮合循环
	go tradeTradingSvc.StartCheckLoop(context.Background())

	if cfg.Scheduler.Enabled {
		// 启动调度器
		go func() {
			if err := schedManager.Start(context.Background()); err != nil {
				log.Fatal().Err(err).Msg("Failed to start scheduler")
			}
		}()
	}

	// 启动 HTTP 服务器
	go func() {
		log.Info().Str("addr", server.Addr).Msg("Starting HTTP server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start HTTP server")
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("Shutting down server...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := schedManager.Stop(ctx); err != nil {
		log.Error().Err(err).Msg("Failed to stop scheduler")
	}

	if err := server.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Failed to shutdown HTTP server")
	}

	log.Info().Msg("Server stopped")
}

func readinessHandler(db *gorm.DB, chanConfig config.ChanServiceConfig) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		databaseStatus := "ok"
		chanStatus := "disabled"
		ready := true

		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(ctx.Request.Context()) != nil {
			databaseStatus = "unavailable"
			ready = false
		}

		if strings.EqualFold(chanConfig.Mode, "http") && chanConfig.URL != "" {
			client := &http.Client{Timeout: 3 * time.Second}
			resp, err := client.Get(strings.TrimRight(chanConfig.URL, "/") + "/health")
			if err != nil || resp.StatusCode != http.StatusOK {
				chanStatus = "unavailable"
				ready = false
			} else {
				chanStatus = "ok"
			}
			if resp != nil {
				resp.Body.Close()
			}
		}

		status := http.StatusOK
		if !ready {
			status = http.StatusServiceUnavailable
		}
		ctx.JSON(status, gin.H{
			"status":   map[bool]string{true: "ready", false: "not_ready"}[ready],
			"database": databaseStatus,
			"chan":     chanStatus,
		})
	}
}

func initLogger() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	zerolog.LevelFieldName = "level"

	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})
}

func initDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
	)

	db, err := gorm.Open(gormMysql.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	// 自动迁移 schema
	if err := db.AutoMigrate(
		&entity.Sector{},
		&entity.Stock{},
		&entity.Task{},
		&entity.TaskResult{},
		&entity.Strategy{},
		&entity.Watchlist{},
		&entity.Provider{},
		&entity.Position{},
		&entity.SimAccount{},
		&entity.SimOrder{},
		&entity.SimTrade{},
		&entity.TradeAccount{},
		&entity.TradeOrder{},
		&entity.TradeTrade{},
		&entity.StockKLine{},
		&entity.BacktestTask{},
		&entity.BacktestSignal{},
		&entity.Alert{},
		&entity.CalendarEvent{},
	); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return db, nil
}

func seedProviders(db *gorm.DB, apiKey string) {
	// 确保基础数据源存在（不覆盖已存在的）
	defaults := []entity.Provider{
		{Name: "sina", Label: "新浪财经", Config: "{}", IsActive: true},
		{Name: "tickflow", Label: "TickFlow", Config: `{"api_key": ""}`, IsActive: false},
		{Name: "snowball", Label: "雪球", Config: `{"token": ""}`, IsActive: false},
		{Name: "eastmoney", Label: "东方财富", Config: "{}", IsActive: false},
		{Name: "akshare", Label: "AKShare", Config: "{}", IsActive: false},
	}
	for _, p := range defaults {
		var existing entity.Provider
		if err := db.Where("name = ?", p.Name).First(&existing).Error; err != nil {
			db.Create(&p)
		}
	}

	// 确保同花顺数据源存在，写入 API Key
	var ths entity.Provider
	if err := db.Where("name = ?", "tonghuashun").First(&ths).Error; err != nil {
		// 不存在则创建
		ths = entity.Provider{
			Name:     "tonghuashun",
			Label:    "同花顺",
			Config:   `{"api_key": "` + apiKey + `"}`,
			IsActive: false,
		}
		db.Create(&ths)
	} else {
		// 存在则更新 API Key
		ths.Config = `{"api_key": "` + apiKey + `"}`
		db.Save(&ths)
	}
}

func seedDefaultStrategies(db *gorm.DB) {
	var count int64
	db.Model(&entity.Strategy{}).Count(&count)
	if count > 0 {
		backfillDefaultStrategyFormulas(db)
		return
	}
	defaults := []entity.Strategy{
		{Code: "momentum", Name: "趋势策略", Version: "1.0", Description: "连续上涨趋势选股", ConfigJSON: "{}", Formula: strategy.DefaultFormula("momentum"), IsActive: true},
		{Code: "breakout", Name: "突破策略", Version: "1.0", Description: "均线突破选股", ConfigJSON: "{}", Formula: strategy.DefaultFormula("breakout"), IsActive: true},
		{Code: "reversal", Name: "反转策略", Version: "1.0", Description: "RSI超卖反转选股", ConfigJSON: "{}", Formula: strategy.DefaultFormula("reversal"), IsActive: true},
		{Code: "shadow_line", Name: "长下影线", Version: "1.0", Description: "长下影线形态选股", ConfigJSON: `{"min_shadow_ratio":0.5,"max_upper_shadow_ratio":0.3,"max_body_ratio":0.5}`, Formula: strategy.DefaultFormula("shadow_line"), IsActive: true},
		{Code: "golden_needle", Name: "金针探底", Version: "1.0", Description: "金针探底形态选股", ConfigJSON: `{"min_shadow_to_body_ratio":0.8,"max_body_ratio":0.2,"volume_ratio":1.5,"lookback_days":9}`, Formula: strategy.DefaultFormula("golden_needle"), IsActive: true},
		{Code: "macd_divergence", Name: "MACD底背离", Version: "1.0", Description: "MACD底背离选股", ConfigJSON: `{"fast_period":12,"slow_period":26,"signal_period":9,"lookback_days":10,"min_divergence_strength":0.01}`, Formula: strategy.DefaultFormula("macd_divergence"), IsActive: true},
		{Code: "simple_volume_spike", Name: "放量检测", Version: "1.0", Description: "成交量放大选股", ConfigJSON: `{"volume_ratio":1.2}`, Formula: strategy.DefaultFormula("simple_volume_spike"), IsActive: true},
	}
	for _, s := range defaults {
		db.Create(&s)
	}
}

func backfillDefaultStrategyFormulas(db *gorm.DB) {
	var strategies []entity.Strategy
	if err := db.Where("formula IS NULL OR TRIM(formula) = ''").Find(&strategies).Error; err != nil {
		log.Warn().Err(err).Msg("Failed to query strategies for formula backfill")
		return
	}
	for _, item := range strategies {
		formula := strategy.DefaultFormula(item.Code)
		if formula == "" {
			continue
		}
		if err := db.Model(&entity.Strategy{}).Where("id = ?", item.ID).Update("formula", formula).Error; err != nil {
			log.Warn().Err(err).Str("strategy", item.Code).Msg("Failed to backfill strategy formula")
		}
	}
}

func initRouter(
	taskService *service.TaskService,
	sectorService *service.SectorService,
	db *gorm.DB,
	providerRepo persistence.ProviderRepository,
	engineService *service.EngineService,
	detailService *service.DetailService,
	watchlistService *service.WatchlistService,
	strategyService *service.StrategyService,
	providerService *service.ProviderService,
	positionSvc *service.PositionService,
	tradingSvc *service.SimTradingService,
	tradeTradingSvc *service.TradeTradingService,
	backtestSvc *service.BacktestService,
	alertSvc *service.AlertService,
	switchingProvider *market_data.SwitchingProvider,
	calendarSvc *service.CalendarService,
	fuyaoAPIKey string,
	chanServiceURL string,
) *gin.Engine {
	r := gin.Default()

	// 中间件
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now()})
	})

	// API 路由
	api := r.Group("/api")
	{
		// 板块相关
		sectorCtrl := controller.NewSectorController(sectorService, db, fuyaoAPIKey)
		sectorAPI := api.Group("/sectors")
		{
			sectorAPI.GET("", sectorCtrl.ListSectors)
			sectorAPI.POST("", sectorCtrl.CreateSector)
			sectorAPI.GET("/:id", sectorCtrl.GetSector)
			sectorAPI.PUT("/:id", sectorCtrl.UpdateSector)
			sectorAPI.DELETE("/:id", sectorCtrl.DeleteSector)
			sectorAPI.PUT("/update", sectorCtrl.UpdateSectors)
		}

		// 股票相关
		stockCtrl := controller.NewStockController(sectorService, db, providerRepo, fuyaoAPIKey)
		stockAPI := api.Group("/stocks")
		{
			stockAPI.GET("", stockCtrl.ListStocks)
			stockAPI.POST("", stockCtrl.CreateStock)
			stockAPI.PUT("/update", stockCtrl.UpdateStocks)
			stockAPI.GET("/search", stockCtrl.SearchStocks)
			stockAPI.GET("/:id/name", stockCtrl.GetStockName)
			stockAPI.GET("/:id", stockCtrl.GetStock)
			stockAPI.PUT("/:id", stockCtrl.UpdateStock)
			stockAPI.POST("/:id/update", stockCtrl.ManualUpdate)
		}

		// 任务相关
		taskCtrl := controller.NewTaskController(taskService)
		taskAPI := api.Group("/tasks")
		{
			taskAPI.GET("", taskCtrl.ListTasks)
			taskAPI.POST("", taskCtrl.CreateTask)
			taskAPI.GET("/:id", taskCtrl.GetTask)
			taskAPI.PUT("/:id", taskCtrl.UpdateTask)
			taskAPI.DELETE("/:id", taskCtrl.DeleteTask)
			taskAPI.POST("/:id/retry", taskCtrl.RetryTask)
			taskAPI.POST("/:id/toggle", taskCtrl.ToggleTask)
			taskAPI.POST("/:id/execute", taskCtrl.ExecuteTask)
			taskAPI.GET("/:id/results", taskCtrl.GetTaskResults)
		}

		// 结果相关
		resultCtrl := controller.NewResultController(engineService)
		resultAPI := api.Group("/results")
		{
			resultAPI.GET("", resultCtrl.ListResults)
			resultAPI.GET("/:id", resultCtrl.GetResult)
		}

		// 策略相关
		strategyCtrl := controller.NewStrategyController(strategyService)
		strategyAPI := api.Group("/strategies")
		{
			strategyAPI.GET("", strategyCtrl.ListStrategies)
			strategyAPI.POST("", strategyCtrl.RegisterStrategy)
			strategyAPI.PUT("/:id", strategyCtrl.UpdateStrategy)
		}

		// 详情相关
		detailCtrl := controller.NewDetailController(detailService)
		detailAPI := api.Group("/detail")
		{
			detailAPI.GET("/url", detailCtrl.GetIframeURL)
		}

		// 自选股相关
		watchlistCtrl := controller.NewWatchlistController(watchlistService)
		watchlistAPI := api.Group("/watchlist")
		{
			watchlistAPI.GET("", watchlistCtrl.List)
			watchlistAPI.POST("", watchlistCtrl.Add)
			watchlistAPI.DELETE("/:id", watchlistCtrl.Remove)
			watchlistAPI.DELETE("", watchlistCtrl.Clear)
		}

		// 数据源提供者相关
		providerCtrl := controller.NewProviderController(providerService, switchingProvider)
		providerAPI := api.Group("/providers")
		{
			providerAPI.GET("", providerCtrl.List)
			providerAPI.GET("/active", providerCtrl.GetActive)
			providerAPI.GET("/:id", providerCtrl.GetByID)
			providerAPI.PUT("/:id", providerCtrl.Update)
			providerAPI.POST("/:id/activate", providerCtrl.SetActive)
			providerAPI.POST("/:id/test", providerCtrl.Test)
		}

		// 持仓管理相关
		positionCtrl := controller.NewPositionController(positionSvc)
		positionAPI := api.Group("/positions")
		{
			positionAPI.GET("/stats", positionCtrl.Stats)
			positionAPI.GET("/profit-trend", positionCtrl.ProfitTrend)
			positionAPI.POST("", positionCtrl.Create)
			positionAPI.GET("", positionCtrl.List)
			positionAPI.GET("/:id", positionCtrl.Get)
			positionAPI.PUT("/:id", positionCtrl.Update)
			positionAPI.POST("/:id/close", positionCtrl.Close)
			positionAPI.DELETE("/:id", positionCtrl.Delete)
		}

		// 交易相关
		tradeCtrl := controller.NewSimTradingController(tradingSvc)
		tradeAPI := api.Group("/sim")
		{
			tradeAPI.POST("/accounts", tradeCtrl.CreateAccount)
			tradeAPI.GET("/accounts", tradeCtrl.ListAccounts)
			tradeAPI.GET("/accounts/:id/summary", tradeCtrl.AccountSummary)
			tradeAPI.GET("/accounts/:id/detail", tradeCtrl.AccountDetail)
			tradeAPI.GET("/accounts/:id/performance", tradeCtrl.Performance)
			tradeAPI.POST("/accounts/:id/toggle", tradeCtrl.ToggleAccount)
			tradeAPI.PUT("/accounts/:id", tradeCtrl.UpdateAccount)
			tradeAPI.DELETE("/accounts/:id", tradeCtrl.DeleteAccount)

			tradeAPI.POST("/orders", tradeCtrl.PlaceOrder)
			tradeAPI.GET("/orders", tradeCtrl.ListOrders)
			tradeAPI.GET("/orders/:id", tradeCtrl.GetOrder)
			tradeAPI.POST("/orders/:id/cancel", tradeCtrl.CancelOrder)

			tradeAPI.GET("/trades", tradeCtrl.ListTrades)
		}

		// 回测相关
		backtestCtrl := controller.NewBacktestController(backtestSvc)
		backtestAPI := api.Group("/backtest")
		{
			backtestAPI.POST("/tasks", backtestCtrl.CreateTask)
			backtestAPI.GET("/tasks", backtestCtrl.ListTasks)
			backtestAPI.GET("/tasks/:id", backtestCtrl.GetTask)
			backtestAPI.DELETE("/tasks/:id", backtestCtrl.DeleteTask)
		}

		// 交易中心相关
		tradeTradeCtrl := controller.NewTradeTradingController(tradeTradingSvc)
		tradeTradeAPI := api.Group("/trade")
		{
			tradeTradeAPI.POST("/accounts", tradeTradeCtrl.CreateAccount)
			tradeTradeAPI.GET("/accounts", tradeTradeCtrl.ListAccounts)
			tradeTradeAPI.GET("/accounts/:id/detail", tradeTradeCtrl.AccountDetail)
			tradeTradeAPI.GET("/accounts/:id/performance", tradeTradeCtrl.Performance)
			tradeTradeAPI.POST("/accounts/:id/toggle", tradeTradeCtrl.ToggleAccount)
			tradeTradeAPI.PUT("/accounts/:id", tradeTradeCtrl.UpdateAccount)
			tradeTradeAPI.DELETE("/accounts/:id", tradeTradeCtrl.DeleteAccount)

			tradeTradeAPI.POST("/orders", tradeTradeCtrl.PlaceOrder)
			tradeTradeAPI.GET("/orders", tradeTradeCtrl.ListOrders)
			tradeTradeAPI.GET("/orders/:id", tradeTradeCtrl.GetOrder)
			tradeTradeAPI.POST("/orders/:id/cancel", tradeTradeCtrl.CancelOrder)

			tradeTradeAPI.GET("/trades", tradeTradeCtrl.ListTrades)
		}

		// 告警相关
		alertCtrl := controller.NewAlertController(alertSvc)
		alertAPI := api.Group("/alerts")
		{
			alertAPI.GET("", alertCtrl.List)
			alertAPI.GET("/unread-count", alertCtrl.UnreadCount)
			alertAPI.POST("/:id/read", alertCtrl.MarkRead)
			alertAPI.POST("/read-all", alertCtrl.MarkAllRead)
			alertAPI.DELETE("/:id", alertCtrl.Delete)
		}

		// 财经日历相关
		calendarCtrl := controller.NewCalendarController(calendarSvc)
		calendarAPI := api.Group("/calendar")
		{
			calendarAPI.GET("/events", calendarCtrl.HandleEvent)
		}

		// K 线相关
		klineCtrl := controller.NewKLineController(fuyaoAPIKey)
		klineAPI := api.Group("/kline")
		{
			klineAPI.GET("/:code", klineCtrl.GetKLine)
		}

		// 缠论分析相关
		chanCtrl := controller.NewChanController(fuyaoAPIKey, chanServiceURL)
		chanAPI := api.Group("/chan")
		{
			chanAPI.GET("/:code", chanCtrl.GetAnalysis)
		}
	}

	return r
}
