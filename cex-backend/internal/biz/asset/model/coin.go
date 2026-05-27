package model

import "gorm.io/gorm"

// Coin 币种表
type Coin struct {
	gorm.Model         // ID, CreatedAt, UpdatedAt, DeletedAt
	CoinCode    string `gorm:"type:varchar(20);uniqueIndex;not null" json:"coinCode"` // BTC, USDT
	CoinName    string `gorm:"type:varchar(50);not null" json:"coinName"`             // 币种名称
	Precision   int    `gorm:"default:8" json:"precision"`                            // 小数精度
	CanDeposit  bool   `gorm:"default:true" json:"canDeposit"`                        // 允许充值
	CanWithdraw bool   `gorm:"default:true" json:"canWithdraw"`                       // 允许提现
	Status      int    `gorm:"default:1" json:"status"`                               // 1=启用 0=禁用
	IsQuote     bool   `gorm:"default:false" json:"isQuote"`                          // 是否计价币
}
