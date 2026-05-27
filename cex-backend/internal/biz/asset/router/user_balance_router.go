package router

import (
	"cex_backend/internal/biz/asset/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type UserBalanceRoute struct {
	balanceHandler *handler.UserBalanceHandler
}

func NewUserBalanceRoute(h *handler.UserBalanceHandler) *UserBalanceRoute {
	return &UserBalanceRoute{balanceHandler: h}
}

func (ub *UserBalanceRoute) Register(r *gin.Engine) {
	g := r.Group("/api/v1/user/balance")
	{
		g.Use(middleware.Auth())
		g.GET("/list", ub.balanceHandler.List)
	}
}
