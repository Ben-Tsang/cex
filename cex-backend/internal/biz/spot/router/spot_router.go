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
	userGroup := r.Group("/api/v1/user/spot")
	{
		userGroup.Use(middleware.Auth())

		// 交易对（普通用户可见）
		userGroup.GET("/pair/list", s.spotHandler.GetPairList)
		userGroup.GET("/pair/detail", s.spotHandler.GetPairDetail)

		// 行情
		userGroup.GET("/market/kline", s.spotHandler.GetKline)
		userGroup.GET("/market/ticker/24h", s.spotHandler.GetTicker24h)
		userGroup.GET("/market/depth", s.spotHandler.GetDepth)
		userGroup.GET("/market/trades", s.spotHandler.GetTrades)

		// 资产（直接用 UserBalance）
		userGroup.GET("/asset/balance", s.spotHandler.GetUserBalance)
	}
}
