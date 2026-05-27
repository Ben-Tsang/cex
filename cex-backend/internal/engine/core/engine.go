package core

import (
	"cex_backend/internal/engine/core/spot"
	engineModel "cex_backend/internal/engine/model"
)

type OnTradeFunc = spot.OnTradeFunc

func OnTrade(f OnTradeFunc) { spot.OnTrade(f) }
func SubmitOrder(order *engineModel.Order) (*engineModel.SubmitResult, error) {
	return spot.SubmitOrder(order)
}
func CancelOrder(order *engineModel.Order) (*engineModel.Order, error) {
	return spot.CancelOrder(order)
}
