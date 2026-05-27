package service

import (
	assetRepo "cex_backend/internal/biz/asset/repo"
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"errors"
	"strings"

	"gorm.io/gorm"
)

// PerpetualAccountService 负责永续合约账户业务。
// 该服务对应 perpetual_accounts 表，用于查询合约钱包、划转保证金和维护账户资金流水。
type PerpetualAccountService struct {
	repo        *repo.PerpetualAccountRepo
	balanceRepo *assetRepo.UserBalanceRepo
	flowRepo    *repo.PerpetualBalanceFlowRepo
}

// NewPerpetualAccountService 创建永续合约账户服务。
func NewPerpetualAccountService(repo *repo.PerpetualAccountRepo, balanceRepo *assetRepo.UserBalanceRepo, flowRepo *repo.PerpetualBalanceFlowRepo) *PerpetualAccountService {
	return &PerpetualAccountService{
		repo:        repo,
		balanceRepo: balanceRepo,
		flowRepo:    flowRepo,
	}
}

// GetByUserID 查询用户永续合约账户。
func (s *PerpetualAccountService) GetByUserID(userID uint64) (*model.PerpetualAccount, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	return s.repo.GetByUserID(userID)
}

// TransferIn 从现货账户划入资金到永续合约账户。
// 该方法会在同一个事务中扣减现货可用余额、增加合约钱包余额和可用保证金，并记录合约资金流水。
func (s *PerpetualAccountService) TransferIn(userID uint64, settleCoin string, amount float64) (*model.PerpetualAccount, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	if amount <= 0 {
		return nil, errors.New("划入金额必须大于0")
	}
	settleCoin = strings.ToUpper(strings.TrimSpace(settleCoin))
	if settleCoin == "" {
		settleCoin = "USDT"
	}

	var nextAccount *model.PerpetualAccount
	err := s.repo.DB().Transaction(func(tx *gorm.DB) error {
		current, err := s.repo.GetOrCreateTx(tx, userID, settleCoin)
		if err != nil {
			return err
		}
		beforeAmount := current.AvailableMargin

		if err := s.balanceRepo.SubAvailableTx(tx, userID, settleCoin, amount); err != nil {
			return err
		}

		nextAccount, err = s.repo.AddAvailableMarginTx(tx, userID, settleCoin, amount)
		if err != nil {
			return err
		}

		return s.flowRepo.CreateTx(tx, &model.PerpetualBalanceFlow{
			UserID:       userID,
			Symbol:       "",
			SettleCoin:   settleCoin,
			FlowType:     model.PerpetualFlowTransferIn,
			Amount:       amount,
			BeforeAmount: beforeAmount,
			AfterAmount:  beforeAmount + amount,
			RefType:      "transfer",
			Remark:       "现货账户划入合约账户",
		})
	})
	if err != nil {
		return nil, err
	}
	return nextAccount, nil
}

// TransferOut 从永续合约账户划出资金到现货账户。
// 该方法只允许划出可用保证金，不影响已冻结保证金和持仓占用保证金。
func (s *PerpetualAccountService) TransferOut(userID uint64, settleCoin string, amount float64) (*model.PerpetualAccount, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	if amount <= 0 {
		return nil, errors.New("划出金额必须大于0")
	}
	settleCoin = strings.ToUpper(strings.TrimSpace(settleCoin))
	if settleCoin == "" {
		settleCoin = "USDT"
	}

	var nextAccount *model.PerpetualAccount
	err := s.repo.DB().Transaction(func(tx *gorm.DB) error {
		current, err := s.repo.GetOrCreateTx(tx, userID, settleCoin)
		if err != nil {
			return err
		}
		beforeAmount := current.AvailableMargin

		nextAccount, err = s.repo.SubAvailableMarginTx(tx, userID, amount)
		if err != nil {
			return err
		}
		if err := s.balanceRepo.EnsureAddAvailableTx(tx, userID, settleCoin, amount); err != nil {
			return err
		}

		return s.flowRepo.CreateTx(tx, &model.PerpetualBalanceFlow{
			UserID:       userID,
			Symbol:       "",
			SettleCoin:   settleCoin,
			FlowType:     model.PerpetualFlowTransferOut,
			Amount:       -amount,
			BeforeAmount: beforeAmount,
			AfterAmount:  beforeAmount - amount,
			RefType:      "transfer",
			Remark:       "合约账户划出现货账户",
		})
	})
	if err != nil {
		return nil, err
	}
	return nextAccount, nil
}
