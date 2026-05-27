package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

// PerpetualMarketRoute 注册永续合约公开行情路由。
type PerpetualMarketRoute struct {
	marketHandler *handler.PerpetualMarketHandler
}

// NewPerpetualMarketRoute 创建永续合约公开行情路由。
func NewPerpetualMarketRoute(marketHandler *handler.PerpetualMarketHandler) *PerpetualMarketRoute {
	return &PerpetualMarketRoute{marketHandler: marketHandler}
}

// Register 注册永续合约公开行情接口。
func (r *PerpetualMarketRoute) Register(engine *gin.Engine) {
	userGroup := engine.Group("/api/v1/user/perpetual")
	{
		userGroup.Use(middleware.Auth())
		userGroup.GET("/market/depth", r.marketHandler.Depth)   // 查询永续合约订单簿深度。
		userGroup.GET("/market/trades", r.marketHandler.Trades) // 查询永续合约公开最新成交。
		userGroup.GET("/market/price", r.marketHandler.Price)   // 查询永续合约最新价、指数价、标记价和资金费率估算。
		userGroup.GET("/market/kline", r.marketHandler.Kline)   // 查询永续合约 K 线。
	}
}
