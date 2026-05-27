package service

import (
	"cex_backend/internal/biz/notification/model"
	"cex_backend/internal/biz/notification/repo"
	wsCore "cex_backend/internal/support/websocket/core"
	"encoding/json"
)

// CreateNotificationRequest 是创建站内消息的业务参数。
type CreateNotificationRequest struct {
	UserID  uint64
	Type    string
	Level   string
	Title   string
	Content string
	BizType string
	BizID   uint
	Symbol  string
}

// NotificationService 负责站内消息创建、查询和状态管理。
type NotificationService struct {
	repo      *repo.NotificationRepo
	wsManager *wsCore.Manager
}

// NewNotificationService 创建站内消息服务。
func NewNotificationService(repo *repo.NotificationRepo, wsManager *wsCore.Manager) *NotificationService {
	return &NotificationService{repo: repo, wsManager: wsManager}
}

// Create 创建消息并推送给用户。
func (s *NotificationService) Create(req CreateNotificationRequest) (*model.Notification, error) {
	if req.UserID == 0 || req.Title == "" || req.Content == "" {
		return nil, nil
	}
	item := buildNotification(req)
	if err := s.repo.Create(item); err != nil {
		return nil, err
	}
	s.push(item)
	return item, nil
}

// List 分页查询用户消息列表。
func (s *NotificationService) List(userID uint64, query repo.ListQuery) (*repo.PageResult, error) {
	return s.repo.ListByUser(userID, query)
}

// CountUnread 查询用户未读消息数量。
func (s *NotificationService) CountUnread(userID uint64) (int64, error) {
	return s.repo.CountUnread(userID)
}

// MarkRead 标记单条消息已读。
func (s *NotificationService) MarkRead(userID uint64, id uint) error {
	return s.repo.MarkRead(userID, id)
}

// MarkAllRead 标记全部消息已读。
func (s *NotificationService) MarkAllRead(userID uint64) error {
	return s.repo.MarkAllRead(userID)
}

// buildNotification 按默认值组装消息模型。
func buildNotification(req CreateNotificationRequest) *model.Notification {
	level := req.Level
	if level == "" {
		level = model.NotificationLevelInfo
	}
	msgType := req.Type
	if msgType == "" {
		msgType = model.NotificationTypeSystem
	}
	return &model.Notification{
		UserID:  req.UserID,
		Type:    msgType,
		Level:   level,
		Title:   req.Title,
		Content: req.Content,
		BizType: req.BizType,
		BizID:   req.BizID,
		Symbol:  req.Symbol,
	}
}

// push 通过私有 WebSocket 推送消息和未读数量。
func (s *NotificationService) push(item *model.Notification) {
	if s.wsManager == nil || item == nil || item.UserID == 0 {
		return
	}
	unread, _ := s.CountUnread(item.UserID)
	payload, err := json.Marshal(map[string]any{
		"event": "notification",
		"data": map[string]any{
			"message": item,
			"unread":  unread,
		},
	})
	if err == nil {
		s.wsManager.PushToUser(item.UserID, payload)
	}
}
