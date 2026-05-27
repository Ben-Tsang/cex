package repo

import (
	"cex_backend/internal/biz/notification/model"
	"time"

	"gorm.io/gorm"
)

// ListQuery 是消息分页查询参数。
type ListQuery struct {
	Page       int  // 页码，从 1 开始。
	PageSize   int  // 每页数量。
	OnlyUnread bool // 是否只查询未读消息。
}

// PageResult 是消息分页查询结果。
type PageResult struct {
	List     []model.Notification `json:"list"`     // 当前页消息列表。
	Total    int64                `json:"total"`    // 符合条件的消息总数。
	Page     int                  `json:"page"`     // 当前页码。
	PageSize int                  `json:"pageSize"` // 每页数量。
}

// NotificationRepo 负责用户站内消息的数据访问。
type NotificationRepo struct {
	db *gorm.DB
}

// NewNotificationRepo 创建用户站内消息仓库。
func NewNotificationRepo(db *gorm.DB) *NotificationRepo {
	return &NotificationRepo{db: db}
}

// DB 返回底层数据库连接。
func (r *NotificationRepo) DB() *gorm.DB {
	return r.db
}

// Create 创建一条站内消息。
func (r *NotificationRepo) Create(item *model.Notification) error {
	return r.db.Create(item).Error
}

// CreateTx 在事务中创建一条站内消息。
func (r *NotificationRepo) CreateTx(tx *gorm.DB, item *model.Notification) error {
	return tx.Create(item).Error
}

// ListByUser 分页查询用户消息列表。
func (r *NotificationRepo) ListByUser(userID uint64, query ListQuery) (*PageResult, error) {
	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 30
	}

	db := r.db.Model(&model.Notification{}).Where("user_id = ?", userID)
	if query.OnlyUnread {
		db = db.Where("read_status = ?", false)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var list []model.Notification
	err := db.Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&list).Error

	return &PageResult{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, err
}

// CountUnread 统计用户未读消息数量。
func (r *NotificationRepo) CountUnread(userID uint64) (int64, error) {
	var count int64
	err := r.db.Model(&model.Notification{}).
		Where("user_id = ? AND read_status = ?", userID, false).
		Count(&count).Error
	return count, err
}

// MarkRead 把单条消息标记为已读。
func (r *NotificationRepo) MarkRead(userID uint64, id uint) error {
	now := time.Now()
	return r.db.Model(&model.Notification{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(map[string]any{"read_status": true, "read_at": &now}).Error
}

// MarkAllRead 把用户全部消息标记为已读。
func (r *NotificationRepo) MarkAllRead(userID uint64) error {
	now := time.Now()
	return r.db.Model(&model.Notification{}).
		Where("user_id = ? AND read_status = ?", userID, false).
		Updates(map[string]any{"read_status": true, "read_at": &now}).Error
}
