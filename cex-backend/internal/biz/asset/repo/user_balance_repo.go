package repo

import (
	"cex_backend/internal/biz/asset/model"
	"errors"

	"gorm.io/gorm"
)

type UserBalanceRepo struct {
	db *gorm.DB
}

func NewUserBalanceRepo(db *gorm.DB) *UserBalanceRepo {
	return &UserBalanceRepo{db: db}
}

func (r *UserBalanceRepo) DB() *gorm.DB {
	return r.db
}

func (r *UserBalanceRepo) ListByUser(userId uint64) ([]model.UserBalance, error) {
	var list []model.UserBalance
	err := r.db.Where("user_id = ?", userId).Find(&list).Error
	return list, err
}

func (r *UserBalanceRepo) GetByUserAndSymbol(userId uint64, symbol string) (*model.UserBalance, error) {
	var b model.UserBalance
	err := r.db.Where("user_id = ? AND symbol = ?", userId, symbol).First(&b).Error
	return &b, err
}

func (r *UserBalanceRepo) FreezeBalance(userId uint64, symbol string, amount float64) error {
	return r.FreezeBalanceTx(r.db, userId, symbol, amount)
}

func (r *UserBalanceRepo) FreezeBalanceTx(tx *gorm.DB, userId uint64, symbol string, amount float64) error {
	if amount <= 0 {
		return errors.New("冻结金额必须大于0")
	}

	res := tx.Model(&model.UserBalance{}).
		Where("user_id = ? AND symbol = ? AND available >= ?", userId, symbol, amount).
		Updates(map[string]any{
			"available": gorm.Expr("available - ?", amount),
			"frozen":    gorm.Expr("frozen + ?", amount),
		})

	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("可用余额不足或资产记录不存在")
	}
	return nil
}

func (r *UserBalanceRepo) UnfreezeBalance(userId uint64, symbol string, amount float64) error {
	return r.UnfreezeBalanceTx(r.db, userId, symbol, amount)
}

func (r *UserBalanceRepo) UnfreezeBalanceTx(tx *gorm.DB, userId uint64, symbol string, amount float64) error {
	if amount <= 0 {
		return errors.New("解冻金额必须大于0")
	}

	res := tx.Model(&model.UserBalance{}).
		Where("user_id = ? AND symbol = ? AND frozen >= ?", userId, symbol, amount).
		Updates(map[string]any{
			"frozen":    gorm.Expr("frozen - ?", amount),
			"available": gorm.Expr("available + ?", amount),
		})

	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("冻结余额不足或资产记录不存在")
	}
	return nil
}

func (r *UserBalanceRepo) SubFrozenTx(tx *gorm.DB, userId uint64, symbol string, amount float64) error {
	if amount <= 0 {
		return errors.New("扣减冻结金额必须大于0")
	}

	res := tx.Model(&model.UserBalance{}).
		Where("user_id = ? AND symbol = ? AND frozen >= ?", userId, symbol, amount).
		Update("frozen", gorm.Expr("frozen - ?", amount))

	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("冻结余额不足或资产记录不存在")
	}
	return nil
}

func (r *UserBalanceRepo) AddAvailableTx(tx *gorm.DB, userId uint64, symbol string, amount float64) error {
	if amount <= 0 {
		return errors.New("增加可用金额必须大于0")
	}

	res := tx.Model(&model.UserBalance{}).
		Where("user_id = ? AND symbol = ?", userId, symbol).
		Update("available", gorm.Expr("available + ?", amount))

	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("资产记录不存在")
	}
	return nil
}

func (r *UserBalanceRepo) SubAvailableTx(tx *gorm.DB, userId uint64, symbol string, amount float64) error {
	if amount <= 0 {
		return errors.New("扣减可用金额必须大于0")
	}

	res := tx.Model(&model.UserBalance{}).
		Where("user_id = ? AND symbol = ? AND available >= ?", userId, symbol, amount).
		Update("available", gorm.Expr("available - ?", amount))

	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("现货可用余额不足或资产记录不存在")
	}
	return nil
}

func (r *UserBalanceRepo) EnsureAddAvailable(userId uint64, symbol string, amount float64) error {
	if amount <= 0 {
		return errors.New("金额必须大于0")
	}

	var ub model.UserBalance
	err := r.db.Where("user_id = ? AND symbol = ?", userId, symbol).First(&ub).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		newUB := &model.UserBalance{
			UserID:    userId,
			Symbol:    symbol,
			Available: amount,
			Frozen:    0,
		}
		return r.db.Create(newUB).Error
	}
	if err != nil {
		return err
	}

	return r.AddAvailableTx(r.db, userId, symbol, amount)
}

func (r *UserBalanceRepo) EnsureAddAvailableTx(tx *gorm.DB, userId uint64, symbol string, amount float64) error {
	if amount <= 0 {
		return errors.New("金额必须大于0")
	}

	var ub model.UserBalance
	err := tx.Where("user_id = ? AND symbol = ?", userId, symbol).First(&ub).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		newUB := &model.UserBalance{
			UserID:    userId,
			Symbol:    symbol,
			Available: amount,
			Frozen:    0,
		}
		return tx.Create(newUB).Error
	}
	if err != nil {
		return err
	}

	return r.AddAvailableTx(tx, userId, symbol, amount)
}
