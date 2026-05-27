package router

import (
	"cex_backend/internal/biz/auth/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type AdminUserRoute struct {
	adminUserHandler *handler.AdminUserHandler
}

// NewAdminUserRoute 创建管理员账号管理路由。
func NewAdminUserRoute(adminUserHandler *handler.AdminUserHandler) *AdminUserRoute {
	return &AdminUserRoute{adminUserHandler: adminUserHandler}
}

// Register 注册管理员账号管理接口。
func (r *AdminUserRoute) Register(engine *gin.Engine) {
	adminGroup := engine.Group("/api/v1/admin/user/admin")
	{
		adminGroup.Use(middleware.SuperAdmin())
		adminGroup.GET("/list", r.adminUserHandler.List)      // 查询管理员账号列表。
		adminGroup.POST("/create", r.adminUserHandler.Create) // 创建管理员账号。
		adminGroup.POST("/delete", r.adminUserHandler.Delete) // 移除管理员权限。
	}
}
