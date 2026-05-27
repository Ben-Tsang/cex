package service

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"fmt"
	"sort"
	"time"
)

// PerpetualRiskEventService 聚合永续合约风控事件数据。
type PerpetualRiskEventService struct {
	positionRepo    *repo.PerpetualPositionRepo
	flowRepo        *repo.PerpetualBalanceFlowRepo
	insuranceRepo   *repo.PerpetualInsuranceFundRepo
	liquidationRepo *repo.PerpetualLiquidationEventRepo
}

// NewPerpetualRiskEventService 创建永续合约风控事件服务。
func NewPerpetualRiskEventService(
	positionRepo *repo.PerpetualPositionRepo,
	flowRepo *repo.PerpetualBalanceFlowRepo,
	insuranceRepo *repo.PerpetualInsuranceFundRepo,
	liquidationRepo *repo.PerpetualLiquidationEventRepo,
) *PerpetualRiskEventService {
	return &PerpetualRiskEventService{
		positionRepo:    positionRepo,
		flowRepo:        flowRepo,
		insuranceRepo:   insuranceRepo,
		liquidationRepo: liquidationRepo,
	}
}

// PerpetualRiskOverview 是风控中心概览。
type PerpetualRiskOverview struct {
	LiquidationsToday     int64   `json:"liquidationsToday"`     // 今日强平相关事件数量。
	FundingSettlesToday   int64   `json:"fundingSettlesToday"`   // 今日资金费结算流水数量。
	InsuranceBalance      float64 `json:"insuranceBalance"`      // 当前保险基金余额。
	InsuranceExpenseToday float64 `json:"insuranceExpenseToday"` // 今日保险基金支出。
	HighADLPositions      int     `json:"highAdlPositions"`      // ADL 高风险持仓数量。
	InsuranceDeficit      bool    `json:"insuranceDeficit"`      // 保险基金是否赤字。
	ActivePositions       int     `json:"activePositions"`       // 当前有效持仓数量。
	InsuranceTotalIncome  float64 `json:"insuranceTotalIncome"`  // 保险基金累计收入。
	InsuranceTotalExpense float64 `json:"insuranceTotalExpense"` // 保险基金累计支出。
}

// PerpetualRiskEvent 是风控中心事件列表项。
type PerpetualRiskEvent struct {
	Time        time.Time `json:"time"`        // 事件发生时间。
	Type        string    `json:"type"`        // 事件类型。
	Level       string    `json:"level"`       // 展示等级。
	Title       string    `json:"title"`       // 事件标题。
	Symbol      string    `json:"symbol"`      // 关联合约交易对。
	Amount      float64   `json:"amount"`      // 事件金额。
	Description string    `json:"description"` // 事件说明。
	RefType     string    `json:"refType"`     // 关联业务类型。
	RefID       uint      `json:"refId"`       // 关联业务 ID。
}

// PerpetualRiskDashboard 是风控中心完整响应。
type PerpetualRiskDashboard struct {
	Overview PerpetualRiskOverview `json:"overview"` // 风控概览。
	Events   []PerpetualRiskEvent  `json:"events"`   // 最近风控事件。
}

// Dashboard 查询风控中心看板。
func (s *PerpetualRiskEventService) Dashboard(limit int) (*PerpetualRiskDashboard, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	today := startOfToday()

	fund, err := s.insuranceRepo.GetOrCreate("USDT")
	if err != nil {
		return nil, err
	}

	positions, err := s.positionRepo.ListActive(500)
	if err != nil {
		return nil, err
	}

	overview := PerpetualRiskOverview{
		InsuranceBalance:      fund.Balance,
		InsuranceDeficit:      fund.Balance < 0,
		InsuranceTotalIncome:  fund.TotalIncome,
		InsuranceTotalExpense: fund.TotalExpense,
		ActivePositions:       len(positions),
	}
	for i := range positions {
		view := buildPerpetualPositionView(positions[i])
		if view.ADLLevel >= 4 {
			overview.HighADLPositions++
		}
	}

	if err := s.fillRiskOverviewStats(&overview, today); err != nil {
		return nil, err
	}

	events, err := s.buildRecentRiskEvents(limit)
	if err != nil {
		return nil, err
	}

	return &PerpetualRiskDashboard{
		Overview: overview,
		Events:   events,
	}, nil
}

// fillRiskOverviewStats 填充今日风控统计。
func (s *PerpetualRiskEventService) fillRiskOverviewStats(overview *PerpetualRiskOverview, today time.Time) error {
	if s.liquidationRepo != nil {
		count, err := s.liquidationRepo.CountSince(today)
		if err != nil {
			return err
		}
		overview.LiquidationsToday = count
	}
	if err := s.flowRepo.DB().
		Model(&model.PerpetualBalanceFlow{}).
		Where("flow_type = ? AND created_at >= ?", model.PerpetualFlowFundingFee, today).
		Count(&overview.FundingSettlesToday).Error; err != nil {
		return err
	}
	var expenseToday float64
	if err := s.insuranceRepo.DB().
		Model(&model.PerpetualInsuranceFundFlow{}).
		Where("flow_type = ? AND created_at >= ?", model.PerpetualInsuranceFundFlowExpense, today).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&expenseToday).Error; err != nil {
		return err
	}
	overview.InsuranceExpenseToday = expenseToday
	return nil
}

// buildRecentRiskEvents 构建最近风控事件列表。
func (s *PerpetualRiskEventService) buildRecentRiskEvents(limit int) ([]PerpetualRiskEvent, error) {
	events := make([]PerpetualRiskEvent, 0, limit)

	var insuranceFlows []model.PerpetualInsuranceFundFlow
	if err := s.insuranceRepo.DB().
		Order("id desc").
		Limit(limit).
		Find(&insuranceFlows).Error; err != nil {
		return nil, err
	}
	for i := range insuranceFlows {
		events = append(events, insuranceFlowToRiskEvent(insuranceFlows[i]))
	}

	if s.liquidationRepo != nil {
		liquidationEvents, err := s.liquidationRepo.ListRecent(limit)
		if err != nil {
			return nil, err
		}
		for i := range liquidationEvents {
			events = append(events, liquidationEventToRiskEvent(liquidationEvents[i]))
		}
	}

	var balanceFlows []model.PerpetualBalanceFlow
	if err := s.flowRepo.DB().
		Where("flow_type = ?", model.PerpetualFlowFundingFee).
		Order("id desc").
		Limit(limit).
		Find(&balanceFlows).Error; err != nil {
		return nil, err
	}
	for i := range balanceFlows {
		events = append(events, balanceFlowToRiskEvent(balanceFlows[i]))
	}

	sort.Slice(events, func(i, j int) bool {
		return events[i].Time.After(events[j].Time)
	})
	if len(events) > limit {
		events = events[:limit]
	}
	return events, nil
}

// liquidationEventToRiskEvent 把强平事件转换为风险中心事件。
func liquidationEventToRiskEvent(event model.PerpetualLiquidationEvent) PerpetualRiskEvent {
	return PerpetualRiskEvent{
		Time:        event.TriggeredAt,
		Type:        "liquidation",
		Level:       "error",
		Title:       "强平事件",
		Symbol:      event.Symbol,
		Amount:      event.RealizedPnl,
		Description: fmt.Sprintf("标记价 %.8f 触达强平价 %.8f，强平数量 %.8f，保险基金兜底 %.8f USDT", event.MarkPrice, event.TriggerPrice, event.Amount, event.InsuranceCover),
		RefType:     "liquidation",
		RefID:       event.ID,
	}
}

// insuranceFlowToRiskEvent 把保险基金流水转换为风控事件。
func insuranceFlowToRiskEvent(flow model.PerpetualInsuranceFundFlow) PerpetualRiskEvent {
	level := "success"
	title := "保险基金收入"
	eventType := "insurance_income"
	if flow.FlowType == model.PerpetualInsuranceFundFlowExpense {
		level = "error"
		title = "保险基金支出"
		eventType = "insurance_expense"
	}
	return PerpetualRiskEvent{
		Time:        flow.CreatedAt,
		Type:        eventType,
		Level:       level,
		Title:       title,
		Symbol:      flow.Symbol,
		Amount:      flow.Amount,
		Description: flow.Remark,
		RefType:     flow.RefType,
		RefID:       flow.RefID,
	}
}

// balanceFlowToRiskEvent 把合约资金流水转换为风控事件。
func balanceFlowToRiskEvent(flow model.PerpetualBalanceFlow) PerpetualRiskEvent {
	event := PerpetualRiskEvent{
		Time:        flow.CreatedAt,
		Type:        string(flow.FlowType),
		Level:       "info",
		Title:       "合约资金事件",
		Symbol:      flow.Symbol,
		Amount:      flow.Amount,
		Description: flow.Remark,
		RefType:     flow.RefType,
		RefID:       flow.RefID,
	}
	switch flow.FlowType {
	case model.PerpetualFlowFundingFee:
		event.Title = "资金费结算"
		event.Level = "warning"
	case model.PerpetualFlowInsuranceCover:
		event.Title = "保险基金兜底"
		event.Level = "error"
	case model.PerpetualFlowLiquidationFee:
		event.Title = "强平费用"
		event.Level = "error"
	}
	return event
}

// startOfToday 返回本地日期零点。
func startOfToday() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}
