package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type PerpetualBalanceFlowRoute struct {
	flowHandler *handler.PerpetualBalanceFlowHandler
}

func NewPerpetualBalanceFlowRoute(flowHandler *handler.PerpetualBalanceFlowHandler) *PerpetualBalanceFlowRoute {
	return &PerpetualBalanceFlowRoute{flowHandler: flowHandler}
}

func (r *PerpetualBalanceFlowRoute) Register(engine *gin.Engine) {
	userGroup := engine.Group("/api/v1/user/perpetual")
	{
		userGroup.Use(middleware.Auth())
		userGroup.GET("/balance-flow/list", r.flowHandler.List) // 查询当前用户永续合约资金流水。
	}
}
