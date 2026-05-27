package model

import "time"

// BookSide 表示撮合引擎里的订单簿方向。
// 它只表示买盘或卖盘，不表达现货买币、合约开多、合约开空等业务意图。
type BookSide string

const (
	BookSideBuy  BookSide = "buy"  // 买盘方向，只表示订单簿里的买入委托。
	BookSideSell BookSide = "sell" // 卖盘方向，只表示订单簿里的卖出委托。
)

// OrderStatus 表示撮合引擎内部订单状态。
type OrderStatus = int

const (
	OrderStatusWaiting   OrderStatus = iota // 等待成交，订单仍在订单簿中。
	OrderStatusPartial                      // 部分成交，剩余数量仍可继续撮合或撤单。
	OrderStatusCompleted                    // 完全成交，订单已离开订单簿。
	OrderStatusCanceled                     // 已撤销，订单已离开订单簿。
)

// Order 是撮合引擎使用的标准委托结构。
// 它只保留撮合必需字段，不包含现货资产或合约仓位等业务语义。
type Order struct {
	ID         uint        // 数据库订单 ID。
	OrderNo    string      // 业务订单号。
	UserID     uint64      // 下单用户 ID。
	Symbol     string      // 交易对或合约名称。
	Side       BookSide    // 订单簿方向，只能是买盘或卖盘。
	Type       string      // 委托类型，例如 limit。
	Price      float64     // 委托价格。
	Amount     float64     // 委托总数量。
	Total      float64     // 委托名义金额。
	DealAmount float64     // 已成交数量。
	DealTotal  float64     // 已成交金额。
	Fee        float64     // 已产生手续费。
	Status     OrderStatus // 撮合状态。
	CreatedAt  time.Time   // 创建时间，用于同价位时间优先排序。
}
