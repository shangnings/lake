package router

import (
	"github.com/gin-gonic/gin"
	"github.com/shangnings/lake/internal/domain/service"
	"github.com/shangnings/lake/internal/presentation/controller"
	"github.com/shangnings/lake/internal/presentation/middleware"
)

// InitRouter 初始化路由
func InitRouter(
	taskService *service.TaskService,
	sectorService *service.SectorService,
	engineService *service.EngineService,
	detailService *service.DetailService,
	watchlistService *service.WatchlistService,
	strategyService *service.StrategyService,
	fuyaoAPIKey string,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// 中间件
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", controller.HealthCheck)

	// API 路由组
	api := r.Group("/api")
	{
		// 板块相关
		sectorCtrl := controller.NewSectorController(sectorService, nil, fuyaoAPIKey)
		sectorAPI := api.Group("/sectors")
		{
			sectorAPI.GET("", sectorCtrl.ListSectors)
			sectorAPI.GET("/:id", sectorCtrl.GetSector)
		}

		// 股票相关
		stockCtrl := controller.NewStockController(sectorService, nil, nil, fuyaoAPIKey)
		stockAPI := api.Group("/stocks")
		{
			stockAPI.GET("", stockCtrl.ListStocks)
			stockAPI.GET("/:id", stockCtrl.GetStock)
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
			taskAPI.GET("/:id/results", taskCtrl.GetTaskResults)
		}

		// 结果相关
		resultCtrl := controller.NewResultController(engineService)
		resultAPI := api.Group("/results")
		{
			resultAPI.GET("", resultCtrl.ListResults)
		}

		// 策略相关
		strategyCtrl := controller.NewStrategyController(strategyService)
		strategyAPI := api.Group("/strategies")
		{
			strategyAPI.GET("", strategyCtrl.ListStrategies)
		}

		// 详情相关
		detailCtrl := controller.NewDetailController(detailService)
		detailAPI := api.Group("/detail")
		{
			detailAPI.GET("/url", detailCtrl.GetIframeURL)

			// 自选股相关
			watchlistCtrl := controller.NewWatchlistController(watchlistService)
			watchlistAPI := api.Group("/watchlist")
			{
				watchlistAPI.GET("", watchlistCtrl.List)
				watchlistAPI.POST("", watchlistCtrl.Add)
				watchlistAPI.DELETE("/:id", watchlistCtrl.Remove)
				watchlistAPI.DELETE("", watchlistCtrl.Clear)
			}

			// K 线相关
			klineCtrl := controller.NewKLineController(fuyaoAPIKey)
			klineAPI := api.Group("/kline")
			{
				klineAPI.GET("/:code", klineCtrl.GetKLine)
			}

			// 缠论分析相关 — 从 config.yaml 读取 chan_service.url
			chanCtrl := controller.NewChanController(fuyaoAPIKey, "")
			chanAPI := api.Group("/chan")
			{
				chanAPI.GET("/:code", chanCtrl.GetAnalysis)
			}
		}
	}

	return r
}
