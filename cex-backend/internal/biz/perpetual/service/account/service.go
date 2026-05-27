package account

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"errors"

	"gorm.io/gorm"
)

// Service 是永续合约保证金账户中心。
// 它只负责账户资金结构变化，不判断订单是否撮合，也不直接计算仓位。
type Service struct {
	accountRepo *repo.PerpetualAccountRepo
	flowRepo    *repo.PerpetualBalanceFlowRepo
}

// NewService 创建保证金账户中心。
func NewService(accountRepo *repo.PerpetualAccountRepo, flowRepo *repo.PerpetualBalanceFlowRepo) *Service {
	return &Service{accountRepo: accountRepo, flowRepo: flowRepo}
}

// GetOrCreateTx 在事务中获取或创建用户合约账户。
func (s *Service) GetOrCreateTx(tx *gorm.DB, userID uint64, settleCoin string) (*model.PerpetualAccount, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	return s.accountRepo.GetOrCreateTx(tx, userID, settleCoin)
}

// FreezeInitialMarginTx 冻结开仓委托需要的初始保证金。
func (s *Service) FreezeInitialMarginTx(tx *gorm.DB, userID uint64, amount float64) error {
	if userID == 0 {
		return errors.New("user id required")
	}
	return s.accountRepo.FreezeMarginTx(tx, userID, amount)
}

// MoveFrozenToPositionTx 把委托冻结保证金转为持仓保证金。
func (s *Service) MoveFrozenToPositionTx(tx *gorm.DB, userID uint64, amount float64) error {
	if userID == 0 {
		return errors.New("user id required")
	}
	return s.accountRepo.MoveFrozenToPositionTx(tx, userID, amount)
}

// ReleasePositionMarginTx 平仓时释放持仓保证金回可用保证金。
func (s *Service) ReleasePositionMarginTx(tx *gorm.DB, userID uint64, amount float64) error {
	if userID == 0 {
		return errors.New("user id required")
	}
	return s.accountRepo.ReleasePositionMarginTx(tx, userID, amount)
}

// RecordFlowTx 写入永续合约资金流水。
func (s *Service) RecordFlowTx(tx *gorm.DB, flow *model.PerpetualBalanceFlow) error {
	if flow == nil {
		return errors.New("balance flow required")
	}
	return s.flowRepo.CreateTx(tx, flow)
}
