package main

import (
	assetRepo "cex_backend/internal/biz/asset/repo"
	assetService "cex_backend/internal/biz/asset/service"
	authRepo "cex_backend/internal/biz/auth/repo"
	authService "cex_backend/internal/biz/auth/service"
	notificationRepo "cex_backend/internal/biz/notification/repo"
	notificationService "cex_backend/internal/biz/notification/service"
	perpetualRepo "cex_backend/internal/biz/perpetual/repo"
	perpetualService "cex_backend/internal/biz/perpetual/service"
	spotRepo "cex_backend/internal/biz/spot/repo"
	spotService "cex_backend/internal/biz/spot/service"
	"cex_backend/internal/biz/spot/service/market"
	wsCore "cex_backend/internal/support/websocket/core"

	"gorm.io/gorm"
)

// Services 集中保存启动阶段组装好的业务服务。
type Services struct {
	User                 *authService.UserService
	Coin                 *assetService.CoinService
	Pair                 *spotService.PairService
	Balance              *assetService.UserBalanceService
	Order                *spotService.OrderService
	Recharge             *assetService.RechargeService
	Notification         *notificationService.NotificationService
	Spot                 *spotService.SpotService
	Simulate             *spotService.SimulateService
	PerpetualContract    *perpetualService.PerpetualContractService
	PerpetualAccount     *perpetualService.PerpetualAccountService
	PerpetualOrder       *perpetualService.PerpetualOrderService
	PerpetualPosition    *perpetualService.PerpetualPositionService
	PerpetualTrade       *perpetualService.PerpetualTradeService
	PerpetualMarket      *perpetualService.PerpetualMarketService
	PerpetualBalanceFlow *perpetualService.PerpetualBalanceFlowService
	PerpetualFundingRate *perpetualService.PerpetualFundingRateService
	PerpetualTrigger     *perpetualService.PerpetualTriggerOrderService
	PerpetualInsurance   *perpetualService.PerpetualInsuranceFundService
	PerpetualLiquidation *perpetualService.PerpetualLiquidationEventService
	PerpetualRiskEvent   *perpetualService.PerpetualRiskEventService
	PerpetualSimulate    *perpetualService.PerpetualSimulateService
}

// initAllServices 按 repo -> service 的顺序组装全部业务服务。
func initAllServices(gormDB *gorm.DB, wsManager *wsCore.Manager) *Services {
	tradeRepo := spotRepo.NewTradeRepo(gormDB)
	userRepo := authRepo.NewUserRepo(gormDB)
	coinRepo := assetRepo.NewCoinRepo(gormDB)
	pairRepo := spotRepo.NewPairRepo(gormDB)
	balanceRepo := assetRepo.NewUserBalanceRepo(gormDB)
	orderRepo := spotRepo.NewOrderRepo(gormDB)
	notifRepo := notificationRepo.NewNotificationRepo(gormDB)
	perpetualContractRepo := perpetualRepo.NewPerpetualContractRepo(gormDB)
	perpetualAccountRepo := perpetualRepo.NewPerpetualAccountRepo(gormDB)
	perpetualOrderRepo := perpetualRepo.NewPerpetualOrderRepo(gormDB)
	perpetualPositionRepo := perpetualRepo.NewPerpetualPositionRepo(gormDB)
	perpetualTradeRepo := perpetualRepo.NewPerpetualTradeRepo(gormDB)
	perpetualBalanceFlowRepo := perpetualRepo.NewPerpetualBalanceFlowRepo(gormDB)
	perpetualFundingRateRepo := perpetualRepo.NewPerpetualFundingRateRepo(gormDB)
	perpetualTriggerRepo := perpetualRepo.NewPerpetualTriggerOrderRepo(gormDB)
	perpetualInsuranceRepo := perpetualRepo.NewPerpetualInsuranceFundRepo(gormDB)
	perpetualLiquidationRepo := perpetualRepo.NewPerpetualLiquidationEventRepo(gormDB)

	userSvc := authService.NewUserService(userRepo)
	coinSvc := assetService.NewCoinService(coinRepo)
	pairSvc := spotService.NewPairService(pairRepo)
	balanceSvc := assetService.NewUserBalanceService(balanceRepo)
	rechargeSvc := assetService.NewRechargeService(gormDB)
	notifSvc := notificationService.NewNotificationService(notifRepo, wsManager)

	tickerSvc := market.NewTickerService()
	spotSvc := spotService.NewSpotService(gormDB, tickerSvc)
	marketEventSvc := market.NewMarketEventService(wsManager, tickerSvc)

	orderSvc := spotService.NewOrderService(
		orderRepo,
		tradeRepo,
		balanceRepo,
		pairRepo,
		wsManager,
		marketEventSvc,
		notifSvc,
	)

	perpetualContractSvc := perpetualService.NewPerpetualContractService(perpetualContractRepo)
	perpetualAccountSvc := perpetualService.NewPerpetualAccountService(perpetualAccountRepo, balanceRepo, perpetualBalanceFlowRepo)
	perpetualOrderSvc := perpetualService.NewPerpetualOrderService(
		perpetualOrderRepo,
		perpetualContractRepo,
		perpetualAccountRepo,
		perpetualPositionRepo,
		perpetualTradeRepo,
		perpetualBalanceFlowRepo,
		perpetualTriggerRepo,
		perpetualInsuranceRepo,
		perpetualLiquidationRepo,
		wsManager,
		notifSvc,
	)
	perpetualPositionSvc := perpetualService.NewPerpetualPositionService(perpetualPositionRepo)
	perpetualTradeSvc := perpetualService.NewPerpetualTradeService(perpetualTradeRepo)
	perpetualMarketSvc := perpetualService.NewPerpetualMarketService(perpetualTradeRepo, spotSvc)
	perpetualOrderSvc.SetMarketService(perpetualMarketSvc)
	perpetualBalanceFlowSvc := perpetualService.NewPerpetualBalanceFlowService(perpetualBalanceFlowRepo)
	perpetualFundingRateSvc := perpetualService.NewPerpetualFundingRateService(
		perpetualFundingRateRepo,
		perpetualPositionRepo,
		perpetualAccountRepo,
		perpetualBalanceFlowRepo,
		notifSvc,
	)
	perpetualTriggerSvc := perpetualService.NewPerpetualTriggerOrderService(perpetualTriggerRepo)
	perpetualInsuranceSvc := perpetualService.NewPerpetualInsuranceFundService(perpetualInsuranceRepo)
	perpetualLiquidationSvc := perpetualService.NewPerpetualLiquidationEventService(perpetualLiquidationRepo)
	perpetualRiskEventSvc := perpetualService.NewPerpetualRiskEventService(
		perpetualPositionRepo,
		perpetualBalanceFlowRepo,
		perpetualInsuranceRepo,
		perpetualLiquidationRepo,
	)
	perpetualSimSvc := perpetualService.NewPerpetualSimulateService(
		userRepo,
		perpetualAccountRepo,
		perpetualContractRepo,
		perpetualPositionRepo,
		perpetualOrderSvc,
	)

	simSvc := spotService.NewSimulateService(
		userRepo,
		balanceSvc,
		rechargeSvc,
		orderSvc,
	)

	return &Services{
		User:                 userSvc,
		Coin:                 coinSvc,
		Pair:                 pairSvc,
		Balance:              balanceSvc,
		Order:                orderSvc,
		Recharge:             rechargeSvc,
		Notification:         notifSvc,
		Spot:                 spotSvc,
		Simulate:             simSvc,
		PerpetualContract:    perpetualContractSvc,
		PerpetualAccount:     perpetualAccountSvc,
		PerpetualOrder:       perpetualOrderSvc,
		PerpetualPosition:    perpetualPositionSvc,
		PerpetualTrade:       perpetualTradeSvc,
		PerpetualMarket:      perpetualMarketSvc,
		PerpetualBalanceFlow: perpetualBalanceFlowSvc,
		PerpetualFundingRate: perpetualFundingRateSvc,
		PerpetualTrigger:     perpetualTriggerSvc,
		PerpetualInsurance:   perpetualInsuranceSvc,
		PerpetualLiquidation: perpetualLiquidationSvc,
		PerpetualRiskEvent:   perpetualRiskEventSvc,
		PerpetualSimulate:    perpetualSimSvc,
	}
}
