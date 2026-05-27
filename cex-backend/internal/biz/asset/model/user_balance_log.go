package model

import (
	"time"
)

// 资金流水类型：充值、提现、交易、手续费等
type BalanceLogType int

const (
	BalanceLogRecharge   BalanceLogType = 1 // 充值
	BalanceLogWithdraw   BalanceLogType = 2 // 提现
	BalanceLogTrade      BalanceLogType = 3 // 交易
	BalanceLogCommission BalanceLogType = 4 // 手续费
)

// 资金流水表（核心！所有钱的变动都要记录）
type UserBalanceLog struct {
	ID        uint64         `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID    uint64         `gorm:"column:user_id;index;not null" json:"userId"`
	Symbol    string         `gorm:"column:symbol;size:30;not null" json:"symbol"`
	Type      BalanceLogType `gorm:"column:type;not null" json:"type"`     // 类型
	Amount    float64        `gorm:"column:amount;not null" json:"amount"` // 变动金额
	Before    float64        `gorm:"column:before;not null" json:"before"` // 变动前
	After     float64        `gorm:"column:after;not null" json:"after"`   // 变动后
	Remark    string         `gorm:"column:remark;size:255" json:"remark"`
	CreatedAt time.Time      `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"createdAt"`
}

func (UserBalanceLog) TableName() string {
	return "user_balance_log"
}
