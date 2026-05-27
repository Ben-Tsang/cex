package repo

import (
	"cex_backend/internal/biz/perpetual/model"

	"gorm.io/gorm"
)

// PerpetualBalanceFlowRepo 负责永续合约资金流水表的数据访问。
// 该表记录保证金冻结、释放、手续费、资金费、已实现盈亏等资金变化。
type PerpetualBalanceFlowRepo struct {
	db *gorm.DB
}

// NewPerpetualBalanceFlowRepo 创建永续合约资金流水仓库。
func NewPerpetualBalanceFlowRepo(db *gorm.DB) *PerpetualBalanceFlowRepo {
	return &PerpetualBalanceFlowRepo{db: db}
}

// DB 返回当前仓库使用的数据库连接。
func (r *PerpetualBalanceFlowRepo) DB() *gorm.DB {
	return r.db
}

// CreateTx 在事务中新增资金流水。
// 资金流水必须和账户余额变化在同一事务内提交，避免账实不一致。
func (r *PerpetualBalanceFlowRepo) CreateTx(tx *gorm.DB, flow *model.PerpetualBalanceFlow) error {
	return tx.Create(flow).Error
}

// ListByUser 查询用户资金流水并限制返回数量。
func (r *PerpetualBalanceFlowRepo) ListByUser(userID uint64, limit int) ([]model.PerpetualBalanceFlow, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	var list []model.PerpetualBalanceFlow
	err := r.db.Where("user_id = ?", userID).Order("id desc").Limit(limit).Find(&list).Error
	return list, err
}
