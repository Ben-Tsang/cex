package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	NotificationTypeOrder  = "ORDER"  // 订单状态消息。
	NotificationTypeTrade  = "TRADE"  // 成交消息。
	NotificationTypeAsset  = "ASSET"  // 资产变动消息。
	NotificationTypeRisk   = "RISK"   // 风险提醒消息。
	NotificationTypeSystem = "SYSTEM" // 系统公告消息。

	NotificationLevelInfo    = "info"    // 普通消息。
	NotificationLevelSuccess = "success" // 成功消息。
	NotificationLevelWarning = "warning" // 警告消息。
	NotificationLevelError   = "error"   // 错误消息。
)

// Notification 是用户站内消息表。
type Notification struct {
	gorm.Model
	UserID     uint64     `gorm:"index;not null" json:"userId"`          // 消息所属用户 ID。
	Type       string     `gorm:"size:20;index;not null" json:"type"`    // 消息类型，例如 ORDER、TRADE、ASSET。
	Level      string     `gorm:"size:20;default:'info'" json:"level"`   // 消息等级，用于前端颜色区分。
	Title      string     `gorm:"size:100;not null" json:"title"`        // 消息标题。
	Content    string     `gorm:"size:1000;not null" json:"content"`     // 消息内容。
	BizType    string     `gorm:"size:50;index" json:"bizType"`          // 业务类型，例如 spot_trade、perpetual_trade。
	BizID      uint       `gorm:"index" json:"bizId"`                    // 业务主键 ID。
	Symbol     string     `gorm:"size:30;index" json:"symbol"`           // 关联交易对或合约。
	ReadStatus bool       `gorm:"default:false;index" json:"readStatus"` // 是否已读。
	ReadAt     *time.Time `json:"readAt"`                                // 阅读时间。
}
