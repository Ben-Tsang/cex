package repo

import (
	"cex_backend/internal/biz/asset/model"
	"context"

	"gorm.io/gorm"
)

type CoinRepo struct {
	db *gorm.DB
}

func NewCoinRepo(db *gorm.DB) *CoinRepo {
	return &CoinRepo{db: db}
}

// Create 新增
func (r *CoinRepo) Create(coin *model.Coin) error {
	return r.db.Create(coin).Error
}

// ==============================
// ✅ 修复：最安全的更新方式（不会零值覆盖）
// ==============================
func (r *CoinRepo) Update(coin *model.Coin) error {
	return r.db.Model(coin).Updates(map[string]any{
		"coin_code":    coin.CoinCode,
		"coin_name":    coin.CoinName,
		"precision":    coin.Precision,
		"can_deposit":  coin.CanDeposit,
		"can_withdraw": coin.CanWithdraw,
		"is_quote":     coin.IsQuote,
		"status":       coin.Status,
	}).Error
}

// Delete 删除
func (r *CoinRepo) Delete(id uint) error {
	return r.db.Delete(&model.Coin{}, id).Error
}

// ListEnable 获取所有启用币种
func (r *CoinRepo) ListEnable() ([]model.Coin, error) {
	var list []model.Coin
	err := r.db.Where("status = ?", 1).Find(&list).Error
	return list, err
}

// GetByCode 根据币种代码获取
func (r *CoinRepo) GetByCode(coinCode string) (model.Coin, error) {
	var coin model.Coin
	err := r.db.Where("coin_code = ?", coinCode).First(&coin).Error
	return coin, err
}

// CountByKeyword 关键字统计
func (r *CoinRepo) CountByKeyword(ctx context.Context, keyword string) (int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&model.Coin{})

	if keyword != "" {
		db = db.Where("coin_code ILIKE ? OR coin_name ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	err := db.Count(&total).Error
	return total, err
}

// PageList 分页查询
func (r *CoinRepo) PageList(ctx context.Context, keyword string, offset, limit int, sortBy string, sortDesc bool) ([]model.Coin, error) {
	var coins []model.Coin
	db := r.db.WithContext(ctx).Model(&model.Coin{})

	if keyword != "" {
		db = db.Where("coin_code ILIKE ? OR coin_name ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	if sortBy != "" {
		if sortDesc {
			db = db.Order(sortBy + " DESC")
		} else {
			db = db.Order(sortBy + " ASC")
		}
	}

	err := db.Offset(offset).Limit(limit).Find(&coins).Error
	return coins, err
}

// ListQuoteDepositCoins 查询：启用 + 是计价币 + 可充值
func (r *CoinRepo) ListQuoteDepositCoins() ([]model.Coin, error) {
	var list []model.Coin
	err := r.db.
		Where("status = ?", 1).
		Where("is_quote = ?", true).
		Where("can_deposit = ?", true).
		Find(&list).Error
	return list, err
}
