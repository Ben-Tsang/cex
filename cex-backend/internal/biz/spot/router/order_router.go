package router

import (
	"cex_backend/internal/biz/spot/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type OrderRoute struct {
	orderHandler *handler.OrderHandler
}

func NewOrderRoute(orderHandler *handler.OrderHandler) *OrderRoute {
	return &OrderRoute{orderHandler: orderHandler}
}

func (o *OrderRoute) Register(r *gin.Engine) {
	// 新版现货订单接口：显式挂在 spot 业务域下，和 user/perpetual/order 保持同一层级风格。
	o.registerUserOrderGroup(r.Group("/api/v1/user/spot/order"))

	// 旧版现货订单接口：暂时保留兼容，避免影响已经接入的客户端。
	o.registerUserOrderGroup(r.Group("/api/v1/user/order"))
}

func (o *OrderRoute) registerUserOrderGroup(g *gin.RouterGroup) {
	{
		g.Use(middleware.Auth())
		g.POST("/create", o.orderHandler.Create)  // 创建现货委托。
		g.POST("/cancel", o.orderHandler.Cancel)  // 撤销现货委托。
		g.GET("/open", o.orderHandler.Open)       // 查询当前现货委托。
		g.GET("/history", o.orderHandler.History) // 查询历史现货委托。
		g.GET("/list", o.orderHandler.List)       // 查询当前用户全部现货订单。
		g.GET("/trades", o.orderHandler.Trades)   // 查询现货订单成交明细。
	}
}
