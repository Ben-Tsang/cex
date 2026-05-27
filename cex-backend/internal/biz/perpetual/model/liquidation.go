package model

import (
	"time"

	"gorm.io/gorm"
)

// PerpetualLiquidationStatus 表示永续合约强平事件的处理状态。
type PerpetualLiquidationStatus string

const (
	PerpetualLiquidationStatusCompleted PerpetualLiquidationStatus = "completed" // 强平已完成。
	PerpetualLiquidationStatusFailed    PerpetualLiquidationStatus = "failed"    // 强平失败。
)

// PerpetualLiquidationEvent 是永续合约强平事件表。
type PerpetualLiquidationEvent struct {
	gorm.Model
	UserID         uint64                     `gorm:"index;not null" json:"userId"`                             // 用户ID。
	Symbol         string                     `gorm:"size:30;index;not null" json:"symbol"`                     // 合约交易对。
	PositionSide   PerpetualPositionSide      `gorm:"size:10;index;not null" json:"positionSide"`               // 被强平的仓位方向。
	MarginMode     PerpetualMarginMode        `gorm:"size:20;not null" json:"marginMode"`                       // 保证金模式。
	Leverage       int                        `gorm:"default:1" json:"leverage"`                                // 杠杆倍数。
	TriggerPrice   float64                    `gorm:"default:0" json:"triggerPrice"`                            // 仓位强平触发价。
	MarkPrice      float64                    `gorm:"default:0" json:"markPrice"`                               // 强平发生时的标记价格。
	EntryPrice     float64                    `gorm:"default:0" json:"entryPrice"`                              // 仓位开仓均价。
	Amount         float64                    `gorm:"default:0" json:"amount"`                                  // 强平数量。
	ClosePrice     float64                    `gorm:"default:0" json:"closePrice"`                              // 实际平仓价格。
	CloseOrderID   uint                       `gorm:"index;default:0" json:"closeOrderId"`                      // 强平产生的平仓订单ID。
	PositionMargin float64                    `gorm:"default:0" json:"positionMargin"`                          // 强平前仓位保证金。
	ReleasedMargin float64                    `gorm:"default:0" json:"releasedMargin"`                          // 强平释放的保证金。
	RealizedPnl    float64                    `gorm:"default:0" json:"realizedPnl"`                             // 强平产生的已实现盈亏。
	Fee            float64                    `gorm:"default:0" json:"fee"`                                     // 强平订单手续费。
	InsuranceCover float64                    `gorm:"default:0" json:"insuranceCover"`                          // 保险基金兜底金额。
	Status         PerpetualLiquidationStatus `gorm:"size:20;index;not null;default:'completed'" json:"status"` // 事件状态。
	TriggeredAt    time.Time                  `gorm:"index;not null" json:"triggeredAt"`                        // 强平触发时间。
	Remark         string                     `gorm:"size:255;default:''" json:"remark"`                        // 备注。
}
