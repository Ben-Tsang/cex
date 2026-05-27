package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"math"
	"testing"
)

// TestMergedLongPositionRisk 验证多笔不同杠杆开多成交后，合并仓位的均价、保证金、综合杠杆和强平价。
func TestMergedLongPositionRisk(t *testing.T) {
	firstPrice := 50000.0
	firstAmount := 1.0
	firstMargin := firstPrice * firstAmount / 10

	secondPrice := 51000.0
	secondAmount := 2.0
	secondMargin := secondPrice * secondAmount / 20

	amount := firstAmount + secondAmount
	notional := firstPrice*firstAmount + secondPrice*secondAmount
	entryPrice := notional / amount
	positionMargin := firstMargin + secondMargin
	maintenanceMargin := notional * 0.01

	assertFloatNear(t, entryPrice, 50666.666666, 0.0001, "entry price")
	assertFloatNear(t, positionMargin, 10100, 0.0001, "position margin")

	effectiveLeverage := CalcPerpetualEffectiveLeverage(notional, positionMargin)
	if effectiveLeverage != 15 {
		t.Fatalf("effective leverage = %d, want 15", effectiveLeverage)
	}

	liquidationPrice := CalcPerpetualLiquidationPriceByMargin(
		entryPrice,
		amount,
		positionMargin,
		maintenanceMargin,
		model.PerpetualPositionSideLong,
	)
	assertFloatNear(t, liquidationPrice, 47806.666666, 0.0001, "liquidation price")

	unrealizedPnl := CalcPerpetualUnrealizedPnl(model.PerpetualPositionSideLong, entryPrice, 52000, amount)
	assertFloatNear(t, unrealizedPnl, 4000, 0.0001, "unrealized pnl")
}

// TestMergedShortPositionRisk 验证空仓合并后，强平价在开仓均价上方。
func TestMergedShortPositionRisk(t *testing.T) {
	entryPrice := 49000.0
	amount := 3.0
	notional := entryPrice * amount
	positionMargin := notional / 30
	maintenanceMargin := notional * 0.01

	liquidationPrice := CalcPerpetualLiquidationPriceByMargin(
		entryPrice,
		amount,
		positionMargin,
		maintenanceMargin,
		model.PerpetualPositionSideShort,
	)

	if liquidationPrice <= entryPrice {
		t.Fatalf("short liquidation price = %f, want greater than entry price %f", liquidationPrice, entryPrice)
	}
	assertFloatNear(t, liquidationPrice, 50143.333333, 0.0001, "short liquidation price")
}

// TestPartialCloseSettlement 验证部分平仓后，保证金按比例释放，剩余仓位和已实现盈亏正确。
func TestPartialCloseSettlement(t *testing.T) {
	position := mergedLongPositionFixture()

	settlement, err := CalcPerpetualCloseSettlement(position, 52000, 1)
	if err != nil {
		t.Fatalf("close settlement failed: %v", err)
	}

	if settlement.PositionFullyClosed {
		t.Fatal("partial close should not fully close position")
	}
	assertFloatNear(t, settlement.ReleasedMargin, 3366.666666, 0.0001, "released margin")
	assertFloatNear(t, settlement.RealizedPnl, 1333.333333, 0.0001, "realized pnl")
	assertFloatNear(t, settlement.RemainingAmount, 2, 0.0001, "remaining amount")
	assertFloatNear(t, settlement.RemainingMargin, 6733.333333, 0.0001, "remaining margin")
	assertFloatNear(t, settlement.RemainingNotional, 101333.333333, 0.0001, "remaining notional")
	assertFloatNear(t, settlement.UnrealizedPnl, 2666.666666, 0.0001, "remaining unrealized pnl")
	assertFloatNear(t, settlement.LiquidationPrice, 47806.666666, 0.0001, "remaining liquidation price")
	if settlement.EffectiveLeverage != 15 {
		t.Fatalf("remaining effective leverage = %d, want 15", settlement.EffectiveLeverage)
	}
}

// TestFullCloseSettlement 验证完全平仓后，仓位数量、保证金、强平价和未实现盈亏归零。
func TestFullCloseSettlement(t *testing.T) {
	position := mergedLongPositionFixture()

	settlement, err := CalcPerpetualCloseSettlement(position, 52000, 3)
	if err != nil {
		t.Fatalf("close settlement failed: %v", err)
	}

	if !settlement.PositionFullyClosed {
		t.Fatal("full close should mark position fully closed")
	}
	assertFloatNear(t, settlement.ReleasedMargin, 10100, 0.0001, "released margin")
	assertFloatNear(t, settlement.RealizedPnl, 4000, 0.0001, "realized pnl")
	assertFloatNear(t, settlement.RemainingAmount, 0, 0.0001, "remaining amount")
	assertFloatNear(t, settlement.RemainingMargin, 0, 0.0001, "remaining margin")
	assertFloatNear(t, settlement.RemainingNotional, 0, 0.0001, "remaining notional")
	assertFloatNear(t, settlement.UnrealizedPnl, 0, 0.0001, "unrealized pnl")
	assertFloatNear(t, settlement.LiquidationPrice, 0, 0.0001, "liquidation price")
}

func mergedLongPositionFixture() *model.PerpetualPosition {
	notional := 152000.0
	amount := 3.0
	return &model.PerpetualPosition{
		UserID:            1001,
		Symbol:            "BTCUSDT",
		PositionSide:      model.PerpetualPositionSideLong,
		MarginMode:        model.PerpetualMarginModeIsolated,
		Leverage:          15,
		Amount:            amount,
		EntryPrice:        notional / amount,
		MarkPrice:         52000,
		PositionNotional:  notional,
		PositionMargin:    10100,
		MaintenanceMargin: notional * 0.01,
		LiquidationPrice:  47806.666666,
	}
}

func assertFloatNear(t *testing.T, got, want, tolerance float64, name string) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("%s = %f, want %f", name, got, want)
	}
}
