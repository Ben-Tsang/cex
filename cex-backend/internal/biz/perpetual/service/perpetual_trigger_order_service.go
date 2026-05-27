package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"errors"
)

// PerpetualTriggerOrderService 负责永续合约止盈止损条件单业务。
// 当前服务主要提供用户查询能力；条件单的创建和触发由委托服务在开仓成交、行情成交时串联。
type PerpetualTriggerOrderService struct {
	repo *repo.PerpetualTriggerOrderRepo
}

// NewPerpetualTriggerOrderService 创建永续合约条件单服务。
func NewPerpetualTriggerOrderService(repo *repo.PerpetualTriggerOrderRepo) *PerpetualTriggerOrderService {
	return &PerpetualTriggerOrderService{repo: repo}
}

// ListByUser 查询用户止盈止损条件单列表。
func (s *PerpetualTriggerOrderService) ListByUser(userID uint64, symbol string, limit int) ([]model.PerpetualTriggerOrder, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	return s.repo.ListByUser(userID, symbol, limit)
}
