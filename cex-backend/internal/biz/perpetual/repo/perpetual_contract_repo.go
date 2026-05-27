package repo

import (
	"cex_backend/internal/biz/perpetual/model"
	"context"

	"gorm.io/gorm"
)

// PerpetualContractRepo 负责永续合约配置表的数据访问。
// 该表描述一个可交易的永续合约，例如 BTCUSDT 的精度、最小下单量、最大杠杆和手续费配置。
type PerpetualContractRepo struct {
	db *gorm.DB
}

// NewPerpetualContractRepo 创建永续合约配置仓库。
func NewPerpetualContractRepo(db *gorm.DB) *PerpetualContractRepo {
	return &PerpetualContractRepo{db: db}
}

// DB 返回当前仓库使用的数据库连接，供需要事务组合的业务服务使用。
func (r *PerpetualContractRepo) DB() *gorm.DB {
	return r.db
}

// Create 新增一个永续合约配置。
func (r *PerpetualContractRepo) Create(contract *model.PerpetualContract) error {
	return r.db.Create(contract).Error
}

// Restore 恢复已软删除的永续合约配置，并用本次提交的新配置覆盖旧配置。
func (r *PerpetualContractRepo) Restore(contract *model.PerpetualContract) error {
	return r.db.Unscoped().
		Model(&model.PerpetualContract{}).
		Where("id = ?", contract.ID).
		Updates(map[string]any{
			"symbol":                  contract.Symbol,
			"name":                    contract.Name,
			"base_coin":               contract.BaseCoin,
			"quote_coin":              contract.QuoteCoin,
			"settle_coin":             contract.SettleCoin,
			"price_precision":         contract.PricePrecision,
			"amount_precision":        contract.AmountPrecision,
			"min_amount":              contract.MinAmount,
			"min_notional":            contract.MinNotional,
			"max_leverage":            contract.MaxLeverage,
			"maintenance_margin_rate": contract.MaintenanceMarginRate,
			"maker_fee_rate":          contract.MakerFeeRate,
			"taker_fee_rate":          contract.TakerFeeRate,
			"funding_interval_hours":  contract.FundingIntervalHours,
			"status":                  contract.Status,
			"sort":                    contract.Sort,
			"deleted_at":              nil,
		}).Error
}

// Update 更新一个永续合约配置，显式选择字段以保证 status=0 这类零值也能被保存。
func (r *PerpetualContractRepo) Update(contract *model.PerpetualContract) error {
	return r.db.Model(&model.PerpetualContract{}).
		Where("id = ?", contract.ID).
		Select(
			"symbol",
			"name",
			"base_coin",
			"quote_coin",
			"settle_coin",
			"price_precision",
			"amount_precision",
			"min_amount",
			"min_notional",
			"max_leverage",
			"maintenance_margin_rate",
			"maker_fee_rate",
			"taker_fee_rate",
			"funding_interval_hours",
			"status",
			"sort",
		).
		Updates(contract).Error
}

// GetBySymbol 根据交易对名称查询永续合约配置。
func (r *PerpetualContractRepo) GetBySymbol(symbol string) (*model.PerpetualContract, error) {
	var contract model.PerpetualContract
	err := r.db.Where("symbol = ?", symbol).First(&contract).Error
	return &contract, err
}

// GetBySymbolUnscoped 根据交易对名称查询永续合约配置，包括已软删除的数据。
func (r *PerpetualContractRepo) GetBySymbolUnscoped(symbol string) (*model.PerpetualContract, error) {
	var contract model.PerpetualContract
	err := r.db.Unscoped().Where("symbol = ?", symbol).First(&contract).Error
	return &contract, err
}

// ListEnabled 查询所有启用中的永续合约配置。
func (r *PerpetualContractRepo) ListEnabled() ([]model.PerpetualContract, error) {
	var list []model.PerpetualContract
	err := r.db.Where("status = ?", 1).Order("sort desc, id asc").Find(&list).Error
	return list, err
}

// ListAll 查询后台管理需要展示的全部永续合约配置，包括停用状态。
func (r *PerpetualContractRepo) ListAll() ([]model.PerpetualContract, error) {
	var list []model.PerpetualContract
	err := r.db.Order("sort desc, id asc").Find(&list).Error
	return list, err
}

// CountByKeyword 统计后台永续合约配置数量，支持按合约标识和币种模糊搜索。
func (r *PerpetualContractRepo) CountByKeyword(ctx context.Context, keyword string) (int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&model.PerpetualContract{})
	if keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where(
			"symbol ILIKE ? OR name ILIKE ? OR base_coin ILIKE ? OR quote_coin ILIKE ? OR settle_coin ILIKE ?",
			like,
			like,
			like,
			like,
			like,
		)
	}
	err := db.Count(&total).Error
	return total, err
}

// PageList 分页查询后台永续合约配置，支持搜索、排序和分页。
func (r *PerpetualContractRepo) PageList(ctx context.Context, keyword string, offset, limit int, sortBy string, sortDesc bool) ([]model.PerpetualContract, error) {
	var list []model.PerpetualContract
	db := r.db.WithContext(ctx).Model(&model.PerpetualContract{})
	if keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where(
			"symbol ILIKE ? OR name ILIKE ? OR base_coin ILIKE ? OR quote_coin ILIKE ? OR settle_coin ILIKE ?",
			like,
			like,
			like,
			like,
			like,
		)
	}
	if sortBy != "" {
		if sortDesc {
			db = db.Order(sortBy + " DESC")
		} else {
			db = db.Order(sortBy + " ASC")
		}
	} else {
		db = db.Order("sort desc, id asc")
	}
	err := db.Offset(offset).Limit(limit).Find(&list).Error
	return list, err
}

// Delete 根据主键删除永续合约配置，使用 GORM 软删除保留历史痕迹。
func (r *PerpetualContractRepo) Delete(id uint) error {
	return r.db.Delete(&model.PerpetualContract{}, id).Error
}
