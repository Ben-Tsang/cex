package repo

import (
	"cex_backend/internal/biz/spot/model"
	"context"

	"gorm.io/gorm"
)

type PairRepo struct {
	db *gorm.DB
}

func NewPairRepo(db *gorm.DB) *PairRepo {
	return &PairRepo{db: db}
}

// 创建
func (r *PairRepo) Create(market *model.Pair) error {
	return r.db.Create(market).Error
}

// 修改 ✅
func (r *PairRepo) Update(pair *model.Pair) error {
	return r.db.Model(pair).Updates(map[string]any{
		"symbol":           pair.Symbol,
		"name":             pair.Name,
		"base_coin":        pair.BaseCoin,
		"quote_coin":       pair.QuoteCoin,
		"price_precision":  pair.PricePrecision,
		"amount_precision": pair.AmountPrecision,
		"min_amount":       pair.MinAmount,
		"min_total":        pair.MinTotal,
		"status":           pair.Status,
	}).Error
}

// 删除 ✅
func (r *PairRepo) Delete(id uint) error {
	return r.db.Delete(&model.Pair{}, id).Error
}

// 启用列表
func (r *PairRepo) ListEnable() ([]model.Pair, error) {
	var list []model.Pair
	err := r.db.Where("status = ?", 1).Order("sort desc").Find(&list).Error
	return list, err
}

// 获取
func (r *PairRepo) GetBySymbol(symbol string) (model.Pair, error) {
	var m model.Pair
	err := r.db.Where("symbol = ?", symbol).First(&m).Error
	return m, err
}

// 分页统计
func (r *PairRepo) CountByKeyword(ctx context.Context, keyword string) (int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&model.Pair{})

	if keyword != "" {
		db = db.Where("symbol ILIKE ? OR name ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	err := db.Count(&total).Error
	return total, err
}

// 分页列表
func (r *PairRepo) PageList(ctx context.Context, keyword string, offset, limit int, sortBy string, sortDesc bool) ([]model.Pair, error) {
	var markets []model.Pair
	db := r.db.WithContext(ctx).Model(&model.Pair{})

	if keyword != "" {
		db = db.Where("symbol ILIKE ? OR name ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	if sortBy != "" {
		if sortDesc {
			db = db.Order(sortBy + " DESC")
		} else {
			db = db.Order(sortBy + " ASC")
		}
	}

	err := db.Offset(offset).Limit(limit).Find(&markets).Error
	return markets, err
}

// ================================================================================
// ✅ 获取所有启用的交易对 symbol 列表 (给K线初始化用)
// ================================================================================
func (r *PairRepo) FindAllEnableSymbol() ([]string, error) {
	var symbols []string
	// 只查 status=1 启用的交易对，只取 symbol 字段
	err := r.db.Model(&model.Pair{}).
		Where("status = ?", 1).
		Pluck("symbol", &symbols).Error

	return symbols, err
}
