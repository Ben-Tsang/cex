package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"errors"
)

// PerpetualBalanceFlowService 负责永续合约资金流水业务。
// 该服务对应 perpetual_balance_flows 表，用于查询用户保证金、手续费、资金费和盈亏流水。
type PerpetualBalanceFlowService struct {
	repo *repo.PerpetualBalanceFlowRepo
}

// NewPerpetualBalanceFlowService 创建永续合约资金流水服务。
func NewPerpetualBalanceFlowService(repo *repo.PerpetualBalanceFlowRepo) *PerpetualBalanceFlowService {
	return &PerpetualBalanceFlowService{repo: repo}
}

// ListByUser 查询用户永续合约资金流水。
func (s *PerpetualBalanceFlowService) ListByUser(userID uint64, limit int) ([]model.PerpetualBalanceFlow, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	return s.repo.ListByUser(userID, limit)
}
