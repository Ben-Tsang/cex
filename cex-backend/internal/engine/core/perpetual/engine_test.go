package perpetual

import (
	engineModel "cex_backend/internal/engine/model"
	"testing"
)

// TestMarketOrderRequiresCounterparty 验证市价单不能凭空成交。
func TestMarketOrderRequiresCounterparty(t *testing.T) {
	engine := NewPerpetualMatchingEngine()
	result, err := engine.SubmitOrder(&engineModel.Order{
		ID:     1,
		UserID: 1001,
		Symbol: "BTCUSDT",
		Side:   engineModel.BookSideBuy,
		Type:   "market",
		Amount: 1,
	})
	if err != nil {
		t.Fatalf("submit market order failed: %v", err)
	}
	if len(result.Trades) != 0 {
		t.Fatalf("market order trades = %d, want 0", len(result.Trades))
	}
	if result.Order.Status != engineModel.OrderStatusCanceled {
		t.Fatalf("market order status = %d, want canceled", result.Order.Status)
	}
}

// TestMarketOrderConsumesBestCounterparty 验证市价单只能吃订单簿里已有的对手盘。
func TestMarketOrderConsumesBestCounterparty(t *testing.T) {
	engine := NewPerpetualMatchingEngine()
	_, err := engine.SubmitOrder(&engineModel.Order{
		ID:     1,
		UserID: 1001,
		Symbol: "BTCUSDT",
		Side:   engineModel.BookSideSell,
		Type:   "limit",
		Price:  50000,
		Amount: 1,
	})
	if err != nil {
		t.Fatalf("submit maker order failed: %v", err)
	}

	result, err := engine.SubmitOrder(&engineModel.Order{
		ID:     2,
		UserID: 1002,
		Symbol: "BTCUSDT",
		Side:   engineModel.BookSideBuy,
		Type:   "market",
		Amount: 0.4,
	})
	if err != nil {
		t.Fatalf("submit market order failed: %v", err)
	}
	if len(result.Trades) != 1 {
		t.Fatalf("market order trades = %d, want 1", len(result.Trades))
	}
	trade := result.Trades[0]
	if trade.Price != 50000 {
		t.Fatalf("trade price = %f, want 50000", trade.Price)
	}
	if trade.Amount != 0.4 {
		t.Fatalf("trade amount = %f, want 0.4", trade.Amount)
	}
	if trade.BuyID != 2 || trade.SellID != 1 {
		t.Fatalf("trade orders = buy %d sell %d, want buy 2 sell 1", trade.BuyID, trade.SellID)
	}
}
