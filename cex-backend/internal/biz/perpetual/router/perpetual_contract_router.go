package router

import (
	"cex_backend/internal/biz/perpetual/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type PerpetualContractRoute struct {
	contractHandler *handler.PerpetualContractHandler
}

func NewPerpetualContractRoute(contractHandler *handler.PerpetualContractHandler) *PerpetualContractRoute {
	return &PerpetualContractRoute{contractHandler: contractHandler}
}

func (r *PerpetualContractRoute) Register(engine *gin.Engine) {
	userGroup := engine.Group("/api/v1/user/perpetual")
	{
		userGroup.Use(middleware.Auth())
		userGroup.GET("/contract/list", r.contractHandler.List)     // 查询启用中的永续合约列表。
		userGroup.GET("/contract/detail", r.contractHandler.Detail) // 查询单个永续合约配置详情。
	}

	adminGroup := engine.Group("/api/v1/admin/perpetual")
	{
		adminGroup.Use(middleware.Admin())
		adminGroup.GET("/contract/list", r.contractHandler.AdminList) // 查询全部永续合约配置。
		adminGroup.POST("/contract/create", r.contractHandler.Create) // 创建永续合约配置。
		adminGroup.POST("/contract/update", r.contractHandler.Update) // 更新永续合约配置。
		adminGroup.POST("/contract/delete", r.contractHandler.Delete) // 删除永续合约配置。
	}
}
