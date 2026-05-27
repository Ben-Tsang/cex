package model

import "gorm.io/gorm"

// Pair 交易对表（最核心）
type Pair struct {
	gorm.Model
	Symbol          string  `gorm:"size:30;uniqueIndex;not null" json:"symbol"` // BTCUSDT
	Name            string  `gorm:"size:50;not null" json:"name"`               // BTC/USDT
	BaseCoin        string  `gorm:"size:20;not null" json:"baseCoin"`           // 交易币 BTC
	QuoteCoin       string  `gorm:"size:20;not null" json:"quoteCoin"`          // 计价币 USDT
	PricePrecision  int     `gorm:"default:2" json:"pricePrecision"`            // 价格小数位数
	AmountPrecision int     `gorm:"default:4" json:"amountPrecision"`           // 数量小数位数
	MinAmount       float64 `gorm:"default:0.0001" json:"minAmount"`            // 最小下单数量
	MinTotal        float64 `gorm:"default:0.1" json:"minTotal"`                // 最小交易额
	Status          int     `gorm:"default:1" json:"status"`                    // 1=启用 0=禁用
	Sort            int     `gorm:"default:0" json:"sort"`                      // 排序
}
