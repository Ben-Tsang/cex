package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type PerpetualPositionRoute struct {
	positionHandler *handler.PerpetualPositionHandler
}

func NewPerpetualPositionRoute(positionHandler *handler.PerpetualPositionHandler) *PerpetualPositionRoute {
	return &PerpetualPositionRoute{positionHandler: positionHandler}
}

func (r *PerpetualPositionRoute) Register(engine *gin.Engine) {
	userGroup := engine.Group("/api/v1/user/perpetual")
	{
		userGroup.Use(middleware.Auth())
		userGroup.GET("/position/list", r.positionHandler.List)     // 查询当前用户持仓列表。
		userGroup.GET("/position/detail", r.positionHandler.Detail) // 查询当前用户某个交易对和方向的持仓详情。
		userGroup.POST("/position/close", r.positionHandler.Close)  // 市价部分平仓或全部平仓。
	}
}
