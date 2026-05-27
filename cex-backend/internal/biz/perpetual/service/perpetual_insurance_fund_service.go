package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"errors"

	"gorm.io/gorm"
)

// PerpetualInsuranceFundService 负责永续合约保险基金业务。
type PerpetualInsuranceFundService struct {
	repo *repo.PerpetualInsuranceFundRepo
}

// NewPerpetualInsuranceFundService 创建永续合约保险基金服务。
func NewPerpetualInsuranceFundService(repo *repo.PerpetualInsuranceFundRepo) *PerpetualInsuranceFundService {
	return &PerpetualInsuranceFundService{repo: repo}
}

// Detail 查询指定结算币种保险基金余额。
func (s *PerpetualInsuranceFundService) Detail(settleCoin string) (*model.PerpetualInsuranceFund, error) {
	return s.repo.GetOrCreate(settleCoin)
}

// ListFlows 查询保险基金流水。
func (s *PerpetualInsuranceFundService) ListFlows(settleCoin string, limit int) ([]model.PerpetualInsuranceFundFlow, error) {
	return s.repo.ListFlows(settleCoin, limit)
}

// Inject 后台手动向保险基金注资。
func (s *PerpetualInsuranceFundService) Inject(settleCoin string, amount float64, remark string) (*model.PerpetualInsuranceFund, error) {
	if amount <= 0 {
		return nil, errors.New("inject amount must be greater than 0")
	}
	if settleCoin == "" {
		settleCoin = "USDT"
	}
	if remark == "" {
		remark = "后台手动注资"
	}
	err := s.repo.DB().Transaction(func(tx *gorm.DB) error {
		return s.repo.AddIncomeTx(tx, settleCoin, amount, model.PerpetualInsuranceFundFlow{
			RefType: "admin",
			Remark:  remark,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.Detail(settleCoin)
}

// AddIncomeTx 在事务中记录保险基金收入。
func (s *PerpetualInsuranceFundService) AddIncomeTx(tx *gorm.DB, settleCoin string, amount float64, flow model.PerpetualInsuranceFundFlow) error {
	if s == nil || s.repo == nil {
		return errors.New("insurance fund service required")
	}
	return s.repo.AddIncomeTx(tx, settleCoin, amount, flow)
}

// PayExpenseTx 在事务中记录保险基金支出。
func (s *PerpetualInsuranceFundService) PayExpenseTx(tx *gorm.DB, settleCoin string, amount float64, flow model.PerpetualInsuranceFundFlow) error {
	if s == nil || s.repo == nil {
		return errors.New("insurance fund service required")
	}
	return s.repo.PayExpenseTx(tx, settleCoin, amount, flow)
}
