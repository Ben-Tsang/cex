package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

// PerpetualLiquidationEventRoute 注册永续合约强平事件路由。
type PerpetualLiquidationEventRoute struct {
	liquidationEventHandler *handler.PerpetualLiquidationEventHandler
}

// NewPerpetualLiquidationEventRoute 创建永续合约强平事件路由。
func NewPerpetualLiquidationEventRoute(liquidationEventHandler *handler.PerpetualLiquidationEventHandler) *PerpetualLiquidationEventRoute {
	return &PerpetualLiquidationEventRoute{liquidationEventHandler: liquidationEventHandler}
}

// Register 注册永续合约强平事件接口。
func (r *PerpetualLiquidationEventRoute) Register(engine *gin.Engine) {
	adminGroup := engine.Group("/api/v1/admin/perpetual")
	{
		adminGroup.Use(middleware.Admin())
		adminGroup.GET("/liquidation-events", r.liquidationEventHandler.List) // 查询最近强平事件。
	}
}
