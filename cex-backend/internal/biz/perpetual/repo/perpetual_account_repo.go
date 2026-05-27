package repo

import (
	"cex_backend/internal/biz/perpetual/model"
	"errors"

	"gorm.io/gorm"
)

// PerpetualAccountRepo 负责永续合约账户表的数据访问。
// 该表记录用户合约钱包的可用保证金、冻结保证金、持仓保证金和盈亏汇总。
type PerpetualAccountRepo struct {
	db *gorm.DB
}

// NewPerpetualAccountRepo 创建永续合约账户仓库。
func NewPerpetualAccountRepo(db *gorm.DB) *PerpetualAccountRepo {
	return &PerpetualAccountRepo{db: db}
}

// DB 返回当前仓库使用的数据库连接，供需要事务组合的业务服务使用。
func (r *PerpetualAccountRepo) DB() *gorm.DB {
	return r.db
}

// GetByUserID 根据用户 ID 查询永续合约账户。
func (r *PerpetualAccountRepo) GetByUserID(userID uint64) (*model.PerpetualAccount, error) {
	var account model.PerpetualAccount
	err := r.db.Where("user_id = ?", userID).First(&account).Error
	return &account, err
}

// GetOrCreateTx 在事务中查询或创建用户永续合约账户。
// 下单、划转和结算都需要保证账户一定存在，因此这里提供事务版本。
func (r *PerpetualAccountRepo) GetOrCreateTx(tx *gorm.DB, userID uint64, settleCoin string) (*model.PerpetualAccount, error) {
	var account model.PerpetualAccount
	err := tx.Where("user_id = ?", userID).First(&account).Error
	if err == nil {
		return &account, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	account = model.PerpetualAccount{
		UserID:          userID,
		SettleCoin:      settleCoin,
		WalletBalance:   0,
		AvailableMargin: 0,
	}
	return &account, tx.Create(&account).Error
}

// AddAvailableMarginTx 在事务中增加合约账户钱包余额和可用保证金。
// 现货划入合约账户时使用该方法，保证钱包总额和可用于下单的保证金同步增加。
func (r *PerpetualAccountRepo) AddAvailableMarginTx(tx *gorm.DB, userID uint64, settleCoin string, amount float64) (*model.PerpetualAccount, error) {
	if amount <= 0 {
		return nil, errors.New("transfer amount required")
	}
	account, err := r.GetOrCreateTx(tx, userID, settleCoin)
	if err != nil {
		return nil, err
	}

	err = tx.Model(&model.PerpetualAccount{}).
		Where("id = ?", account.ID).
		Updates(map[string]any{
			"wallet_balance":   gorm.Expr("wallet_balance + ?", amount),
			"available_margin": gorm.Expr("available_margin + ?", amount),
		}).Error
	if err != nil {
		return nil, err
	}
	account.WalletBalance += amount
	account.AvailableMargin += amount
	return account, nil
}

// SubAvailableMarginTx 在事务中扣减合约账户钱包余额和可用保证金。
// 合约账户划出现货账户时使用该方法，只允许扣减没有被冻结或占用的可用保证金。
func (r *PerpetualAccountRepo) SubAvailableMarginTx(tx *gorm.DB, userID uint64, amount float64) (*model.PerpetualAccount, error) {
	if amount <= 0 {
		return nil, errors.New("transfer amount required")
	}
	res := tx.Model(&model.PerpetualAccount{}).
		Where("user_id = ? AND available_margin >= ? AND wallet_balance >= ?", userID, amount, amount).
		Updates(map[string]any{
			"wallet_balance":   gorm.Expr("wallet_balance - ?", amount),
			"available_margin": gorm.Expr("available_margin - ?", amount),
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errors.New("合约可用保证金不足")
	}
	var account model.PerpetualAccount
	if err := tx.Where("user_id = ?", userID).First(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// FreezeMarginTx 在事务中冻结用户可用保证金。
// 开仓委托创建成功前需要先冻结初始保证金，避免用户重复占用同一份余额。
func (r *PerpetualAccountRepo) FreezeMarginTx(tx *gorm.DB, userID uint64, amount float64) error {
	if amount <= 0 {
		return nil
	}
	res := tx.Model(&model.PerpetualAccount{}).
		Where("user_id = ? AND available_margin >= ?", userID, amount).
		Updates(map[string]any{
			"available_margin": gorm.Expr("available_margin - ?", amount),
			"frozen_margin":    gorm.Expr("frozen_margin + ?", amount),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("perpetual available margin insufficient")
	}
	return nil
}

// MoveFrozenToPositionTx 在事务中把冻结保证金转为持仓保证金。
// 限价单成交后，原本冻结在委托上的保证金需要进入持仓占用。
func (r *PerpetualAccountRepo) MoveFrozenToPositionTx(tx *gorm.DB, userID uint64, amount float64) error {
	if amount <= 0 {
		return nil
	}
	return tx.Model(&model.PerpetualAccount{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{
			"frozen_margin":   gorm.Expr("frozen_margin - ?", amount),
			"position_margin": gorm.Expr("position_margin + ?", amount),
		}).Error
}

// ReleaseFrozenMarginTx 在事务中释放未成交委托的剩余冻结保证金。
// 撤销限价开仓委托时，未成交部分对应的保证金需要从冻结保证金回到可用保证金。
func (r *PerpetualAccountRepo) ReleaseFrozenMarginTx(tx *gorm.DB, userID uint64, amount float64) error {
	if amount <= 0 {
		return nil
	}
	return tx.Model(&model.PerpetualAccount{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{
			"frozen_margin":    gorm.Expr("frozen_margin - ?", amount),
			"available_margin": gorm.Expr("available_margin + ?", amount),
		}).Error
}

// ReleasePositionMarginTx 在事务中释放持仓保证金回可用保证金。
// 平仓、强平或资金释放时会使用该方法更新账户保证金结构。
func (r *PerpetualAccountRepo) ReleasePositionMarginTx(tx *gorm.DB, userID uint64, amount float64) error {
	if amount <= 0 {
		return nil
	}
	return tx.Model(&model.PerpetualAccount{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{
			"position_margin":  gorm.Expr("position_margin - ?", amount),
			"available_margin": gorm.Expr("available_margin + ?", amount),
		}).Error
}

// SettleCloseTx 在事务中结算平仓释放保证金、已实现盈亏和手续费。
// 平仓时释放的持仓保证金回到可用保证金，盈亏和手续费会同步影响钱包余额和可用保证金。
func (r *PerpetualAccountRepo) SettleCloseTx(tx *gorm.DB, userID uint64, releasedMargin, realizedPnl, fee float64) error {
	if releasedMargin < 0 {
		return errors.New("released margin invalid")
	}
	return tx.Model(&model.PerpetualAccount{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{
			"wallet_balance":   gorm.Expr("wallet_balance + ? - ?", realizedPnl, fee),
			"available_margin": gorm.Expr("available_margin + ? + ? - ?", releasedMargin, realizedPnl, fee),
			"position_margin":  gorm.Expr("position_margin - ?", releasedMargin),
			"realized_pnl":     gorm.Expr("realized_pnl + ?", realizedPnl),
			"fee":              gorm.Expr("fee + ?", fee),
		}).Error
}

// ChargeFeeTx 在事务中扣除永续合约成交手续费。
// 手续费直接减少钱包余额和可用保证金，并累计到账户 fee 字段。
func (r *PerpetualAccountRepo) ChargeFeeTx(tx *gorm.DB, userID uint64, fee float64) error {
	if fee <= 0 {
		return nil
	}
	return tx.Model(&model.PerpetualAccount{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{
			"wallet_balance":   gorm.Expr("wallet_balance - ?", fee),
			"available_margin": gorm.Expr("available_margin - ?", fee),
			"fee":              gorm.Expr("fee + ?", fee),
		}).Error
}

// ApplyFundingFeeTx 在事务中结算用户资金费。
// amount 为正表示用户收到资金费，为负表示用户支付资金费。
func (r *PerpetualAccountRepo) ApplyFundingFeeTx(tx *gorm.DB, userID uint64, amount float64) error {
	if amount == 0 {
		return nil
	}
	return tx.Model(&model.PerpetualAccount{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{
			"wallet_balance":   gorm.Expr("wallet_balance + ?", amount),
			"available_margin": gorm.Expr("available_margin + ?", amount),
			"funding_fee":      gorm.Expr("funding_fee + ?", amount),
		}).Error
}

// ApplyInsuranceCoverTx 在事务中把保险基金兜底金额补入用户合约账户。
// 该方法只用于强平穿仓兜底，避免强平后用户合约账户因为亏损穿透保证金而变成负数。
func (r *PerpetualAccountRepo) ApplyInsuranceCoverTx(tx *gorm.DB, userID uint64, amount float64) error {
	if amount <= 0 {
		return nil
	}
	return tx.Model(&model.PerpetualAccount{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{
			"wallet_balance":   gorm.Expr("wallet_balance + ?", amount),
			"available_margin": gorm.Expr("available_margin + ?", amount),
		}).Error
}
