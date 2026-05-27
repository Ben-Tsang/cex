package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"errors"
	"math"
)

// PerpetualPositionService 负责永续合约持仓业务。
// 该服务对应 perpetual_positions 表，用于查询用户当前仓位和后续更新持仓盈亏。
type PerpetualPositionService struct {
	repo *repo.PerpetualPositionRepo
}

// PerpetualPositionView 是持仓列表的展示结构。
// 额外包含 ADL 指示数据，只做风险展示，不会自动减仓。
type PerpetualPositionView struct {
	model.PerpetualPosition
	ADLScore  float64 `json:"adlScore"`  // ADL 综合分，0 到 100，越高越可能进入自动减仓队列。
	ADLLevel  int     `json:"adlLevel"`  // ADL 展示档位，1 到 5。
	ADLReason string  `json:"adlReason"` // ADL 计算说明。
}

// NewPerpetualPositionService 创建永续合约持仓服务。
func NewPerpetualPositionService(repo *repo.PerpetualPositionRepo) *PerpetualPositionService {
	return &PerpetualPositionService{repo: repo}
}

// ListByUser 查询用户持仓列表。
func (s *PerpetualPositionService) ListByUser(userID uint64, symbol string) ([]model.PerpetualPosition, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	list, err := s.repo.ListByUser(userID, symbol)
	if err != nil {
		return nil, err
	}
	return normalizeSingleModePositions(list), nil
}

// ListViewByUser 查询用户持仓展示列表，并附带 ADL 风险指示。
func (s *PerpetualPositionService) ListViewByUser(userID uint64, symbol string) ([]PerpetualPositionView, error) {
	list, err := s.ListByUser(userID, symbol)
	if err != nil {
		return nil, err
	}
	result := make([]PerpetualPositionView, 0, len(list))
	for i := range list {
		result = append(result, buildPerpetualPositionView(list[i]))
	}
	return result, nil
}

// GetOne 查询用户在指定交易对和方向上的单个持仓。
func (s *PerpetualPositionService) GetOne(userID uint64, symbol string, side model.PerpetualPositionSide) (*model.PerpetualPosition, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	if symbol == "" {
		return nil, errors.New("symbol required")
	}
	return s.repo.GetOne(userID, symbol, side)
}

// normalizeSingleModePositions 按单向净持仓模式整理持仓展示结果。
// 正常情况下同一用户同一合约只会有一个非零方向；如果历史数据里同时存在多仓和空仓，
// 这里按数量抵消后只返回净持仓，避免页面出现“同一合约同时多空”的错误认知。
func normalizeSingleModePositions(list []model.PerpetualPosition) []model.PerpetualPosition {
	type pair struct {
		long  *model.PerpetualPosition
		short *model.PerpetualPosition
	}

	groups := make(map[string]*pair)
	order := make([]string, 0, len(list))
	for i := range list {
		item := list[i]
		if item.Amount <= 0 || item.Symbol == "" {
			continue
		}
		if groups[item.Symbol] == nil {
			groups[item.Symbol] = &pair{}
			order = append(order, item.Symbol)
		}
		if item.PositionSide == model.PerpetualPositionSideShort {
			groups[item.Symbol].short = &item
		} else {
			groups[item.Symbol].long = &item
		}
	}

	result := make([]model.PerpetualPosition, 0, len(groups))
	for _, symbol := range order {
		group := groups[symbol]
		if group == nil {
			continue
		}
		switch {
		case group.long != nil && group.short != nil:
			if net := buildNetPosition(group.long, group.short); net != nil {
				result = append(result, *net)
			}
		case group.long != nil:
			result = append(result, *group.long)
		case group.short != nil:
			result = append(result, *group.short)
		}
	}
	return result
}

// buildNetPosition 把同一合约的多空历史脏数据折算成单向净持仓。
func buildNetPosition(longPos, shortPos *model.PerpetualPosition) *model.PerpetualPosition {
	netAmount := longPos.Amount - shortPos.Amount
	if math.Abs(netAmount) <= 1e-9 {
		return nil
	}
	if netAmount > 0 {
		return copyNetPosition(longPos, shortPos, netAmount)
	}
	return copyNetPosition(shortPos, longPos, math.Abs(netAmount))
}

// copyNetPosition 以净方向较大的持仓为基础，按剩余净数量等比例压缩展示字段。
func copyNetPosition(keepPos, offsetPos *model.PerpetualPosition, amount float64) *model.PerpetualPosition {
	next := *keepPos
	ratio := 1.0
	if keepPos.Amount > 0 {
		ratio = amount / keepPos.Amount
	}
	next.Amount = amount
	next.PositionMargin = keepPos.PositionMargin * ratio
	next.PositionNotional = keepPos.EntryPrice * amount
	next.MaintenanceMargin = keepPos.MaintenanceMargin * ratio
	next.RealizedPnl = keepPos.RealizedPnl + offsetPos.RealizedPnl
	next.UnrealizedPnl = CalcPerpetualUnrealizedPnl(next.PositionSide, next.EntryPrice, next.MarkPrice, next.Amount)
	next.Leverage = CalcPerpetualEffectiveLeverage(next.PositionNotional, next.PositionMargin)
	next.LiquidationPrice = CalcPerpetualLiquidationPriceByMargin(next.EntryPrice, next.Amount, next.PositionMargin, next.MaintenanceMargin, next.PositionSide)
	return &next
}

// buildPerpetualPositionView 计算持仓的 ADL 展示信息。
func buildPerpetualPositionView(position model.PerpetualPosition) PerpetualPositionView {
	score := calcPerpetualADLScore(position)
	level := int(math.Ceil(score / 20))
	if level < 1 {
		level = 1
	}
	if level > 5 {
		level = 5
	}
	return PerpetualPositionView{
		PerpetualPosition: position,
		ADLScore:          score,
		ADLLevel:          level,
		ADLReason:         "ADL档位由未实现盈利率、杠杆倍数、仓位名义价值综合估算；当前仅展示，不会自动减仓。",
	}
}

// calcPerpetualADLScore 计算简化版 ADL 优先级分数。
func calcPerpetualADLScore(position model.PerpetualPosition) float64 {
	if position.Amount <= 0 {
		return 0
	}
	profitRate := 0.0
	if position.PositionMargin > 0 && position.UnrealizedPnl > 0 {
		profitRate = position.UnrealizedPnl / position.PositionMargin * 100
	}
	leverageScore := float64(position.Leverage)
	if leverageScore < 1 {
		leverageScore = float64(CalcPerpetualEffectiveLeverage(position.PositionNotional, position.PositionMargin))
	}
	notionalScore := 0.0
	if position.PositionNotional > 0 {
		notionalScore = math.Min(position.PositionNotional/10000*100, 100)
	}
	score := profitRate*0.5 + leverageScore*0.35 + notionalScore*0.15
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}
