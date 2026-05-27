package repo

import (
	"cex_backend/internal/biz/perpetual/model"
	"time"

	"gorm.io/gorm"
)

// PerpetualLiquidationEventRepo 负责永续合约强平事件表的数据访问。
type PerpetualLiquidationEventRepo struct {
	db *gorm.DB
}

// NewPerpetualLiquidationEventRepo 创建永续合约强平事件仓库。
func NewPerpetualLiquidationEventRepo(db *gorm.DB) *PerpetualLiquidationEventRepo {
	return &PerpetualLiquidationEventRepo{db: db}
}

// DB 返回底层数据库连接，供聚合查询使用。
func (r *PerpetualLiquidationEventRepo) DB() *gorm.DB {
	return r.db
}

// Create 创建一条强平事件。
func (r *PerpetualLiquidationEventRepo) Create(event *model.PerpetualLiquidationEvent) error {
	return r.db.Create(event).Error
}

// ListRecent 查询最近的强平事件。
func (r *PerpetualLiquidationEventRepo) ListRecent(limit int) ([]model.PerpetualLiquidationEvent, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var list []model.PerpetualLiquidationEvent
	err := r.db.Order("triggered_at desc, id desc").Limit(limit).Find(&list).Error
	return list, err
}

// CountSince 统计指定时间之后的强平事件数量。
func (r *PerpetualLiquidationEventRepo) CountSince(start time.Time) (int64, error) {
	var count int64
	err := r.db.Model(&model.PerpetualLiquidationEvent{}).
		Where("triggered_at >= ?", start).
		Count(&count).Error
	return count, err
}
