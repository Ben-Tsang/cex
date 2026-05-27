package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"errors"
)

// PerpetualTradeService 负责永续合约成交业务。
// 该服务对应 perpetual_trades 表，用于查询用户合约成交明细。
type PerpetualTradeService struct {
	repo *repo.PerpetualTradeRepo
}

// NewPerpetualTradeService 创建永续合约成交服务。
func NewPerpetualTradeService(repo *repo.PerpetualTradeRepo) *PerpetualTradeService {
	return &PerpetualTradeService{repo: repo}
}

// ListByUser 查询用户成交记录。
func (s *PerpetualTradeService) ListByUser(userID uint64, symbol string, limit int) ([]model.PerpetualTrade, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	return s.repo.ListByUser(userID, symbol, limit)
}
