package perpetual

import (
	"cex_backend/internal/biz/perpetual/model"
	engineModel "cex_backend/internal/engine/model"
	"log"

	"gorm.io/gorm"
)

// LoadOpenOrdersToOrderBook 把数据库里的永续当前委托恢复到内存订单簿。
// 服务重启后需要恢复未完成限价单，否则页面订单簿和真实撮合状态会丢失。
func LoadOpenOrdersToOrderBook(db *gorm.DB) {
	LoadOpenOrders(DefaultEngine, db)
}

// LoadOpenOrders 把永续当前委托加载到指定撮合引擎。
func LoadOpenOrders(engine *PerpetualMatchingEngine, db *gorm.DB) {
	if engine == nil || db == nil {
		return
	}
	var openOrders []*model.PerpetualOrder
	err := db.Where("status IN ?", []model.PerpetualOrderStatus{
		model.PerpetualOrderStatusWaiting,
		model.PerpetualOrderStatusPartial,
		model.PerpetualOrderStatus(8),
		model.PerpetualOrderStatus(9),
	}).Find(&openOrders).Error
	if err != nil {
		log.Println("load open perpetual orders failed:", err)
		return
	}
	for _, order := range openOrders {
		if order.Type != model.PerpetualOrderTypeLimit || order.RemainingAmount() <= 0 {
			continue
		}
		engine.GetOrderBook(order.Symbol).AddOrder(&engineModel.Order{
			ID:         order.ID,
			OrderNo:    order.OrderNo,
			UserID:     order.UserID,
			Symbol:     order.Symbol,
			Side:       engineModel.BookSide(order.Side),
			Type:       string(order.Type),
			Price:      order.Price,
			Amount:     order.Amount,
			Total:      order.Notional,
			DealAmount: order.DealAmount,
			DealTotal:  order.DealValue,
			Fee:        order.Fee,
			Status:     int(order.Status),
			CreatedAt:  order.CreatedAt,
		})
	}
}
