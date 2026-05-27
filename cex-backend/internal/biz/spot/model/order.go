package model

import "gorm.io/gorm"

// ====================== 订单状态枚举 Status ======================
type OrderStatus int

const (
	OrderStatusWaiting   OrderStatus = iota // 0 待成交
	OrderStatusPartial                      // 1 部分成交
	OrderStatusCompleted                    // 2 完全成交
	OrderStatusCanceled                     // 3 已取消
)

// 👉 存储用（不要返回中文）
func (s OrderStatus) String() string {
	switch s {
	case OrderStatusWaiting:
		return "waiting"
	case OrderStatusPartial:
		return "partial"
	case OrderStatusCompleted:
		return "completed"
	case OrderStatusCanceled:
		return "canceled"
	default:
		return "unknown"
	}
}

// 👉 展示用（前端/日志）
func (s OrderStatus) Text() string {
	switch s {
	case OrderStatusWaiting:
		return "待成交"
	case OrderStatusPartial:
		return "部分成交"
	case OrderStatusCompleted:
		return "完全成交"
	case OrderStatusCanceled:
		return "已取消"
	default:
		return "未知状态"
	}
}

func (s OrderStatus) IsWaiting() bool   { return s == OrderStatusWaiting }
func (s OrderStatus) IsPartial() bool   { return s == OrderStatusPartial }
func (s OrderStatus) IsCompleted() bool { return s == OrderStatusCompleted }
func (s OrderStatus) IsCanceled() bool  { return s == OrderStatusCanceled }

// ====================== 订单方向 Side ======================
type OrderSide string

const (
	OrderSideBuy  OrderSide = "buy"
	OrderSideSell OrderSide = "sell"
)

// 👉 存储用
func (s OrderSide) String() string {
	return string(s)
}

// 👉 展示用
func (s OrderSide) Text() string {
	switch s {
	case OrderSideBuy:
		return "买入"
	case OrderSideSell:
		return "卖出"
	default:
		return "未知方向"
	}
}

func (s OrderSide) IsBuy() bool  { return s == OrderSideBuy }
func (s OrderSide) IsSell() bool { return s == OrderSideSell }

// ====================== 订单类型 Type ======================
type OrderType string

const (
	OrderTypeLimit  OrderType = "limit"
	OrderTypeMarket OrderType = "market"
)

// 👉 存储用
func (t OrderType) String() string {
	return string(t)
}

// 👉 展示用
func (t OrderType) Text() string {
	switch t {
	case OrderTypeLimit:
		return "限价单"
	case OrderTypeMarket:
		return "市价单"
	default:
		return "未知类型"
	}
}

func (t OrderType) IsLimit() bool  { return t == OrderTypeLimit }
func (t OrderType) IsMarket() bool { return t == OrderTypeMarket }

// ====================== 订单结构体 ======================
type Order struct {
	gorm.Model

	OrderNo string `gorm:"size:50;uniqueIndex;not null" json:"orderNo"`
	UserID  uint64 `gorm:"index;not null" json:"userId"`
	Symbol  string `gorm:"size:30;index;not null" json:"symbol"`

	Side OrderSide `gorm:"size:10;not null" json:"side"`
	Type OrderType `gorm:"size:20;not null" json:"type"`

	Price  float64 `gorm:"not null" json:"price"`
	Amount float64 `gorm:"not null" json:"amount"`
	Total  float64 `gorm:"not null" json:"total"`

	DealAmount float64 `gorm:"default:0" json:"dealAmount"`
	DealTotal  float64 `gorm:"default:0" json:"dealTotal"`
	Fee        float64 `gorm:"default:0" json:"fee"`

	Status OrderStatus `gorm:"default:0" json:"status"`

	FrozenSymbol string  `gorm:"size:30;default:''" json:"frozenSymbol"`
	FrozenAmount float64 `gorm:"default:0" json:"frozenAmount"`
}

// ====================== 辅助方法 ======================

// 是否可撤单
func (o *Order) IsOpen() bool {
	return o.Status == OrderStatusWaiting || o.Status == OrderStatusPartial
}

// 剩余数量
func (o *Order) RemainingAmount() float64 {
	return o.Amount - o.DealAmount
}

// 剩余冻结
func (o *Order) RemainingFrozenAmount() float64 {
	if o.Side == OrderSideBuy {
		remain := o.FrozenAmount - o.DealTotal
		if remain < 0 {
			return 0
		}
		return remain
	}

	remain := o.FrozenAmount - o.DealAmount
	if remain < 0 {
		return 0
	}
	return remain
}

// OrderCreateRequest 前端下单参数
type OrderCreateRequest struct {
	Symbol string    `json:"symbol" binding:"required"`
	Side   OrderSide `json:"side" binding:"required"`
	Type   OrderType `json:"type" binding:"required"`
	Price  float64   `json:"price"`
	Amount float64   `json:"amount" binding:"required"`
}
