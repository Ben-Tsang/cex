package router

import (
	"cex_backend/internal/biz/asset/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type RechargeRoute struct {
	rechargeHandler *handler.RechargeHandler
}

func NewRechargeRoute(rechargeHandler *handler.RechargeHandler) *RechargeRoute {
	return &RechargeRoute{rechargeHandler: rechargeHandler}
}

func (rr *RechargeRoute) Register(r *gin.Engine) {
	g := r.Group("/api/v1/user/recharge")
	{
		g.Use(middleware.Auth())
		g.POST("/manual", rr.rechargeHandler.ManualRecharge) // 测试充值，写入现货余额和充值流水。
		g.GET("/list", rr.rechargeHandler.List)              // 查询当前用户最近充值记录。
	}
}
