package convert

import (
	appModel "cex_backend/internal/biz/spot/model"
	engineModel "cex_backend/internal/engine/model"
)

func ToEngineOrder(order *appModel.Order) *engineModel.Order {
	if order == nil {
		return nil
	}
	return &engineModel.Order{
		ID:         order.ID,
		UserID:     order.UserID,
		Symbol:     order.Symbol,
		Side:       engineModel.BookSide(order.Side),
		Type:       string(order.Type),
		Price:      order.Price,
		Amount:     order.Amount,
		DealAmount: order.DealAmount,
		DealTotal:  order.DealTotal,
		Status:     engineModel.OrderStatus(order.Status),
		CreatedAt:  order.CreatedAt,
	}
}

func ApplyEngineOrder(order *appModel.Order, engineOrder *engineModel.Order) {
	if order == nil || engineOrder == nil {
		return
	}
	order.DealAmount = engineOrder.DealAmount
	order.DealTotal = engineOrder.DealTotal
	order.Status = appModel.OrderStatus(engineOrder.Status)
}
