package core

import "cex_backend/internal/engine/core/spot"

type OrderBook = spot.OrderBook

func InitOrderBooks(symbols []string)       { spot.InitOrderBooks(symbols) }
func GetOrderBook(symbol string) *OrderBook { return spot.GetOrderBook(symbol) }
