package handler

import (
	notificationRepo "cex_backend/internal/biz/notification/repo"
	"cex_backend/internal/biz/notification/service"
	"cex_backend/internal/support/web/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

// NotificationHandler 处理用户消息中心请求。
type NotificationHandler struct {
	notificationService *service.NotificationService
}

// NewNotificationHandler 创建消息中心处理器。
func NewNotificationHandler(notificationService *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notificationService: notificationService}
}

// List 查询当前用户消息列表。
func (h *NotificationHandler) List(c *gin.Context) {
	userID := c.GetUint64("userId")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", c.DefaultQuery("limit", "30")))
	onlyUnread := c.Query("unread") == "1" || c.Query("unread") == "true"

	result, err := h.notificationService.List(userID, notificationRepo.ListQuery{
		Page:       page,
		PageSize:   pageSize,
		OnlyUnread: onlyUnread,
	})
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", result)
}

// Unread 查询当前用户未读消息数量。
func (h *NotificationHandler) Unread(c *gin.Context) {
	userID := c.GetUint64("userId")
	count, err := h.notificationService.CountUnread(userID)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", gin.H{"unread": count})
}

// MarkRead 标记单条消息已读。
func (h *NotificationHandler) MarkRead(c *gin.Context) {
	userID := c.GetUint64("userId")
	id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if id64 == 0 {
		response.Fail(c, 400, "message id required")
		return
	}
	if err := h.notificationService.MarkRead(userID, uint(id64)); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", nil)
}

// MarkAllRead 标记全部消息已读。
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	userID := c.GetUint64("userId")
	if err := h.notificationService.MarkAllRead(userID); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", nil)
}
