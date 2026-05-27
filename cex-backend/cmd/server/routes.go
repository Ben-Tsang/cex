package main

import (
	assetHandler "cex_backend/internal/biz/asset/handler"
	assetRouter "cex_backend/internal/biz/asset/router"
	authHandler "cex_backend/internal/biz/auth/handler"
	authRouter "cex_backend/internal/biz/auth/router"
	notificationHandler "cex_backend/internal/biz/notification/handler"
	notificationRouter "cex_backend/internal/biz/notification/router"
	perpetualHandler "cex_backend/internal/biz/perpetual/handler"
	perpetualRouter "cex_backend/internal/biz/perpetual/router"
	spotHandler "cex_backend/internal/biz/spot/handler"
	spotRouter "cex_backend/internal/biz/spot/router"
	"cex_backend/internal/infra/redis"
	appRouter "cex_backend/internal/support/router"
	wsCore "cex_backend/internal/support/websocket/core"

	"github.com/gin-gonic/gin"
)

// initGinRouter 创建所有 handler，并把业务路由注册到 Gin。
func initGinRouter(svc *Services, wsManager *wsCore.Manager) *gin.Engine {
	loginHandler := authHandler.NewAuthHandler(svc.User, redis.Rdb)
	adminUserHandler := authHandler.NewAdminUserHandler(svc.User)
	coinHandler := assetHandler.NewCoinHandler(svc.Coin)
	pairHandler := spotHandler.NewPairHandler(svc.Pair)
	balanceHandler := assetHandler.NewUserBalanceHandler(svc.Balance)
	orderHandler := spotHandler.NewOrderHandler(svc.Order)
	orderBookHandler := spotHandler.NewMarketHandler()
	rechargeHandler := assetHandler.NewRechargeHandler(svc.Recharge)
	notifHandler := notificationHandler.NewNotificationHandler(svc.Notification)
	spotHandler := spotHandler.NewSpotHandler(svc.Pair, svc.Spot)
	perpetualContractHandler := perpetualHandler.NewPerpetualContractHandler(svc.PerpetualContract)
	perpetualAccountHandler := perpetualHandler.NewPerpetualAccountHandler(svc.PerpetualAccount)
	perpetualOrderHandler := perpetualHandler.NewPerpetualOrderHandler(svc.PerpetualOrder)
	perpetualPositionHandler := perpetualHandler.NewPerpetualPositionHandler(svc.PerpetualPosition, svc.PerpetualOrder)
	perpetualTradeHandler := perpetualHandler.NewPerpetualTradeHandler(svc.PerpetualTrade)
	perpetualMarketHandler := perpetualHandler.NewPerpetualMarketHandler(svc.PerpetualMarket, svc.PerpetualOrder)
	perpetualBalanceFlowHandler := perpetualHandler.NewPerpetualBalanceFlowHandler(svc.PerpetualBalanceFlow)
	perpetualFundingRateHandler := perpetualHandler.NewPerpetualFundingRateHandler(svc.PerpetualFundingRate)
	perpetualTriggerHandler := perpetualHandler.NewPerpetualTriggerOrderHandler(svc.PerpetualTrigger)
	perpetualInsuranceHandler := perpetualHandler.NewPerpetualInsuranceFundHandler(svc.PerpetualInsurance)
	perpetualLiquidationHandler := perpetualHandler.NewPerpetualLiquidationEventHandler(svc.PerpetualLiquidation)
	perpetualRiskEventHandler := perpetualHandler.NewPerpetualRiskEventHandler(svc.PerpetualRiskEvent)

	routeGroup := appRouter.NewRouteGroup(
		authRouter.NewAuthRoute(loginHandler),
		authRouter.NewAdminUserRoute(adminUserHandler),
		assetRouter.NewCoinRoute(coinHandler),
		spotRouter.NewPairRoute(pairHandler),
		assetRouter.NewUserBalanceRoute(balanceHandler),
		spotRouter.NewOrderRoute(orderHandler),
		assetRouter.NewRechargeRoute(rechargeHandler),
		notificationRouter.NewNotificationRoute(notifHandler),
		spotRouter.NewOrderBookRoute(orderBookHandler),
		spotRouter.NewSpotRoute(spotHandler),
		perpetualRouter.NewPerpetualContractRoute(perpetualContractHandler),
		perpetualRouter.NewPerpetualAccountRoute(perpetualAccountHandler),
		perpetualRouter.NewPerpetualOrderRoute(perpetualOrderHandler),
		perpetualRouter.NewPerpetualPositionRoute(perpetualPositionHandler),
		perpetualRouter.NewPerpetualTradeRoute(perpetualTradeHandler),
		perpetualRouter.NewPerpetualMarketRoute(perpetualMarketHandler),
		perpetualRouter.NewPerpetualBalanceFlowRoute(perpetualBalanceFlowHandler),
		perpetualRouter.NewPerpetualFundingRateRoute(perpetualFundingRateHandler),
		perpetualRouter.NewPerpetualTriggerOrderRoute(perpetualTriggerHandler),
		perpetualRouter.NewPerpetualInsuranceFundRoute(perpetualInsuranceHandler),
		perpetualRouter.NewPerpetualLiquidationEventRoute(perpetualLiquidationHandler),
		perpetualRouter.NewPerpetualRiskEventRoute(perpetualRiskEventHandler),
		appRouter.NewWsRoute(wsManager),
	)

	return appRouter.SetupRouter(routeGroup)
}
