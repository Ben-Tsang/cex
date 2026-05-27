package repo

import (
	"cex_backend/internal/biz/perpetual/model"
	"time"

	"gorm.io/gorm"
)

// PerpetualFundingRateRepo 负责永续合约资金费率表的数据访问。
// 该表记录每个合约在各结算周期的资金费率、标记价格、指数价格和结算状态。
type PerpetualFundingRateRepo struct {
	db *gorm.DB
}

// NewPerpetualFundingRateRepo 创建永续合约资金费率仓库。
func NewPerpetualFundingRateRepo(db *gorm.DB) *PerpetualFundingRateRepo {
	return &PerpetualFundingRateRepo{db: db}
}

// DB 返回数据库连接，供需要事务组合的服务使用。
func (r *PerpetualFundingRateRepo) DB() *gorm.DB {
	return r.db
}

// Create 新增一条资金费率记录。
func (r *PerpetualFundingRateRepo) Create(rate *model.PerpetualFundingRate) error {
	return r.db.Create(rate).Error
}

// Latest 查询指定合约最近一条资金费率记录。
func (r *PerpetualFundingRateRepo) Latest(symbol string) (*model.PerpetualFundingRate, error) {
	var rate model.PerpetualFundingRate
	err := r.db.Where("symbol = ?", symbol).Order("settle_time desc, id desc").First(&rate).Error
	return &rate, err
}

// ListPending 查询已经到结算时间但尚未结算的资金费率记录。
func (r *PerpetualFundingRateRepo) ListPending(now time.Time) ([]model.PerpetualFundingRate, error) {
	var list []model.PerpetualFundingRate
	err := r.db.
		Where("settled = ? AND settle_time <= ?", false, now).
		Order("settle_time asc, id asc").
		Find(&list).Error
	return list, err
}

// MarkSettledTx 在事务中标记资金费率记录已结算。
func (r *PerpetualFundingRateRepo) MarkSettledTx(tx *gorm.DB, id uint) error {
	return tx.Model(&model.PerpetualFundingRate{}).
		Where("id = ? AND settled = ?", id, false).
		Update("settled", true).Error
}
