package service

import (
	"cex_backend/internal/biz/asset/model"
	"cex_backend/internal/biz/asset/repo"
	"cex_backend/internal/support/dto"
	"context"
)

type CoinService struct {
	coinRepo *repo.CoinRepo
}

func NewCoinService(coinRepo *repo.CoinRepo) *CoinService {
	return &CoinService{coinRepo: coinRepo}
}

// Create 创建币种
func (s *CoinService) Create(coin *model.Coin) error {
	return s.coinRepo.Create(coin)
}

// Update 更新
func (s *CoinService) Update(coin *model.Coin) error {
	return s.coinRepo.Update(coin)
}

// Delete 删除
func (s *CoinService) Delete(id uint) error {
	return s.coinRepo.Delete(id)
}

// ==============================
// ✅ 修复：泛型分页（完全匹配你的 PageResult[T]）
// ==============================
func (s *CoinService) PageList(ctx context.Context, req dto.PageQuery) (*dto.PageResult[model.Coin], error) {
	total, err := s.coinRepo.CountByKeyword(ctx, req.Keyword)
	if err != nil {
		return nil, err
	}

	offset := (req.PageNo - 1) * req.PageSize
	list, err := s.coinRepo.PageList(ctx, req.Keyword, offset, req.PageSize, req.SortBy, req.SortDesc)
	if err != nil {
		return nil, err
	}

	// ✅ 泛型返回
	return &dto.PageResult[model.Coin]{
		Records: list,
		Total:   int(total),
		Current: req.PageNo,
		Size:    req.PageSize,
		Pages:   (int(total) + req.PageSize - 1) / req.PageSize,
	}, nil
}

// ListQuoteDepositCoins 获取可充值的计价币（给充值中心用）
func (s *CoinService) ListQuoteDepositCoins() ([]model.Coin, error) {
	return s.coinRepo.ListQuoteDepositCoins()
}
