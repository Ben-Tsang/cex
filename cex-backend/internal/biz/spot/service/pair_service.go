package service

import (
	"cex_backend/internal/biz/spot/model"
	"cex_backend/internal/biz/spot/repo"
	"cex_backend/internal/support/dto"
	"context"
)

type PairService struct {
	repo *repo.PairRepo
}

func NewPairService(repo *repo.PairRepo) *PairService {
	return &PairService{repo: repo}
}

// 分页列表
func (s *PairService) PageList(ctx context.Context, req dto.PageQuery) (*dto.PageResult[model.Pair], error) {
	total, err := s.repo.CountByKeyword(ctx, req.Keyword)
	if err != nil {
		return nil, err
	}

	offset := (req.PageNo - 1) * req.PageSize
	list, err := s.repo.PageList(ctx, req.Keyword, offset, req.PageSize, req.SortBy, req.SortDesc)
	if err != nil {
		return nil, err
	}

	return &dto.PageResult[model.Pair]{
		Records: list,
		Total:   int(total),
		Current: req.PageNo,
		Size:    req.PageSize,
		Pages:   (int(total) + req.PageSize - 1) / req.PageSize,
	}, nil
}

// 启用列表
func (s *PairService) ListEnable() ([]model.Pair, error) {
	return s.repo.ListEnable()
}

// 获取
func (s *PairService) GetBySymbol(symbol string) (model.Pair, error) {
	return s.repo.GetBySymbol(symbol)
}

// 创建
func (s *PairService) Create(market *model.Pair) error {
	return s.repo.Create(market)
}

// 修改 ✅
func (s *PairService) Update(market *model.Pair) error {
	return s.repo.Update(market)
}

// 删除 ✅
func (s *PairService) Delete(id uint) error {
	return s.repo.Delete(id)
}

// 获取用户端可见的启用交易对
func (s *PairService) GetEnabledList() ([]model.Pair, error) {
	return s.repo.ListEnable()
}

// 根据 symbol 获取启用的交易对（用户端）
func (s *PairService) GetEnabledDetail(symbol string) (model.Pair, error) {
	return s.repo.GetBySymbol(symbol)
}

// ================================================================================
// ✅ 获取所有启用的交易对 symbol 列表
// ================================================================================
func (s *PairService) GetAllEnableSymbolList() ([]string, error) {
	return s.repo.FindAllEnableSymbol()
}
