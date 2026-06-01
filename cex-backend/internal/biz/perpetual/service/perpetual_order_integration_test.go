package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// TestPerpetualMarketOpenAndCloseIntegration 验证永续合约市价开仓和平仓的真实落库链路。
// 该测试会连接真实测试数据库并写入数据，因此必须显式设置 CEX_TEST_DATABASE_DSN 才会运行。
func TestPerpetualMarketOpenAndCloseIntegration(t *testing.T) {
	db := openPerpetualIntegrationDB(t)
	userID := uint64(time.Now().UnixNano())
	makerShortUserID := userID + 1
	makerLongUserID := userID + 2
	symbol := fmt.Sprintf("IT%dUSDT", time.Now().UnixNano()%1_000_000_000)
	orderService := seedPerpetualIntegrationContext(t, db, userID, symbol, makerShortUserID, makerLongUserID)

	_, err := orderService.CreateOrder(makerShortUserID, PerpetualCreateOrderRequest{
		Symbol:       symbol,
		Side:         model.PerpetualOrderSideSell,
		Type:         model.PerpetualOrderTypeLimit,
		PositionSide: model.PerpetualPositionSideShort,
		MarginMode:   model.PerpetualMarginModeIsolated,
		Price:        50000,
		Amount:       1,
		Leverage:     10,
	}, 50000)
	if err != nil {
		t.Fatalf("seed short maker order failed: %v", err)
	}

	openOrder, err := orderService.CreateOrder(userID, PerpetualCreateOrderRequest{
		Symbol:       symbol,
		Side:         model.PerpetualOrderSideBuy,
		Type:         model.PerpetualOrderTypeMarket,
		PositionSide: model.PerpetualPositionSideLong,
		MarginMode:   model.PerpetualMarginModeIsolated,
		Price:        0,
		Amount:       1,
		Leverage:     10,
	}, 50000)
	if err != nil {
		t.Fatalf("market open order failed: %v", err)
	}
	if openOrder.Status != model.PerpetualOrderStatusCompleted {
		t.Fatalf("open order status = %d, want completed", openOrder.Status)
	}

	var position model.PerpetualPosition
	if err := db.Where("user_id = ? AND symbol = ? AND position_side = ?", userID, symbol, model.PerpetualPositionSideLong).First(&position).Error; err != nil {
		t.Fatalf("position not created: %v", err)
	}
	assertFloatNear(t, position.Amount, 1, 1e-9, "open position amount")
	assertFloatNear(t, position.EntryPrice, 50000, 1e-9, "open entry price")
	assertFloatNear(t, position.PositionMargin, 5000, 1e-9, "open position margin")

	var account model.PerpetualAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatalf("account not found after open: %v", err)
	}
	assertFloatNear(t, account.AvailableMargin, 94975, 1e-9, "available margin after open")
	assertFloatNear(t, account.PositionMargin, 5000, 1e-9, "position margin after open")
	assertFloatNear(t, account.FrozenMargin, 0, 1e-9, "frozen margin after open")

	_, err = orderService.CreateOrder(makerLongUserID, PerpetualCreateOrderRequest{
		Symbol:       symbol,
		Side:         model.PerpetualOrderSideBuy,
		Type:         model.PerpetualOrderTypeLimit,
		PositionSide: model.PerpetualPositionSideLong,
		MarginMode:   model.PerpetualMarginModeIsolated,
		Price:        51000,
		Amount:       0.4,
		Leverage:     10,
	}, 51000)
	if err != nil {
		t.Fatalf("seed long maker order failed: %v", err)
	}

	closeOrder, err := orderService.CreateOrder(userID, PerpetualCreateOrderRequest{
		Symbol:       symbol,
		Side:         model.PerpetualOrderSideSell,
		Type:         model.PerpetualOrderTypeMarket,
		PositionSide: model.PerpetualPositionSideLong,
		MarginMode:   model.PerpetualMarginModeIsolated,
		ReduceOnly:   true,
		Price:        0,
		Amount:       0.4,
		Leverage:     10,
	}, 51000)
	if err != nil {
		t.Fatalf("market close order failed: %v", err)
	}
	if closeOrder.Status != model.PerpetualOrderStatusCompleted {
		t.Fatalf("close order status = %d, want completed", closeOrder.Status)
	}

	if err := db.Where("user_id = ? AND symbol = ? AND position_side = ?", userID, symbol, model.PerpetualPositionSideLong).First(&position).Error; err != nil {
		t.Fatalf("position not found after close: %v", err)
	}
	assertFloatNear(t, position.Amount, 0.6, 1e-9, "remaining position amount")
	assertFloatNear(t, position.PositionMargin, 3000, 1e-9, "remaining position margin")
	assertFloatNear(t, position.RealizedPnl, 400, 1e-9, "position realized pnl")

	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatalf("account not found after close: %v", err)
	}
	assertFloatNear(t, account.AvailableMargin, 97364.8, 1e-9, "available margin after close")
	assertFloatNear(t, account.PositionMargin, 3000, 1e-9, "account position margin after close")
	assertFloatNear(t, account.RealizedPnl, 400, 1e-9, "account realized pnl")

	var tradeCount int64
	if err := db.Model(&model.PerpetualTrade{}).Where("buyer_id = ? OR seller_id = ?", userID, userID).Count(&tradeCount).Error; err != nil {
		t.Fatalf("count trades failed: %v", err)
	}
	if tradeCount != 2 {
		t.Fatalf("trade count = %d, want 2", tradeCount)
	}
}

// TestPerpetualLimitCancelLifecycleIntegration 验证限价委托从当前委托到撤单后进入历史委托，
// 并检查冻结保证金释放，覆盖用户最常见的挂单撤单闭环。
func TestPerpetualLimitCancelLifecycleIntegration(t *testing.T) {
	db := openPerpetualIntegrationDB(t)
	userID := uint64(time.Now().UnixNano())
	symbol := fmt.Sprintf("LC%dUSDT", time.Now().UnixNano()%1_000_000_000)
	orderService := seedPerpetualIntegrationContext(t, db, userID, symbol)

	order, err := orderService.CreateOrder(userID, PerpetualCreateOrderRequest{
		Symbol:       symbol,
		Side:         model.PerpetualOrderSideBuy,
		Type:         model.PerpetualOrderTypeLimit,
		PositionSide: model.PerpetualPositionSideLong,
		MarginMode:   model.PerpetualMarginModeIsolated,
		Price:        49000,
		Amount:       1,
		Leverage:     10,
	}, 50000)
	if err != nil {
		t.Fatalf("limit open order failed: %v", err)
	}
	if order.Status != model.PerpetualOrderStatusWaiting {
		t.Fatalf("limit order status = %d, want waiting", order.Status)
	}

	openOrders, err := orderService.OpenOrders(userID, symbol)
	if err != nil {
		t.Fatalf("query open orders failed: %v", err)
	}
	if len(openOrders) != 1 || openOrders[0].ID != order.ID {
		t.Fatalf("open orders = %+v, want only order %d", openOrders, order.ID)
	}

	var account model.PerpetualAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatalf("account not found after limit order: %v", err)
	}
	assertFloatNear(t, account.AvailableMargin, 95095.1, 1e-9, "available margin after limit order")
	assertFloatNear(t, account.FrozenMargin, 4900, 1e-9, "frozen margin after limit order")

	canceled, err := orderService.CancelOrder(userID, order.ID)
	if err != nil {
		t.Fatalf("cancel order failed: %v", err)
	}
	if canceled.Status != model.PerpetualOrderStatusCanceled {
		t.Fatalf("canceled order status = %d, want canceled", canceled.Status)
	}

	openOrders, err = orderService.OpenOrders(userID, symbol)
	if err != nil {
		t.Fatalf("query open orders after cancel failed: %v", err)
	}
	if len(openOrders) != 0 {
		t.Fatalf("open orders after cancel = %d, want 0", len(openOrders))
	}

	historyOrders, err := orderService.HistoryOrders(userID, symbol)
	if err != nil {
		t.Fatalf("query history orders failed: %v", err)
	}
	if len(historyOrders) != 1 || historyOrders[0].ID != order.ID || historyOrders[0].Status != model.PerpetualOrderStatusCanceled {
		t.Fatalf("history orders = %+v, want canceled order %d", historyOrders, order.ID)
	}

	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatalf("account not found after cancel: %v", err)
	}
	assertFloatNear(t, account.AvailableMargin, 99995.1, 1e-9, "available margin after cancel")
	assertFloatNear(t, account.FrozenMargin, 0, 1e-9, "frozen margin after cancel")
}

// TestPerpetualReversePositionIntegration 验证单向持仓反手流程：
// 用户已有多仓时提交更大数量的开空单，应先平多，再用剩余数量开空。
func TestPerpetualReversePositionIntegration(t *testing.T) {
	db := openPerpetualIntegrationDB(t)
	userID := uint64(time.Now().UnixNano())
	makerShortUserID := userID + 1
	makerLongUserID := userID + 2
	symbol := fmt.Sprintf("RV%dUSDT", time.Now().UnixNano()%1_000_000_000)
	orderService := seedPerpetualIntegrationContext(t, db, userID, symbol, makerShortUserID, makerLongUserID)

	_, err := orderService.CreateOrder(makerShortUserID, PerpetualCreateOrderRequest{
		Symbol:       symbol,
		Side:         model.PerpetualOrderSideSell,
		Type:         model.PerpetualOrderTypeLimit,
		PositionSide: model.PerpetualPositionSideShort,
		MarginMode:   model.PerpetualMarginModeIsolated,
		Price:        50000,
		Amount:       1,
		Leverage:     10,
	}, 50000)
	if err != nil {
		t.Fatalf("seed short maker order failed: %v", err)
	}

	openLongOrder, err := orderService.CreateOrder(userID, PerpetualCreateOrderRequest{
		Symbol:       symbol,
		Side:         model.PerpetualOrderSideBuy,
		Type:         model.PerpetualOrderTypeLimit,
		PositionSide: model.PerpetualPositionSideLong,
		MarginMode:   model.PerpetualMarginModeIsolated,
		Price:        50100,
		Amount:       1,
		Leverage:     10,
	}, 50000)
	if err != nil {
		t.Fatalf("open long order failed: %v", err)
	}
	if openLongOrder.Status != model.PerpetualOrderStatusCompleted {
		t.Fatalf("open long status = %d, want completed", openLongOrder.Status)
	}

	_, err = orderService.CreateOrder(makerLongUserID, PerpetualCreateOrderRequest{
		Symbol:       symbol,
		Side:         model.PerpetualOrderSideBuy,
		Type:         model.PerpetualOrderTypeLimit,
		PositionSide: model.PerpetualPositionSideLong,
		MarginMode:   model.PerpetualMarginModeIsolated,
		Price:        51000,
		Amount:       2,
		Leverage:     10,
	}, 51000)
	if err != nil {
		t.Fatalf("seed long maker order failed: %v", err)
	}

	reverseOrder, err := orderService.CreateOrder(userID, PerpetualCreateOrderRequest{
		Symbol:       symbol,
		Side:         model.PerpetualOrderSideSell,
		Type:         model.PerpetualOrderTypeLimit,
		PositionSide: model.PerpetualPositionSideShort,
		MarginMode:   model.PerpetualMarginModeIsolated,
		Price:        50900,
		Amount:       1.6,
		Leverage:     10,
	}, 51000)
	if err != nil {
		t.Fatalf("reverse order failed: %v", err)
	}
	if reverseOrder.Status != model.PerpetualOrderStatusCompleted {
		t.Fatalf("reverse order status = %d, want completed", reverseOrder.Status)
	}

	var longPosition model.PerpetualPosition
	err = db.Where("user_id = ? AND symbol = ? AND position_side = ?", userID, symbol, model.PerpetualPositionSideLong).First(&longPosition).Error
	if err == nil {
		assertFloatNear(t, longPosition.Amount, 0, 1e-9, "long position amount after reverse")
	} else if err != gorm.ErrRecordNotFound {
		t.Fatalf("query long position after reverse failed: %v", err)
	}

	var shortPosition model.PerpetualPosition
	if err := db.Where("user_id = ? AND symbol = ? AND position_side = ?", userID, symbol, model.PerpetualPositionSideShort).First(&shortPosition).Error; err != nil {
		t.Fatalf("short position not created after reverse: %v", err)
	}
	assertFloatNear(t, shortPosition.Amount, 0.6, 1e-9, "short position amount after reverse")
	assertFloatNear(t, shortPosition.EntryPrice, 51000, 1e-9, "short entry price after reverse")

	historyOrders, err := orderService.HistoryOrders(userID, symbol)
	if err != nil {
		t.Fatalf("query history orders after reverse failed: %v", err)
	}
	if len(historyOrders) < 3 {
		t.Fatalf("history order count = %d, want at least open, close, reverse open", len(historyOrders))
	}
}

// openPerpetualIntegrationDB 打开永续合约集成测试数据库。
// 未配置 CEX_TEST_DATABASE_DSN 时跳过测试，避免误写开发库或生产库。
func openPerpetualIntegrationDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("CEX_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set CEX_TEST_DATABASE_DSN to run perpetual order integration test")
	}
	if !strings.Contains(strings.ToLower(dsn), "test") {
		t.Fatalf("CEX_TEST_DATABASE_DSN must point to a test database; include 'test' in database name to avoid writing development data")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open integration db failed: %v", err)
	}
	if err := db.AutoMigrate(
		&model.PerpetualContract{},
		&model.PerpetualAccount{},
		&model.PerpetualOrder{},
		&model.PerpetualTrade{},
		&model.PerpetualPosition{},
		&model.PerpetualBalanceFlow{},
		&model.PerpetualInsuranceFund{},
		&model.PerpetualInsuranceFundFlow{},
		&model.PerpetualLiquidationEvent{},
	); err != nil {
		t.Fatalf("auto migrate perpetual tables failed: %v", err)
	}
	return db
}

// seedPerpetualIntegrationContext 准备测试合约、账户和永续订单服务。
func seedPerpetualIntegrationContext(t *testing.T, db *gorm.DB, userID uint64, symbol string, extraUserIDs ...uint64) *PerpetualOrderService {
	t.Helper()
	if err := db.Create(&model.PerpetualContract{
		Symbol:                symbol,
		Name:                  "IT/USDT",
		BaseCoin:              "IT",
		QuoteCoin:             "USDT",
		SettleCoin:            "USDT",
		PricePrecision:        2,
		AmountPrecision:       4,
		MinAmount:             0.001,
		MinNotional:           5,
		MaxLeverage:           100,
		MaintenanceMarginRate: 0.005,
		MakerFeeRate:          0.0002,
		TakerFeeRate:          0.0005,
		FundingIntervalHours:  8,
		Status:                1,
	}).Error; err != nil {
		t.Fatalf("seed contract failed: %v", err)
	}
	userIDs := append([]uint64{userID}, extraUserIDs...)
	for _, itemUserID := range userIDs {
		if err := db.Create(&model.PerpetualAccount{
			UserID:          itemUserID,
			SettleCoin:      "USDT",
			WalletBalance:   100000,
			AvailableMargin: 100000,
		}).Error; err != nil {
			t.Fatalf("seed account failed: %v", err)
		}
	}

	orderRepo := repo.NewPerpetualOrderRepo(db)
	contractRepo := repo.NewPerpetualContractRepo(db)
	accountRepo := repo.NewPerpetualAccountRepo(db)
	positionRepo := repo.NewPerpetualPositionRepo(db)
	tradeRepo := repo.NewPerpetualTradeRepo(db)
	flowRepo := repo.NewPerpetualBalanceFlowRepo(db)
	triggerRepo := repo.NewPerpetualTriggerOrderRepo(db)
	insuranceRepo := repo.NewPerpetualInsuranceFundRepo(db)
	liquidationRepo := repo.NewPerpetualLiquidationEventRepo(db)
	return NewPerpetualOrderService(orderRepo, contractRepo, accountRepo, positionRepo, tradeRepo, flowRepo, triggerRepo, insuranceRepo, liquidationRepo, nil, nil)
}
