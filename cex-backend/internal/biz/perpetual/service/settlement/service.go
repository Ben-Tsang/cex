package settlement

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	perpetualAccount "cex_backend/internal/biz/perpetual/service/account"
	perpetualPosition "cex_backend/internal/biz/perpetual/service/position"
	engineModel "cex_backend/internal/engine/model"
	"errors"

	"gorm.io/gorm"
)

// Service 是永续合约结算中心。
// 它负责把撮合成交落库，并为后续账户、仓位、手续费结算提供统一入口。
type Service struct {
	orderRepo   *repo.PerpetualOrderRepo
	tradeRepo   *repo.PerpetualTradeRepo
	flowRepo    *repo.PerpetualBalanceFlowRepo
	accountSvc  *perpetualAccount.Service
	positionSvc *perpetualPosition.Service
}

// NewService 创建永续合约结算中心。
func NewService(
	orderRepo *repo.PerpetualOrderRepo,
	tradeRepo *repo.PerpetualTradeRepo,
	flowRepo *repo.PerpetualBalanceFlowRepo,
	accountSvc *perpetualAccount.Service,
	positionSvc *perpetualPosition.Service,
) *Service {
	return &Service{
		orderRepo:   orderRepo,
		tradeRepo:   tradeRepo,
		flowRepo:    flowRepo,
		accountSvc:  accountSvc,
		positionSvc: positionSvc,
	}
}

// PersistTradeTx 在事务中保存撮合引擎产生的成交记录。
func (s *Service) PersistTradeTx(tx *gorm.DB, trade *engineModel.Trade, fee float64) (*model.PerpetualTrade, error) {
	if trade == nil {
		return nil, errors.New("trade required")
	}
	item := &model.PerpetualTrade{
		Symbol:      trade.Symbol,
		Price:       trade.Price,
		Amount:      trade.Amount,
		Notional:    trade.Total,
		BuyOrderID:  trade.BuyID,
		SellOrderID: trade.SellID,
		BuyerID:     trade.BuyerID,
		SellerID:    trade.SellerID,
		Fee:         fee,
	}
	if err := s.tradeRepo.CreateTx(tx, item); err != nil {
		return nil, err
	}
	return item, nil
}
