package repo

import (
	"cex_backend/internal/biz/perpetual/model"

	"gorm.io/gorm"
)

// PerpetualOrderRepo 负责永续合约委托表的数据访问。
// 该表记录用户开仓、平仓、限价、市价、止盈止损等委托的生命周期。
type PerpetualOrderRepo struct {
	db *gorm.DB
}

// NewPerpetualOrderRepo 创建永续合约委托仓库。
func NewPerpetualOrderRepo(db *gorm.DB) *PerpetualOrderRepo {
	return &PerpetualOrderRepo{db: db}
}

// DB 返回当前仓库使用的数据库连接，供需要事务组合的业务服务使用。
func (r *PerpetualOrderRepo) DB() *gorm.DB {
	return r.db
}

// Create 新增一条永续合约委托。
func (r *PerpetualOrderRepo) Create(order *model.PerpetualOrder) error {
	return r.db.Create(order).Error
}

// GetByIDAndUserID 根据委托 ID 和用户 ID 查询委托，避免用户访问他人订单。
func (r *PerpetualOrderRepo) GetByIDAndUserID(id uint, userID uint64) (*model.PerpetualOrder, error) {
	var order model.PerpetualOrder
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&order).Error
	return &order, err
}

// OpenOrders 查询当前委托。
// 当前委托只包含等待成交和部分成交的订单。
func (r *PerpetualOrderRepo) OpenOrders(userID uint64, symbol string) ([]model.PerpetualOrder, error) {
	// 兼容早期 iota 常量误算产生的 8、9 状态，避免历史测试数据在修复后突然查不到。
	db := r.db.Where("user_id = ? AND status IN ?", userID, []model.PerpetualOrderStatus{
		model.PerpetualOrderStatusWaiting,
		model.PerpetualOrderStatusPartial,
		model.PerpetualOrderStatus(8),
		model.PerpetualOrderStatus(9),
	})
	if symbol != "" {
		db = db.Where("symbol = ?", symbol)
	}
	var list []model.PerpetualOrder
	err := db.Order("id desc").Find(&list).Error
	return list, err
}

// HistoryOrders 查询历史委托。
// 历史委托只包含完全成交和已撤销的订单。
func (r *PerpetualOrderRepo) HistoryOrders(userID uint64, symbol string) ([]model.PerpetualOrder, error) {
	// 兼容早期 iota 常量误算产生的 10、11 状态，后续新订单会固定使用 2、3。
	db := r.db.Where("user_id = ? AND status IN ?", userID, []model.PerpetualOrderStatus{
		model.PerpetualOrderStatusCompleted,
		model.PerpetualOrderStatusCanceled,
		model.PerpetualOrderStatus(10),
		model.PerpetualOrderStatus(11),
	})
	if symbol != "" {
		db = db.Where("symbol = ?", symbol)
	}
	var list []model.PerpetualOrder
	err := db.Order("id desc").Find(&list).Error
	return list, err
}

// Update 保存委托状态、成交数量、手续费等变化。
func (r *PerpetualOrderRepo) Update(order *model.PerpetualOrder) error {
	return r.db.Save(order).Error
}
