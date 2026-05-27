package repo

import (
	"cex_backend/internal/biz/perpetual/model"
	"errors"

	"gorm.io/gorm"
)

// PerpetualInsuranceFundRepo 负责永续合约保险基金和保险基金流水的数据访问。
type PerpetualInsuranceFundRepo struct {
	db *gorm.DB
}

// NewPerpetualInsuranceFundRepo 创建永续合约保险基金仓库。
func NewPerpetualInsuranceFundRepo(db *gorm.DB) *PerpetualInsuranceFundRepo {
	return &PerpetualInsuranceFundRepo{db: db}
}

// DB 返回当前仓库使用的数据库连接。
func (r *PerpetualInsuranceFundRepo) DB() *gorm.DB {
	return r.db
}

// GetOrCreateTx 在事务中查询或创建指定币种的保险基金余额。
func (r *PerpetualInsuranceFundRepo) GetOrCreateTx(tx *gorm.DB, settleCoin string) (*model.PerpetualInsuranceFund, error) {
	if settleCoin == "" {
		settleCoin = "USDT"
	}
	var fund model.PerpetualInsuranceFund
	err := tx.Where("settle_coin = ?", settleCoin).First(&fund).Error
	if err == nil {
		return &fund, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	fund = model.PerpetualInsuranceFund{SettleCoin: settleCoin}
	return &fund, tx.Create(&fund).Error
}

// GetOrCreate 查询或创建指定币种的保险基金余额。
func (r *PerpetualInsuranceFundRepo) GetOrCreate(settleCoin string) (*model.PerpetualInsuranceFund, error) {
	var fund *model.PerpetualInsuranceFund
	err := r.db.Transaction(func(tx *gorm.DB) error {
		next, err := r.GetOrCreateTx(tx, settleCoin)
		if err != nil {
			return err
		}
		fund = next
		return nil
	})
	return fund, err
}

// AddIncomeTx 在事务中增加保险基金收入并记录流水。
func (r *PerpetualInsuranceFundRepo) AddIncomeTx(tx *gorm.DB, settleCoin string, amount float64, flow model.PerpetualInsuranceFundFlow) error {
	if amount <= 0 {
		return nil
	}
	fund, err := r.GetOrCreateTx(tx, settleCoin)
	if err != nil {
		return err
	}
	before := fund.Balance
	after := before + amount
	if err := tx.Model(&model.PerpetualInsuranceFund{}).
		Where("id = ?", fund.ID).
		Updates(map[string]any{
			"balance":      after,
			"total_income": gorm.Expr("total_income + ?", amount),
		}).Error; err != nil {
		return err
	}
	flow.SettleCoin = fund.SettleCoin
	flow.FlowType = model.PerpetualInsuranceFundFlowIncome
	flow.Amount = amount
	flow.BeforeBalance = before
	flow.AfterBalance = after
	return tx.Create(&flow).Error
}

// PayExpenseTx 在事务中扣减保险基金支出并记录流水。
// 当前阶段允许保险基金余额为负数，负数表示保险基金赤字，后续可接入 ADL 或平台注资处理。
func (r *PerpetualInsuranceFundRepo) PayExpenseTx(tx *gorm.DB, settleCoin string, amount float64, flow model.PerpetualInsuranceFundFlow) error {
	if amount <= 0 {
		return nil
	}
	fund, err := r.GetOrCreateTx(tx, settleCoin)
	if err != nil {
		return err
	}
	before := fund.Balance
	after := before - amount
	if err := tx.Model(&model.PerpetualInsuranceFund{}).
		Where("id = ?", fund.ID).
		Updates(map[string]any{
			"balance":       after,
			"total_expense": gorm.Expr("total_expense + ?", amount),
		}).Error; err != nil {
		return err
	}
	flow.SettleCoin = fund.SettleCoin
	flow.FlowType = model.PerpetualInsuranceFundFlowExpense
	flow.Amount = amount
	flow.BeforeBalance = before
	flow.AfterBalance = after
	return tx.Create(&flow).Error
}

// ListFlows 查询保险基金流水。
func (r *PerpetualInsuranceFundRepo) ListFlows(settleCoin string, limit int) ([]model.PerpetualInsuranceFundFlow, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	db := r.db.Model(&model.PerpetualInsuranceFundFlow{})
	if settleCoin != "" {
		db = db.Where("settle_coin = ?", settleCoin)
	}
	var list []model.PerpetualInsuranceFundFlow
	err := db.Order("id desc").Limit(limit).Find(&list).Error
	return list, err
}
