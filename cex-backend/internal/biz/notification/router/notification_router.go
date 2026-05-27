package router

import (
	"cex_backend/internal/biz/notification/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

// NotificationRoute 注册用户消息中心路由。
type NotificationRoute struct {
	notificationHandler *handler.NotificationHandler
}

// NewNotificationRoute 创建用户消息中心路由。
func NewNotificationRoute(notificationHandler *handler.NotificationHandler) *NotificationRoute {
	return &NotificationRoute{notificationHandler: notificationHandler}
}

// Register 注册消息中心接口。
func (r *NotificationRoute) Register(engine *gin.Engine) {
	userGroup := engine.Group("/api/v1/user/notification")
	{
		userGroup.Use(middleware.Auth())
		userGroup.GET("/list", r.notificationHandler.List)             // 查询消息列表，支持分页和未读筛选。
		userGroup.GET("/unread", r.notificationHandler.Unread)         // 查询未读数量。
		userGroup.POST("/:id/read", r.notificationHandler.MarkRead)    // 标记单条消息已读。
		userGroup.POST("/read-all", r.notificationHandler.MarkAllRead) // 标记全部消息已读。
	}
}
