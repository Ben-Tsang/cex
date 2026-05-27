package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"errors"
	"math"
)

var (
	ErrPerpetualPositionRequired   = errors.New("perpetual position required")
	ErrPerpetualCloseAmountInvalid = errors.New("perpetual close amount invalid")
)

// PerpetualCreateOrderRequest 是永续合约下单请求。
// Service 层使用该结构统一接收限价、市价、开多、开空、保证金模式和止盈止损参数。
type PerpetualCreateOrderRequest struct {
	Symbol          string                      `json:"symbol"`
	Side            model.PerpetualOrderSide    `json:"side"`
	Type            model.PerpetualOrderType    `json:"type"`
	PositionSide    model.PerpetualPositionSide `json:"positionSide"`
	MarginMode      model.PerpetualMarginMode   `json:"marginMode"`
	ReduceOnly      bool                        `json:"reduceOnly"`
	Price           float64                     `json:"price"`
	Amount          float64                     `json:"amount"`
	Leverage        int                         `json:"leverage"`
	TakeProfitPrice float64                     `json:"takeProfitPrice"`
	StopLossPrice   float64                     `json:"stopLossPrice"`
}

// PerpetualRiskEstimate 是永续合约下单前的风险预估结果。
// 前端可用它展示名义价值、初始保证金、维持保证金、预估强平价和风险等级。
type PerpetualRiskEstimate struct {
	EffectivePrice      float64 `json:"effectivePrice"`
	Notional            float64 `json:"notional"`
	InitialMargin       float64 `json:"initialMargin"`
	MaintenanceMargin   float64 `json:"maintenanceMargin"`
	LiquidationPrice    float64 `json:"liquidationPrice"`
	LiquidationDistance float64 `json:"liquidationDistance"`
	RiskLevel           string  `json:"riskLevel"`
}

// normalizePerpetualOrderRequest 补齐永续合约下单请求的默认值。
// 目前默认使用逐仓和 1 倍杠杆，避免空值落库。
func normalizePerpetualOrderRequest(req PerpetualCreateOrderRequest) PerpetualCreateOrderRequest {
	if req.MarginMode == "" {
		req.MarginMode = model.PerpetualMarginModeIsolated
	}
	if req.Leverage == 0 {
		req.Leverage = 1
	}
	return req
}

// buildPerpetualRiskEstimate 根据合约配置和下单参数生成风险预估。
// 该方法只做计算，不访问数据库，方便下单服务和预估接口复用。
func buildPerpetualRiskEstimate(contract *model.PerpetualContract, req PerpetualCreateOrderRequest, markPrice float64) *PerpetualRiskEstimate {
	effectivePrice := req.Price
	if req.Type == model.PerpetualOrderTypeMarket {
		effectivePrice = markPrice
	}
	notional := effectivePrice * req.Amount
	initialMargin := notional / float64(req.Leverage)
	maintenanceMarginRate := CalcPerpetualMaintenanceMarginRate(req.Leverage, req.MarginMode)
	maintenanceMargin := notional * maintenanceMarginRate
	liquidationPrice := CalcPerpetualLiquidationPrice(effectivePrice, req.Leverage, req.PositionSide, req.MarginMode)
	distance := 0.0
	if markPrice > 0 && liquidationPrice > 0 {
		distance = math.Abs(markPrice-liquidationPrice) / markPrice * 100
	}
	return &PerpetualRiskEstimate{
		EffectivePrice:      effectivePrice,
		Notional:            notional,
		InitialMargin:       initialMargin,
		MaintenanceMargin:   maintenanceMargin,
		LiquidationPrice:    liquidationPrice,
		LiquidationDistance: distance,
		RiskLevel:           GetPerpetualRiskLevel(distance),
	}
}

// CalcPerpetualMaintenanceMarginRate 根据杠杆估算维持保证金率。
// 当前项目采用简化阶梯：1x=0.5%，20x=1%，100x=2%，用于体现杠杆越高维持保证金率越高。
func CalcPerpetualMaintenanceMarginRate(leverage int, mode model.PerpetualMarginMode) float64 {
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

// CalcPerpetualLiquidationPrice 计算简化版预估强平价。
// 1 倍杠杆按无杠杆处理，不展示强平价。
// 真实交易所还会叠加阶梯维持保证金、手续费和保险基金规则，这里先用于求职项目的核心链路展示。
func CalcPerpetualLiquidationPrice(entryPrice float64, leverage int, side model.PerpetualPositionSide, mode model.PerpetualMarginMode) float64 {
	if entryPrice <= 0 || leverage <= 0 {
		return 0
	}
	if leverage <= 1 {
		return 0
	}
	maintenanceMarginRate := CalcPerpetualMaintenanceMarginRate(leverage, mode)
	ratio := (1 - maintenanceMarginRate) / float64(leverage)
	if side == model.PerpetualPositionSideLong {
		return entryPrice * (1 - ratio)
	}
	return entryPrice * (1 + ratio)
}

// CalcPerpetualEffectiveLeverage 根据仓位名义价值和仓位保证金计算综合杠杆。
// 多笔不同杠杆加仓合并后，仓位展示和风险计算不能继续沿用第一笔订单杠杆。
func CalcPerpetualEffectiveLeverage(notional, margin float64) int {
	if notional <= 0 || margin <= 0 {
		return 1
	}
	leverage := int(math.Round(notional / margin))
	if leverage < 1 {
		return 1
	}
	return leverage
}

// CalcPerpetualLiquidationPriceByMargin 根据仓位保证金计算简化版强平价。
// 该公式用于合并仓位：强平价由当前仓位均价、数量、仓位保证金和维持保证金决定。
func CalcPerpetualLiquidationPriceByMargin(entryPrice, amount, positionMargin, maintenanceMargin float64, side model.PerpetualPositionSide) float64 {
	if entryPrice <= 0 || amount <= 0 || positionMargin <= 0 {
		return 0
	}
	if positionMargin >= entryPrice*amount {
		return 0
	}
	lossCapacity := positionMargin - maintenanceMargin
	if lossCapacity <= 0 {
		return entryPrice
	}
	priceDistance := lossCapacity / amount
	if side == model.PerpetualPositionSideShort {
		return entryPrice + priceDistance
	}
	price := entryPrice - priceDistance
	if price < 0 {
		return 0
	}
	return price
}

// CalcPerpetualCloseSettlement 计算一笔平仓成交对仓位产生的核心结算结果。
// 该方法只计算，不写库；真实结算链路会用它更新仓位、账户和资金流水。
func CalcPerpetualCloseSettlement(position *model.PerpetualPosition, closePrice, closeAmount float64) (*PerpetualCloseSettlement, error) {
	if position == nil || position.Amount <= 0 {
		return nil, ErrPerpetualPositionRequired
	}
	if closePrice <= 0 || closeAmount <= 0 || closeAmount > position.Amount+1e-9 {
		return nil, ErrPerpetualCloseAmountInvalid
	}
	if closeAmount > position.Amount {
		closeAmount = position.Amount
	}
	releasedMargin := position.PositionMargin * closeAmount / position.Amount
	realizedPnl := CalcPerpetualUnrealizedPnl(position.PositionSide, position.EntryPrice, closePrice, closeAmount)
	remainingAmount := position.Amount - closeAmount
	if remainingAmount <= 1e-9 {
		return &PerpetualCloseSettlement{
			ReleasedMargin:        releasedMargin,
			RealizedPnl:           realizedPnl,
			RemainingAmount:       0,
			RemainingMargin:       0,
			RemainingNotional:     0,
			MaintenanceMargin:     0,
			UnrealizedPnl:         0,
			LiquidationPrice:      0,
			PositionFullyClosed:   true,
			EffectiveLeverage:     1,
			RemainingMarkPrice:    closePrice,
			RemainingEntryPrice:   position.EntryPrice,
			RemainingPositionSide: position.PositionSide,
		}, nil
	}
	remainingMargin := position.PositionMargin - releasedMargin
	remainingNotional := position.EntryPrice * remainingAmount
	maintenanceMargin := remainingNotional * maintenanceRateFromPosition(position)
	return &PerpetualCloseSettlement{
		ReleasedMargin:        releasedMargin,
		RealizedPnl:           realizedPnl,
		RemainingAmount:       remainingAmount,
		RemainingMargin:       remainingMargin,
		RemainingNotional:     remainingNotional,
		MaintenanceMargin:     maintenanceMargin,
		UnrealizedPnl:         CalcPerpetualUnrealizedPnl(position.PositionSide, position.EntryPrice, closePrice, remainingAmount),
		LiquidationPrice:      CalcPerpetualLiquidationPriceByMargin(position.EntryPrice, remainingAmount, remainingMargin, maintenanceMargin, position.PositionSide),
		PositionFullyClosed:   false,
		EffectiveLeverage:     CalcPerpetualEffectiveLeverage(remainingNotional, remainingMargin),
		RemainingMarkPrice:    closePrice,
		RemainingEntryPrice:   position.EntryPrice,
		RemainingPositionSide: position.PositionSide,
	}, nil
}

// maintenanceRateFromPosition 从当前仓位快照反推维持保证金率。
func maintenanceRateFromPosition(position *model.PerpetualPosition) float64 {
	if position == nil || position.PositionNotional <= 0 || position.MaintenanceMargin <= 0 {
		return 0
	}
	return position.MaintenanceMargin / position.PositionNotional
}

// CalcPerpetualUnrealizedPnl 计算永续合约持仓的未实现盈亏。
// 多仓价格上涨盈利，空仓价格下跌盈利。
func CalcPerpetualUnrealizedPnl(side model.PerpetualPositionSide, entryPrice, markPrice, amount float64) float64 {
	if side == model.PerpetualPositionSideShort {
		return (entryPrice - markPrice) * amount
	}
	return (markPrice - entryPrice) * amount
}

// PerpetualCloseSettlement 是平仓成交后的纯计算结果。
type PerpetualCloseSettlement struct {
	ReleasedMargin        float64
	RealizedPnl           float64
	RemainingAmount       float64
	RemainingMargin       float64
	RemainingNotional     float64
	MaintenanceMargin     float64
	UnrealizedPnl         float64
	LiquidationPrice      float64
	PositionFullyClosed   bool
	EffectiveLeverage     int
	RemainingMarkPrice    float64
	RemainingEntryPrice   float64
	RemainingPositionSide model.PerpetualPositionSide
}

// GetPerpetualRiskLevel 根据强平距离返回风险等级。
// 前端可用 unknown、danger、warning、healthy 显示不同风险颜色。
func GetPerpetualRiskLevel(liquidationDistance float64) string {
	if liquidationDistance <= 0 {
		return "unknown"
	}
	if liquidationDistance <= 3 {
		return "danger"
	}
	if liquidationDistance <= 8 {
		return "warning"
	}
	return "healthy"
}
