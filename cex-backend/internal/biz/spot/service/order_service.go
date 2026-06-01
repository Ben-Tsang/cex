package service

import (
	assetRepo "cex_backend/internal/biz/asset/repo"
	notificationModel "cex_backend/internal/biz/notification/model"
	notificationService "cex_backend/internal/biz/notification/service"
	"cex_backend/internal/biz/spot/model"
	spotRepo "cex_backend/internal/biz/spot/repo"
	"cex_backend/internal/biz/spot/service/kline"
	"cex_backend/internal/biz/spot/service/market"
	"cex_backend/internal/engine/convert"
	"cex_backend/internal/engine/core"
	wsCore "cex_backend/internal/support/websocket/core"
	"cex_backend/internal/support/websocket/push"
	"encoding/json"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type OrderService struct {
	repo            *spotRepo.OrderRepo
	tradeRepo       *spotRepo.TradeRepo
	balanceRepo     *assetRepo.UserBalanceRepo
	marketRepo      *spotRepo.PairRepo
	wsManager       *wsCore.Manager
	marketEventSvc  *market.MarketEventService
	notificationSvc *notificationService.NotificationService
}

func NewOrderService(
	repo *spotRepo.OrderRepo,
	tradeRepo *spotRepo.TradeRepo,
	balanceRepo *assetRepo.UserBalanceRepo,
	marketRepo *spotRepo.PairRepo,
	wsManager *wsCore.Manager,
	marketEventSvc *market.MarketEventService,
	notificationSvc *notificationService.NotificationService,
) *OrderService {
	return &OrderService{
		repo:            repo,
		tradeRepo:       tradeRepo,
		balanceRepo:     balanceRepo,
		marketRepo:      marketRepo,
		wsManager:       wsManager,
		marketEventSvc:  marketEventSvc,
		notificationSvc: notificationSvc,
	}
}

func (s *OrderService) Create(order *model.Order) error {
	var (
		validTrades []*model.Trade
		pushOrders  []*model.Order
	)

	err := s.repo.DB().Transaction(func(tx *gorm.DB) error {
		market, err := s.marketRepo.GetBySymbol(order.Symbol)
		if err != nil {
			return errors.New("交易对不存在")
		}

		if order.Side == model.OrderSideBuy {
			order.FrozenSymbol = market.QuoteCoin
			order.FrozenAmount = order.Total
		} else {
			order.FrozenSymbol = market.BaseCoin
			order.FrozenAmount = order.Amount
		}

		order.Status = model.OrderStatusWaiting

		if err := s.balanceRepo.FreezeBalanceTx(tx, order.UserID, order.FrozenSymbol, order.FrozenAmount); err != nil {
			return errors.New("余额不足，" + err.Error())
		}

		if err := tx.Create(order).Error; err != nil {
			return err
		}

		engineOrder := convert.ToEngineOrder(order)
		result, err := core.SubmitOrder(engineOrder)
		if err != nil {
			return err
		}

		convert.ApplyEngineOrder(order, result.Order)
		if err := tx.Save(order).Error; err != nil {
			return err
		}

		if err := s.releaseOrderFrozenDiffTx(tx, order); err != nil {
			return err
		}

		pushOrders = append(pushOrders, cloneOrder(order))

		seenMaker := make(map[uint]bool)
		for _, makerEngineOrder := range result.MakerOrders {
			if makerEngineOrder == nil || seenMaker[makerEngineOrder.ID] {
				continue
			}
			seenMaker[makerEngineOrder.ID] = true

			var makerOrder model.Order
			if err := tx.First(&makerOrder, makerEngineOrder.ID).Error; err != nil {
				return err
			}

			convert.ApplyEngineOrder(&makerOrder, makerEngineOrder)
			if err := tx.Save(&makerOrder).Error; err != nil {
				return err
			}

			if err := s.releaseOrderFrozenDiffTx(tx, &makerOrder); err != nil {
				return err
			}

			pushOrders = append(pushOrders, cloneOrder(&makerOrder))
		}

		trades := convert.ToModelTrades(result.Trades)
		validTrades = make([]*model.Trade, 0, len(trades))
		for _, trade := range trades {
			if trade == nil || trade.Amount <= 0 || trade.Total <= 0 {
				continue
			}
			if err := s.tradeRepo.Create(tx, trade); err != nil {
				return err
			}
			validTrades = append(validTrades, trade)
		}

		if err := s.settleTradesTx(tx, validTrades, &market); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	takerSide := model.OrderSideBuy.String()
	if order.Side == model.OrderSideSell {
		takerSide = model.OrderSideSell.String()
	}

	for _, trade := range validTrades {
		kline.PushTrade(trade.Symbol, trade.Price, trade.Amount)
		s.marketEventSvc.OnTrade(trade, takerSide)
		s.pushTradeExecution(trade)
	}

	// 成交通知按"每个订单一条"发送（bot 不发），避免逐笔成交刷屏导致全部已读后仍有未读。
	if order.DealAmount > 0 && !isSpotSimUser(order.UserID) {
		s.notifySpotOrderFilled(order)
	}

	if len(validTrades) == 0 {
		s.pushOrderCreated(order.UserID, order)
	}
	for _, pushOrder := range uniqueOrders(pushOrders) {
		s.pushOrderUpdated(pushOrder.UserID, pushOrder)
	}
	s.pushDepth8(order.Symbol)

	return nil
}

func (s *OrderService) Cancel(userId uint64, orderId uint) error {
	var canceledOrder *model.Order

	err := s.repo.DB().Transaction(func(tx *gorm.DB) error {
		var order model.Order
		if err := tx.First(&order, orderId).Error; err != nil {
			return err
		}

		if order.UserID != userId {
			return errors.New("无权限")
		}
		if !order.IsOpen() {
			return errors.New("订单不可撤销")
		}

		engineOrder := convert.ToEngineOrder(&order)
		if _, err := core.CancelOrder(engineOrder); err != nil {
			return err
		}

		unfreezeAmount := order.RemainingFrozenAmount()
		if unfreezeAmount > 0 {
			if err := s.balanceRepo.UnfreezeBalanceTx(tx, userId, order.FrozenSymbol, unfreezeAmount); err != nil {
				return err
			}
		}

		order.Status = model.OrderStatusCanceled
		if err := tx.Save(&order).Error; err != nil {
			return err
		}

		canceledOrder = cloneOrder(&order)
		return nil
	})
	if err != nil {
		return err
	}

	if canceledOrder != nil {
		s.pushOrderCanceled(userId, canceledOrder)
		s.pushOrderUpdated(userId, canceledOrder)
		s.pushDepth8(canceledOrder.Symbol)
	}

	return nil
}

func (s *OrderService) OrderTrades(userID uint64, orderID uint) ([]model.Trade, error) {
	if orderID == 0 {
		return nil, errors.New("订单ID不能为空")
	}
	if _, err := s.repo.GetByIdAndUserId(orderID, userID); err != nil {
		return nil, errors.New("订单不存在或无权访问")
	}
	return s.tradeRepo.ListByOrderAndUser(orderID, userID)
}

func (s *OrderService) pushDepth8(symbol string) {
	ob := core.GetOrderBook(symbol)
	if ob == nil {
		return
	}

	bids8, asks8 := ob.Depth8Aggregate()
	_ = push.SendDepth8(s.wsManager, symbol, bids8, asks8)
}

func (s *OrderService) OpenOrders(userId uint64, symbol string) ([]model.Order, error) {
	return s.repo.OpenOrders(userId, symbol)
}

func (s *OrderService) HistoryOrders(userId uint64, symbol string) ([]model.Order, error) {
	return s.repo.HistoryOrders(userId, symbol)
}

func (s *OrderService) ListUserOrders(uid uint64) ([]model.Order, error) {
	return s.repo.ListByUser(uid)
}

func (s *OrderService) settleTradesTx(tx *gorm.DB, trades []*model.Trade, market *model.Pair) error {
	for _, t := range trades {
		if err := s.settleBuyerTx(tx, t, market); err != nil {
			return err
		}
		if err := s.settleSellerTx(tx, t, market); err != nil {
			return err
		}
	}
	return nil
}

func (s *OrderService) settleBuyerTx(tx *gorm.DB, t *model.Trade, market *model.Pair) error {
	if t.Total <= 0 {
		return nil
	}
	if err := s.balanceRepo.SubFrozenTx(tx, t.BuyerID, market.QuoteCoin, t.Total); err != nil {
		return err
	}
	if err := s.balanceRepo.EnsureAddAvailableTx(tx, t.BuyerID, market.BaseCoin, t.Amount); err != nil {
		return err
	}
	return nil
}

func (s *OrderService) settleSellerTx(tx *gorm.DB, t *model.Trade, market *model.Pair) error {
	if t.Amount <= 0 {
		return nil
	}
	if err := s.balanceRepo.SubFrozenTx(tx, t.SellerID, market.BaseCoin, t.Amount); err != nil {
		return err
	}
	if err := s.balanceRepo.EnsureAddAvailableTx(tx, t.SellerID, market.QuoteCoin, t.Total); err != nil {
		return err
	}
	return nil
}

func (s *OrderService) releaseBuyOrderDiffTx(tx *gorm.DB, order *model.Order) error {
	if order.Side != model.OrderSideBuy {
		return nil
	}

	remainingAmount := order.Amount - order.DealAmount
	if remainingAmount < 0 {
		remainingAmount = 0
	}

	needFrozen := remainingAmount * order.Price
	currentShouldFrozen := order.FrozenAmount - order.DealTotal
	extra := currentShouldFrozen - needFrozen
	if extra <= 0 {
		return nil
	}

	if err := s.balanceRepo.SubFrozenTx(tx, order.UserID, order.FrozenSymbol, extra); err != nil {
		return err
	}
	if err := s.balanceRepo.AddAvailableTx(tx, order.UserID, order.FrozenSymbol, extra); err != nil {
		return err
	}

	order.FrozenAmount -= extra
	if order.FrozenAmount < 0 {
		order.FrozenAmount = 0
	}

	return tx.Model(&model.Order{}).
		Where("id = ?", order.ID).
		Update("frozen_amount", order.FrozenAmount).Error
}

func (s *OrderService) releaseOrderFrozenDiffTx(tx *gorm.DB, order *model.Order) error {
	if order == nil {
		return nil
	}
	if order.IsOpen() {
		return s.releaseBuyOrderDiffTx(tx, order)
	}

	remaining := order.RemainingFrozenAmount()
	if remaining <= 0 {
		return nil
	}
	if err := s.balanceRepo.SubFrozenTx(tx, order.UserID, order.FrozenSymbol, remaining); err != nil {
		return err
	}
	if err := s.balanceRepo.AddAvailableTx(tx, order.UserID, order.FrozenSymbol, remaining); err != nil {
		return err
	}

	order.FrozenAmount -= remaining
	if order.FrozenAmount < 0 {
		order.FrozenAmount = 0
	}

	return tx.Model(&model.Order{}).
		Where("id = ?", order.ID).
		Update("frozen_amount", order.FrozenAmount).Error
}

func (s *OrderService) pushOrderCreated(userID uint64, order *model.Order) {
	msg := fmt.Sprintf(`{"event":"order_created","data":{"orderNo":"%s","symbol":"%s","side":"%s","type":"%s","price":%f,"amount":%f}}`,
		order.OrderNo, order.Symbol, order.Side, order.Type, order.Price, order.Amount)
	s.wsManager.PushToUser(userID, []byte(msg))
}

func (s *OrderService) pushOrderCanceled(userID uint64, order *model.Order) {
	msg := fmt.Sprintf(`{"event":"order_canceled","data":{"orderNo":"%s"}}`, order.OrderNo)
	s.wsManager.PushToUser(userID, []byte(msg))
}

func (s *OrderService) pushOrderUpdated(userID uint64, order *model.Order) {
	if s.wsManager == nil || order == nil {
		return
	}

	payload := map[string]any{
		"event": "order_update",
		"data": map[string]any{
			"id":           order.ID,
			"orderNo":      order.OrderNo,
			"userId":       order.UserID,
			"symbol":       order.Symbol,
			"side":         order.Side,
			"type":         order.Type,
			"price":        order.Price,
			"amount":       order.Amount,
			"dealAmount":   order.DealAmount,
			"dealTotal":    order.DealTotal,
			"status":       order.Status.String(),
			"frozenSymbol": order.FrozenSymbol,
			"frozenAmount": order.FrozenAmount,
		},
	}

	if msg, err := json.Marshal(payload); err == nil {
		s.wsManager.PushToUser(userID, msg)
	}
}

func (s *OrderService) pushTradeExecution(trade *model.Trade) {
	if s.wsManager == nil || trade == nil {
		return
	}

	payload := map[string]any{
		"event": "trade_execution",
		"data": map[string]any{
			"symbol":    trade.Symbol,
			"price":     trade.Price,
			"amount":    trade.Amount,
			"total":     trade.Total,
			"buyOrder":  trade.BuyID,
			"sellOrder": trade.SellID,
			"buyerId":   trade.BuyerID,
			"sellerId":  trade.SellerID,
		},
	}

	msg, err := json.Marshal(payload)
	if err != nil {
		return
	}

	s.wsManager.PushToUser(trade.BuyerID, msg)
	if trade.SellerID != trade.BuyerID {
		s.wsManager.PushToUser(trade.SellerID, msg)
	}
}

// notifySpotOrderFilled 在订单成交后给下单用户发送一条汇总成交通知（按订单维度，避免逐笔刷屏）。
func (s *OrderService) notifySpotOrderFilled(order *model.Order) {
	if s.notificationSvc == nil || order == nil || order.DealAmount <= 0 {
		return
	}
	avgPrice := order.DealTotal / order.DealAmount
	title := "现货买入成交"
	if order.Side == model.OrderSideSell {
		title = "现货卖出成交"
	}
	_, _ = s.notificationSvc.Create(notificationService.CreateNotificationRequest{
		UserID:  order.UserID,
		Type:    notificationModel.NotificationTypeTrade,
		Level:   notificationModel.NotificationLevelSuccess,
		Title:   title,
		Content: fmt.Sprintf("%s 成交数量 %.8f，成交均价 %.8f。", order.Symbol, order.DealAmount, avgPrice),
		BizType: "spot_order",
		BizID:   order.ID,
		Symbol:  order.Symbol,
	})
}

// createSpotTradeNotifications 为现货成交双方创建站内消息。
func (s *OrderService) createSpotTradeNotifications(trade *model.Trade) {
	if s.notificationSvc == nil || trade == nil {
		return
	}
	content := fmt.Sprintf("%s 现货成交，价格 %.8f，数量 %.8f，成交额 %.8f。", trade.Symbol, trade.Price, trade.Amount, trade.Total)
	if trade.BuyerID > 0 && !isSpotSimUser(trade.BuyerID) {
		_, _ = s.notificationSvc.Create(notificationService.CreateNotificationRequest{
			UserID:  trade.BuyerID,
			Type:    notificationModel.NotificationTypeTrade,
			Level:   notificationModel.NotificationLevelSuccess,
			Title:   "现货买入成交",
			Content: content,
			BizType: "spot_trade",
			BizID:   trade.ID,
			Symbol:  trade.Symbol,
		})
	}
	if trade.SellerID != trade.BuyerID && !isSpotSimUser(trade.SellerID) {
		_, _ = s.notificationSvc.Create(notificationService.CreateNotificationRequest{
			UserID:  trade.SellerID,
			Type:    notificationModel.NotificationTypeTrade,
			Level:   notificationModel.NotificationLevelSuccess,
			Title:   "现货卖出成交",
			Content: content,
			BizType: "spot_trade",
			BizID:   trade.ID,
			Symbol:  trade.Symbol,
		})
	}
}

func cloneOrder(order *model.Order) *model.Order {
	if order == nil {
		return nil
	}
	cp := *order
	return &cp
}

func uniqueOrders(list []*model.Order) []*model.Order {
	seen := make(map[uint]bool)
	result := make([]*model.Order, 0, len(list))
	for _, order := range list {
		if order == nil || seen[order.ID] {
			continue
		}
		seen[order.ID] = true
		result = append(result, order)
	}
	return result
}
