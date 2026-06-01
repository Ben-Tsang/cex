package main

import (
	perpetualKline "cex_backend/internal/biz/perpetual/service/kline"
	"cex_backend/internal/biz/spot/service/kline"
	"cex_backend/internal/engine/core"
	perpetualEngine "cex_backend/internal/engine/core/perpetual"
	"cex_backend/internal/infra/config"
	"cex_backend/internal/infra/database"
	"cex_backend/internal/infra/logger"
	"cex_backend/internal/infra/redis"
	"cex_backend/internal/support/di"
	"cex_backend/internal/support/timer"
	wsCore "cex_backend/internal/support/websocket/core"
	"cex_backend/internal/support/websocket/push"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Application 保存一次服务启动所需的核心对象。
type Application struct {
	cfg       *config.AppConfig
	db        *gorm.DB
	wsManager *wsCore.Manager
	services  *Services
	router    *gin.Engine
	server    *http.Server
}

// NewApplication 按启动顺序初始化配置、基础设施、业务服务和路由。
func NewApplication() (*Application, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}

	initBase(cfg)

	gormDB, err := database.InitDB(cfg.DB.DSN())
	if err != nil {
		return nil, fmt.Errorf("初始化数据库连接失败: %w", err)
	}

	redis.InitRedis()
	di.Bootstrap(gormDB, nil)
	initMQ(cfg, gormDB)

	wsManager := wsCore.NewManager()
	push.Manager = wsManager

	services := initAllServices(gormDB, wsManager)
	initMarketRuntime(services, wsManager, gormDB)

	router := initGinRouter(services, wsManager)

	return &Application{
		cfg:       cfg,
		db:        gormDB,
		wsManager: wsManager,
		services:  services,
		router:    router,
	}, nil
}

// Start 启动 HTTP 服务和后台定时任务。
func (a *Application) Start() {
	timer.StartCron()
	a.registerRuntimeTasks()
	a.server = startHTTPServer(a.cfg, a.router)
}

// registerRuntimeTasks 注册依赖业务服务的后台任务。
func (a *Application) registerRuntimeTasks() {
	_ = timer.RegisterTask("perpetual_funding_settle", "0 * * * * *", func() {
		result, err := a.services.PerpetualFundingRate.SettlePending(time.Now())
		if err != nil {
			logger.L.Warn("永续合约资金费结算失败", zap.Error(err))
			return
		}
		logger.L.Info("永续合约资金费结算完成", zap.Any("result", result))
	})
}

// WaitShutdown 阻塞等待退出信号，并执行优雅关闭。
func (a *Application) WaitShutdown() {
	awaitShutdown(a.server)
}

// initMarketRuntime 初始化撮合、K线、模拟交易等行情运行时组件。
func initMarketRuntime(svc *Services, wsManager *wsCore.Manager, gormDB *gorm.DB) {
	symbols, err := svc.Pair.GetAllEnableSymbolList()
	if err != nil {
		logger.L.Warn("加载现货交易对失败，跳过订单簿预初始化", zap.Error(err))
	} else {
		core.InitOrderBooks(symbols)
	}

	perpetualSymbols := make([]string, 0)
	contracts, err := svc.PerpetualContract.ListEnabled()
	if err != nil {
		logger.L.Warn("加载永续合约交易对失败，跳过永续订单簿预初始化", zap.Error(err))
	} else {
		for _, contract := range contracts {
			if contract.Symbol != "" {
				perpetualSymbols = append(perpetualSymbols, contract.Symbol)
			}
		}
		perpetualEngine.InitOrderBooks(perpetualSymbols)
	}

	kline.InitKlineSystem(svc.Pair, wsManager)
	perpetualKline.InitKlineSystem(perpetualSymbols, wsManager)
	svc.Simulate.Start()
	svc.PerpetualSimulate.Start()
	core.LoadOpenOrdersToOrderBook(gormDB)
	if err := svc.PerpetualOrder.ReloadOpenLimitOrdersToEngine(); err != nil {
		logger.L.Warn("恢复永续合约订单簿失败", zap.Error(err))
	}
}
