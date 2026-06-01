package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestPerpetualRejectInsufficientMarginIntegration(t *testing.T) {
	db := openPerpetualIntegrationDB(t)
	userID := uint64(time.Now().UnixNano())
	symbol := fmt.Sprintf("IM%dUSDT", time.Now().UnixNano()%1_000_000_000)
	orderService := seedPerpetualIntegrationContext(t, db, userID, symbol)

	_, err := orderService.CreateOrder(userID, PerpetualCreateOrderRequest{
		Symbol:       symbol,
		Side:         model.PerpetualOrderSideBuy,
		Type:         model.PerpetualOrderTypeLimit,
		PositionSide: model.PerpetualPositionSideLong,
		MarginMode:   model.PerpetualMarginModeIsolated,
		Price:        50000,
		Amount:       30,
		Leverage:     10,
	}, 50000)
	if err == nil {
		t.Fatal("expected insufficient margin error")
	}
	if !strings.Contains(err.Error(), "insufficient") {
		t.Fatalf("error = %q, want insufficient margin", err.Error())
	}

	var orderCount int64
	if err := db.Model(&model.PerpetualOrder{}).
		Where("user_id = ? AND symbol = ?", userID, symbol).
		Count(&orderCount).Error; err != nil {
		t.Fatalf("count orders failed: %v", err)
	}
	if orderCount != 0 {
		t.Fatalf("order count after rejected order = %d, want 0", orderCount)
	}

	var account model.PerpetualAccount
	if err := db.Where("user_id = ?", userID).First(&account).Error; err != nil {
		t.Fatalf("account not found after rejected order: %v", err)
	}
	assertFloatNear(t, account.AvailableMargin, 100000, 1e-9, "available margin after rejected order")
	assertFloatNear(t, account.FrozenMargin, 0, 1e-9, "frozen margin after rejected order")
	assertFloatNear(t, account.PositionMargin, 0, 1e-9, "position margin after rejected order")
}

func TestPerpetualRejectReduceOnlyOverPositionIntegration(t *testing.T) {
	db := openPerpetualIntegrationDB(t)
	userID := uint64(time.Now().UnixNano())
	makerShortUserID := userID + 1
	symbol := fmt.Sprintf("RO%dUSDT", time.Now().UnixNano()%1_000_000_000)
	orderService := seedPerpetualIntegrationContext(t, db, userID, symbol, makerShortUserID)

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
		Amount:       1,
		Leverage:     10,
	}, 50000)
	if err != nil {
		t.Fatalf("market open order failed: %v", err)
	}
	if openOrder.Status != model.PerpetualOrderStatusCompleted {
		t.Fatalf("open order status = %d, want completed", openOrder.Status)
	}

	_, err = orderService.CreateOrder(userID, PerpetualCreateOrderRequest{
		Symbol:       symbol,
		Side:         model.PerpetualOrderSideSell,
		Type:         model.PerpetualOrderTypeLimit,
		PositionSide: model.PerpetualPositionSideLong,
		MarginMode:   model.PerpetualMarginModeIsolated,
		ReduceOnly:   true,
		Price:        51000,
		Amount:       1.1,
		Leverage:     10,
	}, 51000)
	if err == nil {
		t.Fatal("expected reduce-only over position error")
	}

	var position model.PerpetualPosition
	if err := db.Where(
		"user_id = ? AND symbol = ? AND position_side = ?",
		userID,
		symbol,
		model.PerpetualPositionSideLong,
	).First(&position).Error; err != nil {
		t.Fatalf("position not found after rejected reduce-only order: %v", err)
	}
	assertFloatNear(t, position.Amount, 1, 1e-9, "position amount after rejected reduce-only order")

	openOrders, err := orderService.OpenOrders(userID, symbol)
	if err != nil {
		t.Fatalf("query open orders failed: %v", err)
	}
	if len(openOrders) != 0 {
		t.Fatalf("open orders after rejected reduce-only order = %d, want 0", len(openOrders))
	}
}
