package risk

import (
	"cex_backend/internal/biz/perpetual/model"
	"errors"
	"math"
)

// Service 是永续合约风控中心。
// 它负责下单前风险预估、保证金需求、强平价和风险等级计算。
type Service struct{}

// NewService 创建风控中心。
func NewService() *Service {
	return &Service{}
}

// EstimateOrder 估算一笔永续合约订单的风险数据。
func (s *Service) EstimateOrder(contract *model.PerpetualContract, req OrderEstimateRequest, markPrice float64) (*OrderEstimate, error) {
	if contract == nil {
		return nil, errors.New("perpetual contract required")
	}
	if req.Amount <= 0 || req.Leverage <= 0 {
		return nil, errors.New("amount and leverage required")
	}
	effectivePrice := req.Price
	if req.Type == model.PerpetualOrderTypeMarket {
		effectivePrice = markPrice
	}
	if effectivePrice <= 0 {
		return nil, errors.New("effective price required")
	}

	notional := effectivePrice * req.Amount
	initialMargin := notional / float64(req.Leverage)
	maintenanceMarginRate := CalcMaintenanceMarginRate(req.Leverage, req.MarginMode)
	maintenanceMargin := notional * maintenanceMarginRate
	liquidationPrice := CalcLiquidationPrice(effectivePrice, req.Leverage, req.PositionSide, req.MarginMode, maintenanceMarginRate)
	distance := 0.0
	if markPrice > 0 && liquidationPrice > 0 {
		distance = math.Abs(markPrice-liquidationPrice) / markPrice * 100
	}

	return &OrderEstimate{
		EffectivePrice:      effectivePrice,
		Notional:            notional,
		InitialMargin:       initialMargin,
		MaintenanceMargin:   maintenanceMargin,
		LiquidationPrice:    liquidationPrice,
		LiquidationDistance: distance,
		RiskLevel:           RiskLevel(distance),
	}, nil
}

// CalcMaintenanceMarginRate 根据杠杆估算维持保证金率。
// 当前项目采用简化阶梯：1x=0.5%，20x=1%，100x=2%，用于体现杠杆越高维持保证金率越高。
func CalcMaintenanceMarginRate(leverage int, mode model.PerpetualMarginMode) float64 {
	if leverage <= 1 {
		return 0.005
	}
	if leverage <= 20 {
		return 0.005 + (float64(leverage-1)/19.0)*0.005
	}
	if leverage < 100 {
		return 0.01 + (float64(leverage-20)/80.0)*0.01
	}
	return 0.02
}

// CalcLiquidationPrice 计算简化版预估强平价。
// 1 倍杠杆按无杠杆处理，不展示强平价。
func CalcLiquidationPrice(entryPrice float64, leverage int, side model.PerpetualPositionSide, mode model.PerpetualMarginMode, maintenanceMarginRate float64) float64 {
	if entryPrice <= 0 || leverage <= 0 {
		return 0
	}
	if leverage <= 1 {
		return 0
	}
	ratio := (1 - maintenanceMarginRate) / float64(leverage)
	if side == model.PerpetualPositionSideLong {
		return entryPrice * (1 - ratio)
	}
	return entryPrice * (1 + ratio)
}

// RiskLevel 根据强平距离返回风险等级。
func RiskLevel(liquidationDistance float64) string {
	if liquidationDistance <= 0 {
		return "unknown"
	}
	if liquidationDistance <= 1 {
		return "critical"
	}
	if liquidationDistance <= 3 {
		return "danger"
	}
	if liquidationDistance <= 8 {
		return "warning"
	}
	return "healthy"
}

// OrderEstimateRequest 是下单风险预估输入。
type OrderEstimateRequest struct {
	Type         model.PerpetualOrderType
	Price        float64
	Amount       float64
	Leverage     int
	PositionSide model.PerpetualPositionSide
	MarginMode   model.PerpetualMarginMode
}

// OrderEstimate 是下单风险预估结果。
type OrderEstimate struct {
	EffectivePrice      float64
	Notional            float64
	InitialMargin       float64
	MaintenanceMargin   float64
	LiquidationPrice    float64
	LiquidationDistance float64
	RiskLevel           string
}
