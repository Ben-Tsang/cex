package model

import "time"

type Trade struct {
	Symbol    string
	Side      BookSide
	Price     float64
	Amount    float64
	Total     float64
	BuyID     uint
	SellID    uint
	BuyerID   uint64
	SellerID  uint64
	CreatedAt time.Time
}
