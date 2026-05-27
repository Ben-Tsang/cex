package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type PerpetualOrderRoute struct {
	orderHandler *handler.PerpetualOrderHandler
}

// NewPerpetualOrderRoute 创建永续合约委托路由。
func NewPerpetualOrderRoute(orderHandler *handler.PerpetualOrderHandler) *PerpetualOrderRoute {
	return &PerpetualOrderRoute{orderHandler: orderHandler}
}

// Register 注册永续合约委托接口。
func (r *PerpetualOrderRoute) Register(engine *gin.Engine) {
	userGroup := engine.Group("/api/v1/user/perpetual")
	{
		userGroup.Use(middleware.Auth())
		userGroup.POST("/order/create", r.orderHandler.Create)     // 创建永续合约委托。
		userGroup.POST("/order/risk", r.orderHandler.Risk)         // 预估下单保证金、强平价和风险等级。
		userGroup.GET("/order/open", r.orderHandler.Open)          // 查询当前委托。
		userGroup.GET("/order/history", r.orderHandler.History)    // 查询历史委托。
		userGroup.POST("/order/:id/cancel", r.orderHandler.Cancel) // 撤销当前委托并释放剩余冻结保证金。
	}
}
