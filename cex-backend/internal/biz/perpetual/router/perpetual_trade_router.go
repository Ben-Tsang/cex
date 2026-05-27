package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type PerpetualTradeRoute struct {
	tradeHandler *handler.PerpetualTradeHandler
}

func NewPerpetualTradeRoute(tradeHandler *handler.PerpetualTradeHandler) *PerpetualTradeRoute {
	return &PerpetualTradeRoute{tradeHandler: tradeHandler}
}

func (r *PerpetualTradeRoute) Register(engine *gin.Engine) {
	userGroup := engine.Group("/api/v1/user/perpetual")
	{
		userGroup.Use(middleware.Auth())
		userGroup.GET("/trade/list", r.tradeHandler.List) // 查询当前用户永续合约成交记录。
	}
}
