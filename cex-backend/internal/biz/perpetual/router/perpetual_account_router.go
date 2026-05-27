package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type PerpetualAccountRoute struct {
	accountHandler *handler.PerpetualAccountHandler
}

func NewPerpetualAccountRoute(accountHandler *handler.PerpetualAccountHandler) *PerpetualAccountRoute {
	return &PerpetualAccountRoute{accountHandler: accountHandler}
}

func (r *PerpetualAccountRoute) Register(engine *gin.Engine) {
	userGroup := engine.Group("/api/v1/user/perpetual")
	{
		userGroup.Use(middleware.Auth())
		userGroup.GET("/account/detail", r.accountHandler.Detail)             // 查询当前用户永续合约账户。
		userGroup.POST("/account/transfer-in", r.accountHandler.TransferIn)   // 从现货账户划入合约保证金。
		userGroup.POST("/account/transfer-out", r.accountHandler.TransferOut) // 从合约账户划出现货账户。
	}
}
