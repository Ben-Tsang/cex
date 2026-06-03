package router

import (
	"cex_backend/internal/biz/spot/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type SpotRoute struct {
	spotHandler *handler.SpotHandler
}

func NewSpotRoute(spotHandler *handler.SpotHandler) *SpotRoute {
	return &SpotRoute{spotHandler: spotHandler}
}

func (s *SpotRoute) Register(r *gin.Engine) {
	publicGroup := r.Group("/api/v1/user/spot")
	{
		// 交易对：未登录也可以查看现货交易对列表和详情。
		publicGroup.GET("/pair/list", s.spotHandler.GetPairList)
		publicGroup.GET("/pair/detail", s.spotHandler.GetPairDetail)

		// 行情：未登录也可以查看 K 线、ticker、订单簿和最新成交。
		publicGroup.GET("/market/kline", s.spotHandler.GetKline)
		publicGroup.GET("/market/ticker/24h", s.spotHandler.GetTicker24h)
		publicGroup.GET("/market/depth", s.spotHandler.GetDepth)
		publicGroup.GET("/market/trades", s.spotHandler.GetTrades)
	}

	userGroup := r.Group("/api/v1/user/spot")
	{
		userGroup.Use(middleware.Auth())

		// 资产：必须登录后才能查看当前用户余额。
		userGroup.GET("/asset/balance", s.spotHandler.GetUserBalance)
	}
}
