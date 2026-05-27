package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

// PerpetualRiskEventRoute 注册永续合约风控中心路由。
type PerpetualRiskEventRoute struct {
	riskEventHandler *handler.PerpetualRiskEventHandler
}

// NewPerpetualRiskEventRoute 创建永续合约风控中心路由。
func NewPerpetualRiskEventRoute(riskEventHandler *handler.PerpetualRiskEventHandler) *PerpetualRiskEventRoute {
	return &PerpetualRiskEventRoute{riskEventHandler: riskEventHandler}
}

// Register 注册永续合约风控中心接口。
func (r *PerpetualRiskEventRoute) Register(engine *gin.Engine) {
	adminGroup := engine.Group("/api/v1/admin/perpetual")
	{
		adminGroup.Use(middleware.Admin())
		adminGroup.GET("/risk/dashboard", r.riskEventHandler.Dashboard) // 查询永续合约风控中心看板。
	}
}
