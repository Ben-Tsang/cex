package service

import (
	"cex_backend/internal/biz/asset/model"
	"cex_backend/internal/biz/asset/repo"
)

type UserBalanceService struct {
	repo *repo.UserBalanceRepo
}

func NewUserBalanceService(repo *repo.UserBalanceRepo) *UserBalanceService {
	return &UserBalanceService{repo: repo}
}

// ListUserBalances 给 handler 调用的正确方法名
func (s *UserBalanceService) ListUserBalances(userId uint64) ([]model.UserBalance, error) {
	return s.repo.ListByUser(userId)
}

// GetUserBalance 查询用户某个币种余额
func (s *UserBalanceService) GetUserBalance(userId uint64, symbol string) (*model.UserBalance, error) {
	return s.repo.GetByUserAndSymbol(userId, symbol)
}
