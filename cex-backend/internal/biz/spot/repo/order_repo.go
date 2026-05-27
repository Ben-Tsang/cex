package repo

import (
	"cex_backend/internal/biz/spot/model"

	"gorm.io/gorm"
)

type OrderRepo struct {
	db *gorm.DB
}

func NewOrderRepo(db *gorm.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

func (r *OrderRepo) DB() *gorm.DB {
	return r.db
}

// Create 创建订单
func (r *OrderRepo) Create(order *model.Order) error {
	return r.db.Create(order).Error
}

// GetById 根据ID查询
func (r *OrderRepo) GetById(id uint) (*model.Order, error) {
	var order model.Order
	err := r.db.First(&order, id).Error
	return &order, err
}

// GetByOrderNo 根据订单号查询
func (r *OrderRepo) GetByOrderNo(orderNo string) (*model.Order, error) {
	var order model.Order
	err := r.db.Where("order_no = ?", orderNo).First(&order).Error
	return &order, err
}

// GetByIdAndUserId 根据ID和用户ID查询
func (r *OrderRepo) GetByIdAndUserId(id uint, userId uint64) (*model.Order, error) {
	var order model.Order
	err := r.db.Where("id = ? AND user_id = ?", id, userId).First(&order).Error
	return &order, err
}

// Update 更新整张订单记录
func (r *OrderRepo) Update(order *model.Order) error {
	return r.db.Save(order).Error
}

// UpdateStatus 更新状态
func (r *OrderRepo) UpdateStatus(id uint, status model.OrderStatus) error {
	return r.db.Model(&model.Order{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// UpdateMatchResult 更新撮合结果（更稳，避免 Save 全量覆盖时误伤）
func (r *OrderRepo) UpdateMatchResult(order *model.Order) error {
	return r.db.Model(&model.Order{}).
		Where("id = ?", order.ID).
		Updates(map[string]interface{}{
			"deal_amount":   order.DealAmount,
			"deal_total":    order.DealTotal,
			"fee":           order.Fee,
			"status":        order.Status,
			"frozen_symbol": order.FrozenSymbol,
			"frozen_amount": order.FrozenAmount,
		}).Error
}

// UpdateCancelStatus 撤单后更新状态
func (r *OrderRepo) UpdateCancelStatus(order *model.Order) error {
	return r.db.Model(&model.Order{}).
		Where("id = ?", order.ID).
		Updates(map[string]interface{}{
			"status":        order.Status,
			"deal_amount":   order.DealAmount,
			"deal_total":    order.DealTotal,
			"frozen_symbol": order.FrozenSymbol,
			"frozen_amount": order.FrozenAmount,
		}).Error
}

// BatchUpdate 批量更新订单
func (r *OrderRepo) BatchUpdate(list []*model.Order) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, order := range list {
			if err := tx.Save(order).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ListByUser 用户所有订单
func (r *OrderRepo) ListByUser(userId uint64) ([]model.Order, error) {
	var list []model.Order
	err := r.db.Where("user_id = ?", userId).
		Order("id desc").
		Find(&list).Error
	return list, err
}

// OpenOrders 待成交 + 部分成交
func (r *OrderRepo) OpenOrders(userId uint64, symbol string) ([]model.Order, error) {
	db := r.db.Where("user_id = ? AND status IN ?", userId, []model.OrderStatus{
		model.OrderStatusWaiting,
		model.OrderStatusPartial,
	})
	if symbol != "" {
		db = db.Where("symbol = ?", symbol)
	}
	var list []model.Order
	err := db.Order("id desc").Find(&list).Error
	return list, err
}

// HistoryOrders 已成交 + 已取消
func (r *OrderRepo) HistoryOrders(userId uint64, symbol string) ([]model.Order, error) {
	db := r.db.Where("user_id = ? AND status IN ?", userId, []model.OrderStatus{
		model.OrderStatusCompleted,
		model.OrderStatusCanceled,
	})
	if symbol != "" {
		db = db.Where("symbol = ?", symbol)
	}
	var list []model.Order
	err := db.Order("id desc").Find(&list).Error
	return list, err
}

// DeleteById 根据ID删除（一般调试或测试用，正式业务慎用）
func (r *OrderRepo) DeleteById(id uint) error {
	return r.db.Delete(&model.Order{}, id).Error
}
