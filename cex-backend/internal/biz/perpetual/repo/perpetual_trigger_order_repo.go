package repo

import (
	"cex_backend/internal/biz/perpetual/model"

	"gorm.io/gorm"
)

// PerpetualTriggerOrderRepo 负责永续合约止盈止损条件单表的数据访问。
// 条件单只保存触发规则，不进入撮合订单簿，触发后再生成真正的只减仓平仓委托。
type PerpetualTriggerOrderRepo struct {
	db *gorm.DB
}

// NewPerpetualTriggerOrderRepo 创建永续合约条件单仓库。
func NewPerpetualTriggerOrderRepo(db *gorm.DB) *PerpetualTriggerOrderRepo {
	return &PerpetualTriggerOrderRepo{db: db}
}

// DB 返回当前仓库使用的数据库连接，供需要事务组合的业务服务使用。
func (r *PerpetualTriggerOrderRepo) DB() *gorm.DB {
	return r.db
}

// CreateTx 在事务中新增一条条件单。
func (r *PerpetualTriggerOrderRepo) CreateTx(tx *gorm.DB, order *model.PerpetualTriggerOrder) error {
	return tx.Create(order).Error
}

// ListByUser 查询用户条件单列表，可按合约过滤。
func (r *PerpetualTriggerOrderRepo) ListByUser(userID uint64, symbol string, limit int) ([]model.PerpetualTriggerOrder, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	db := r.db.Where("user_id = ?", userID)
	if symbol != "" {
		db = db.Where("symbol = ?", symbol)
	}
	var list []model.PerpetualTriggerOrder
	err := db.Order("id desc").Limit(limit).Find(&list).Error
	return list, err
}

// ListWaitingBySymbol 查询某个合约等待触发的条件单。
func (r *PerpetualTriggerOrderRepo) ListWaitingBySymbol(symbol string) ([]model.PerpetualTriggerOrder, error) {
	var list []model.PerpetualTriggerOrder
	err := r.db.
		Where("symbol = ? AND status = ?", symbol, model.PerpetualTriggerStatusWaiting).
		Order("id asc").
		Find(&list).Error
	return list, err
}

// ListWaiting 查询全部等待触发的条件单，用于服务启动时恢复到内存触发中心。
func (r *PerpetualTriggerOrderRepo) ListWaiting() ([]model.PerpetualTriggerOrder, error) {
	var list []model.PerpetualTriggerOrder
	err := r.db.
		Where("status = ?", model.PerpetualTriggerStatusWaiting).
		Order("id asc").
		Find(&list).Error
	return list, err
}

// ClaimTriggeredTx 把等待中的条件单原子标记为已触发。
// 返回 true 表示本次成功抢占触发权，false 表示已经被其他协程触发或取消。
func (r *PerpetualTriggerOrderRepo) ClaimTriggeredTx(tx *gorm.DB, id uint, price float64) (bool, error) {
	result := tx.Model(&model.PerpetualTriggerOrder{}).
		Where("id = ? AND status = ?", id, model.PerpetualTriggerStatusWaiting).
		Updates(map[string]any{
			"status":          model.PerpetualTriggerStatusTriggered,
			"triggered_price": price,
			"triggered_at":    gorm.Expr("NOW()"),
		})
	return result.RowsAffected > 0, result.Error
}

// SetTriggerOrderIDTx 记录条件单触发后生成的平仓委托 ID。
func (r *PerpetualTriggerOrderRepo) SetTriggerOrderIDTx(tx *gorm.DB, id uint, triggerOrderID uint) error {
	return tx.Model(&model.PerpetualTriggerOrder{}).
		Where("id = ? AND status = ?", id, model.PerpetualTriggerStatusTriggered).
		Update("trigger_order_id", triggerOrderID).Error
}

// RestoreWaitingTx 在触发失败时把条件单恢复为等待触发。
func (r *PerpetualTriggerOrderRepo) RestoreWaitingTx(tx *gorm.DB, id uint) error {
	return tx.Model(&model.PerpetualTriggerOrder{}).
		Where("id = ? AND status = ? AND trigger_order_id = 0", id, model.PerpetualTriggerStatusTriggered).
		Updates(map[string]any{
			"status":          model.PerpetualTriggerStatusWaiting,
			"triggered_price": 0,
			"triggered_at":    nil,
		}).Error
}

// CancelBySourceOrderTx 取消某个开仓委托关联的等待触发条件单。
func (r *PerpetualTriggerOrderRepo) CancelBySourceOrderTx(tx *gorm.DB, sourceOrderID uint) error {
	return tx.Model(&model.PerpetualTriggerOrder{}).
		Where("source_order_id = ? AND status = ?", sourceOrderID, model.PerpetualTriggerStatusWaiting).
		Update("status", model.PerpetualTriggerStatusCanceled).Error
}

// CancelByPositionTx 取消某个仓位方向下仍在等待触发的条件单。
func (r *PerpetualTriggerOrderRepo) CancelByPositionTx(tx *gorm.DB, userID uint64, symbol string, side model.PerpetualPositionSide) error {
	return tx.Model(&model.PerpetualTriggerOrder{}).
		Where(
			"user_id = ? AND symbol = ? AND position_side = ? AND status = ?",
			userID,
			symbol,
			side,
			model.PerpetualTriggerStatusWaiting,
		).
		Update("status", model.PerpetualTriggerStatusCanceled).Error
}
