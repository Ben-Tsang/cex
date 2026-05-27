package market

import (
	"cex_backend/internal/biz/spot/model"
	"cex_backend/internal/engine/core"
	wsCore "cex_backend/internal/support/websocket/core"
	"cex_backend/internal/support/websocket/push"
)

type MarketEventService struct {
	wsManager *wsCore.Manager

	tickerSvc *TickerService
}

func NewMarketEventService(
	wsManager *wsCore.Manager,
	tickerSvc *TickerService,
) *MarketEventService {
	return &MarketEventService{
		wsManager: wsManager,
		tickerSvc: tickerSvc,
	}
}

// OnTrade 成交后统一更新行情
func (s *MarketEventService) OnTrade(
	trade *model.Trade,
	takerSide string,
) {
	if trade == nil {
		return
	}

	// ======================
	// 更新 ticker
	// ======================

	s.tickerSvc.UpdateTrade(
		trade.Symbol,
		trade.Price,
		trade.Amount,
		trade.Total,
	)

	// ======================
	// 推送最新成交
	// ======================

	push.Broadcast(
		s.wsManager,
		"trades:"+trade.Symbol,
		"trades",
		map[string]any{
			"price":  trade.Price,
			"amount": trade.Amount,
			"side":   takerSide,
		},
	)

	// ======================
	// 推送 ticker
	// ======================

	ticker := s.tickerSvc.Get(trade.Symbol)

	push.Broadcast(
		s.wsManager,
		"ticker:"+trade.Symbol,
		"ticker",
		ticker,
	)

	// ======================
	// 推送盘口
	// ======================

	ob := core.GetOrderBook(trade.Symbol)
	if ob != nil {
		bids, asks := ob.Depth8Aggregate()

		push.SendDepth8(
			s.wsManager,
			trade.Symbol,
			bids,
			asks,
		)
	}
}
