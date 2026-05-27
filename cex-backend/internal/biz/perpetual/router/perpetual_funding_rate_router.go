package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

// PerpetualFundingRateRoute 注册永续合约资金费率路由。
type PerpetualFundingRateRoute struct {
	fundingRateHandler *handler.PerpetualFundingRateHandler
}

// NewPerpetualFundingRateRoute 创建永续合约资金费率路由。
func NewPerpetualFundingRateRoute(fundingRateHandler *handler.PerpetualFundingRateHandler) *PerpetualFundingRateRoute {
	return &PerpetualFundingRateRoute{fundingRateHandler: fundingRateHandler}
}

// Register 注册永续合约资金费率接口。
func (r *PerpetualFundingRateRoute) Register(engine *gin.Engine) {
	userGroup := engine.Group("/api/v1/user/perpetual")
	{
		userGroup.Use(middleware.Auth())
		userGroup.GET("/funding-rate/latest", r.fundingRateHandler.Latest) // 查询指定合约最近一条资金费率。
	}

	adminGroup := engine.Group("/api/v1/admin/perpetual")
	{
		adminGroup.Use(middleware.Admin())
		adminGroup.POST("/funding-rate/create", r.fundingRateHandler.Create)                // 创建资金费率记录。
		adminGroup.GET("/funding-rate/pending", r.fundingRateHandler.Pending)               // 查询到期但尚未结算的资金费率记录。
		adminGroup.POST("/funding-rate/settle-pending", r.fundingRateHandler.SettlePending) // 结算到期但尚未结算的资金费率记录。
	}
}
