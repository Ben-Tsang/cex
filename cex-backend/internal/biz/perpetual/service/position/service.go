package position

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"errors"
	"math"

	"gorm.io/gorm"
)

// Service 是永续合约仓位中心。
// 它负责开仓、加仓、减仓、平仓、均价和盈亏计算。
type Service struct {
	repo *repo.PerpetualPositionRepo
}

// NewService 创建仓位中心。
func NewService(repo *repo.PerpetualPositionRepo) *Service {
	return &Service{repo: repo}
}

// GetOneTx 在事务中读取用户指定合约和方向的仓位。
func (s *Service) GetOneTx(tx *gorm.DB, userID uint64, symbol string, side model.PerpetualPositionSide) (*model.PerpetualPosition, error) {
	if userID == 0 || symbol == "" {
		return nil, errors.New("position identity required")
	}
	return s.repo.GetOneTx(tx, userID, symbol, side)
}

// ApplyOpenTx 把一笔开仓成交合并进仓位。
func (s *Service) ApplyOpenTx(tx *gorm.DB, input OpenInput) (*model.PerpetualPosition, error) {
	if input.UserID == 0 || input.Symbol == "" || input.Amount <= 0 || input.Price <= 0 {
		return nil, errors.New("invalid open position input")
	}
	position, err := s.repo.GetOneTx(tx, input.UserID, input.Symbol, input.PositionSide)
	if err != nil {
		return nil, err
	}

	notional := input.Price * input.Amount
	if position == nil {
		position = &model.PerpetualPosition{
			UserID:            input.UserID,
			Symbol:            input.Symbol,
			PositionSide:      input.PositionSide,
			MarginMode:        input.MarginMode,
			Leverage:          input.Leverage,
			Amount:            input.Amount,
			EntryPrice:        input.Price,
			MarkPrice:         input.MarkPrice,
			PositionNotional:  notional,
			PositionMargin:    input.Margin,
			MaintenanceMargin: input.MaintenanceMargin,
			LiquidationPrice:  input.LiquidationPrice,
			UnrealizedPnl:     CalcUnrealizedPnl(input.PositionSide, input.Price, input.MarkPrice, input.Amount),
		}
		position.Leverage = CalcEffectiveLeverage(position.PositionNotional, position.PositionMargin)
		return position, s.repo.SaveTx(tx, position)
	}

	oldNotional := position.EntryPrice * position.Amount
	newAmount := position.Amount + input.Amount
	if newAmount <= 0 {
		return nil, errors.New("invalid position amount")
	}
	position.EntryPrice = (oldNotional + notional) / newAmount
	position.Amount = newAmount
	position.MarkPrice = input.MarkPrice
	position.PositionNotional = position.EntryPrice * position.Amount
	position.PositionMargin += input.Margin
	position.Leverage = CalcEffectiveLeverage(position.PositionNotional, position.PositionMargin)
	position.MaintenanceMargin = input.MaintenanceMargin
	position.LiquidationPrice = input.LiquidationPrice
	position.UnrealizedPnl = CalcUnrealizedPnl(position.PositionSide, position.EntryPrice, position.MarkPrice, position.Amount)
	return position, s.repo.SaveTx(tx, position)
}

// CalcUnrealizedPnl 计算当前标记价下的未实现盈亏。
func CalcUnrealizedPnl(side model.PerpetualPositionSide, entryPrice, markPrice, amount float64) float64 {
	if side == model.PerpetualPositionSideShort {
		return (entryPrice - markPrice) * amount
	}
	return (markPrice - entryPrice) * amount
}

// CalcEffectiveLeverage 根据仓位名义价值和保证金计算合并仓位综合杠杆。
func CalcEffectiveLeverage(notional, margin float64) int {
	if notional <= 0 || margin <= 0 {
		return 1
	}
	leverage := int(math.Round(notional / margin))
	if leverage < 1 {
		return 1
	}
	return leverage
}

// CalcRealizedPnl 计算平仓成交产生的已实现盈亏。
func CalcRealizedPnl(side model.PerpetualPositionSide, entryPrice, closePrice, amount float64) float64 {
	if side == model.PerpetualPositionSideShort {
		return (entryPrice - closePrice) * amount
	}
	return (closePrice - entryPrice) * amount
}

// OpenInput 是开仓或加仓成交写入仓位所需的数据。
type OpenInput struct {
	UserID            uint64
	Symbol            string
	PositionSide      model.PerpetualPositionSide
	MarginMode        model.PerpetualMarginMode
	Leverage          int
	Price             float64
	MarkPrice         float64
	Amount            float64
	Margin            float64
	MaintenanceMargin float64
	LiquidationPrice  float64
}
