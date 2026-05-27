package spot

import (
	"cex_backend/internal/biz/spot/model"
	"cex_backend/internal/engine/convert"
	"log"

	"gorm.io/gorm"
)

func LoadOpenOrdersToOrderBook(db *gorm.DB) {
	LoadOpenOrders(DefaultEngine, db)
}

func LoadOpenOrders(engine *SpotMatchingEngine, db *gorm.DB) {
	if engine == nil || db == nil {
		return
	}
	var openOrders []*model.Order
	err := db.Where("status IN (?,?)", model.OrderStatusWaiting, model.OrderStatusPartial).Find(&openOrders).Error
	if err != nil {
		log.Println("load open spot orders failed:", err)
		return
	}
	for _, order := range openOrders {
		engine.GetOrderBook(order.Symbol).AddOrder(convert.ToEngineOrder(order))
	}
}
