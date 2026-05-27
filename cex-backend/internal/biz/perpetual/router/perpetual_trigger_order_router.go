package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

// PerpetualTriggerOrderRoute 注册永续合约止盈止损条件单路由。
type PerpetualTriggerOrderRoute struct {
	triggerHandler *handler.PerpetualTriggerOrderHandler
}

// NewPerpetualTriggerOrderRoute 创建永续合约条件单路由。
func NewPerpetualTriggerOrderRoute(triggerHandler *handler.PerpetualTriggerOrderHandler) *PerpetualTriggerOrderRoute {
	return &PerpetualTriggerOrderRoute{triggerHandler: triggerHandler}
}

// Register 注册永续合约条件单接口。
func (r *PerpetualTriggerOrderRoute) Register(engine *gin.Engine) {
	userGroup := engine.Group("/api/v1/user/perpetual")
	{
		userGroup.Use(middleware.Auth())
		userGroup.GET("/trigger-order/list", r.triggerHandler.List) // 查询当前用户止盈止损条件单列表。
	}
}
