package model

import (
	"time"
)

// ====================== 资产状态枚举 ======================
type BalanceStatus int

const (
	BalanceStatusNormal BalanceStatus = iota // 0 正常
	BalanceStatusFreeze                      // 1 冻结
)

func (s BalanceStatus) String() string {
	switch s {
	case BalanceStatusNormal:
		return "正常"
	case BalanceStatusFreeze:
		return "冻结"
	default:
		return "未知状态"
	}
}

func (s BalanceStatus) IsNormal() bool { return s == BalanceStatusNormal }
func (s BalanceStatus) IsFreeze() bool { return s == BalanceStatusFreeze }

// ====================== 用户资产结构体 ======================
type UserBalance struct {
	ID        uint64        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID    uint64        `gorm:"column:user_id;index;not null" json:"userId"`
	Symbol    string        `gorm:"column:symbol;size:30;index;not null" json:"symbol"`
	Coin      string        `gorm:"column:coin;size:30;not null" json:"coin"` // 加这行
	Available float64       `gorm:"column:available;not null;default:0" json:"available"`
	Frozen    float64       `gorm:"column:frozen;not null;default:0" json:"frozen"`
	Status    BalanceStatus `gorm:"column:status;type:int;default:0" json:"status"`
	CreatedAt time.Time     `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt time.Time     `gorm:"column:updated_at;default:CURRENT_TIMESTAMP" json:"updatedAt"`
}

func (UserBalance) TableName() string {
	return "user_balance"
}
