package model

import "gorm.io/gorm"

// Trade 成交记录（和 Order、Pair、UserBalance 同级）
type Trade struct {
	gorm.Model
	Symbol   string `gorm:"size:30;index"`
	Price    float64
	Amount   float64
	Total    float64
	BuyID    uint   // 买单ID
	SellID   uint   // 卖单ID
	BuyerID  uint64 // 买方用户ID
	SellerID uint64 // 卖方用户ID
}
