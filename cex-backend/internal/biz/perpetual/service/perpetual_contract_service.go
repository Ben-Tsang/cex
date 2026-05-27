package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"cex_backend/internal/support/dto"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// PerpetualContractService 负责永续合约配置业务。
// 该服务对应 perpetual_contracts 表，用于交易对管理、合约启停和下单前配置校验。
type PerpetualContractService struct {
	repo *repo.PerpetualContractRepo
}

// NewPerpetualContractService 创建永续合约配置服务。
func NewPerpetualContractService(repo *repo.PerpetualContractRepo) *PerpetualContractService {
	return &PerpetualContractService{repo: repo}
}

// ListEnabled 查询启用中的永续合约列表。
func (s *PerpetualContractService) ListEnabled() ([]model.PerpetualContract, error) {
	list, err := s.repo.ListEnabled()
	if err != nil {
		return nil, err
	}
	fillPerpetualContractNames(list)
	return list, nil
}

// ListAll 查询后台管理使用的全部永续合约配置。
func (s *PerpetualContractService) ListAll() ([]model.PerpetualContract, error) {
	list, err := s.repo.ListAll()
	if err != nil {
		return nil, err
	}
	fillPerpetualContractNames(list)
	return list, nil
}

// PageList 分页查询后台管理使用的永续合约配置。
func (s *PerpetualContractService) PageList(ctx context.Context, req dto.PageQuery) (*dto.PageResult[model.PerpetualContract], error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	total, err := s.repo.CountByKeyword(ctx, req.Keyword)
	if err != nil {
		return nil, err
	}

	offset := (req.PageNo - 1) * req.PageSize
	list, err := s.repo.PageList(ctx, req.Keyword, offset, req.PageSize, req.SortBy, req.SortDesc)
	if err != nil {
		return nil, err
	}
	fillPerpetualContractNames(list)

	return &dto.PageResult[model.PerpetualContract]{
		Records: list,
		Total:   int(total),
		Current: req.PageNo,
		Size:    req.PageSize,
		Pages:   (int(total) + req.PageSize - 1) / req.PageSize,
	}, nil
}

// GetBySymbol 根据交易对名称查询永续合约配置。
func (s *PerpetualContractService) GetBySymbol(symbol string) (*model.PerpetualContract, error) {
	if symbol == "" {
		return nil, errors.New("symbol required")
	}
	contract, err := s.repo.GetBySymbol(symbol)
	if err != nil {
		return nil, err
	}
	fillPerpetualContractName(contract)
	return contract, nil
}

// Create 创建永续合约配置，并补齐常用默认值。
func (s *PerpetualContractService) Create(contract *model.PerpetualContract) error {
	if contract == nil {
		return errors.New("contract required")
	}
	if contract.Symbol == "" || contract.BaseCoin == "" || contract.QuoteCoin == "" {
		return errors.New("contract symbol/base/quote required")
	}
	fillPerpetualContractName(contract)
	if contract.SettleCoin == "" {
		contract.SettleCoin = contract.QuoteCoin
	}
	if contract.MaxLeverage <= 0 {
		contract.MaxLeverage = 100
	}
	if contract.MaintenanceMarginRate <= 0 {
		contract.MaintenanceMarginRate = 0.005
	}
	if contract.FundingIntervalHours <= 0 {
		contract.FundingIntervalHours = 8
	}

	exist, err := s.repo.GetBySymbolUnscoped(contract.Symbol)
	if err == nil {
		if exist.DeletedAt.Valid {
			contract.ID = exist.ID
			return s.repo.Restore(contract)
		}
		return errors.New("contract symbol already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return s.repo.Create(contract)
}

// Update 更新永续合约配置。
func (s *PerpetualContractService) Update(contract *model.PerpetualContract) error {
	if contract == nil || contract.ID == 0 {
		return errors.New("contract id required")
	}
	fillPerpetualContractName(contract)
	return s.repo.Update(contract)
}

// Delete 删除永续合约配置，后台操作使用软删除，避免直接抹掉历史数据。
func (s *PerpetualContractService) Delete(id uint) error {
	if id == 0 {
		return errors.New("contract id required")
	}
	return s.repo.Delete(id)
}

// fillPerpetualContractName 补齐旧数据或兼容老前端提交时缺失的展示名称。
func fillPerpetualContractName(contract *model.PerpetualContract) {
	if contract == nil || contract.Name != "" {
		return
	}
	if contract.BaseCoin != "" && contract.QuoteCoin != "" {
		contract.Name = fmt.Sprintf("%s/%s", contract.BaseCoin, contract.QuoteCoin)
	}
}

// fillPerpetualContractNames 批量补齐合约展示名称。
func fillPerpetualContractNames(list []model.PerpetualContract) {
	for i := range list {
		fillPerpetualContractName(&list[i])
	}
}
