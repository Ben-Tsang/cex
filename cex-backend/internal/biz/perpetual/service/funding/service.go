package funding

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"errors"
	"time"
)

// Service 是永续合约资金费率中心。
// 它负责资金费率记录、待结算周期查询，以及后续多空资金费结算入口。
type Service struct {
	repo *repo.PerpetualFundingRateRepo
}

// NewService 创建资金费率中心。
func NewService(repo *repo.PerpetualFundingRateRepo) *Service {
	return &Service{repo: repo}
}

// Create 新增资金费率记录。
func (s *Service) Create(rate *model.PerpetualFundingRate) error {
	if rate == nil {
		return errors.New("funding rate required")
	}
	if rate.Symbol == "" || rate.SettleTime.IsZero() {
		return errors.New("symbol and settle time required")
	}
	return s.repo.Create(rate)
}

// Latest 查询指定合约最近一条资金费率。
func (s *Service) Latest(symbol string) (*model.PerpetualFundingRate, error) {
	if symbol == "" {
		return nil, errors.New("symbol required")
	}
	return s.repo.Latest(symbol)
}

// ListPending 查询到期但尚未结算的资金费率周期。
func (s *Service) ListPending(now time.Time) ([]model.PerpetualFundingRate, error) {
	if now.IsZero() {
		now = time.Now()
	}
	return s.repo.ListPending(now)
}
