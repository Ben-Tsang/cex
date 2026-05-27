package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

// PerpetualInsuranceFundRoute 注册永续合约保险基金路由。
type PerpetualInsuranceFundRoute struct {
	insuranceFundHandler *handler.PerpetualInsuranceFundHandler
}

// NewPerpetualInsuranceFundRoute 创建永续合约保险基金路由。
func NewPerpetualInsuranceFundRoute(insuranceFundHandler *handler.PerpetualInsuranceFundHandler) *PerpetualInsuranceFundRoute {
	return &PerpetualInsuranceFundRoute{insuranceFundHandler: insuranceFundHandler}
}

// Register 注册永续合约保险基金接口。
func (r *PerpetualInsuranceFundRoute) Register(engine *gin.Engine) {
	adminGroup := engine.Group("/api/v1/admin/perpetual")
	{
		adminGroup.Use(middleware.Admin())
		adminGroup.GET("/insurance-fund/detail", r.insuranceFundHandler.Detail)  // 查询保险基金余额。
		adminGroup.GET("/insurance-fund/flows", r.insuranceFundHandler.Flows)    // 查询保险基金流水。
		adminGroup.POST("/insurance-fund/inject", r.insuranceFundHandler.Inject) // 后台手动注资保险基金。
	}
}
