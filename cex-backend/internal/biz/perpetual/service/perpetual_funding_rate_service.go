package service

import (
	notificationModel "cex_backend/internal/biz/notification/model"
	notificationService "cex_backend/internal/biz/notification/service"
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	"errors"
	"fmt"
	"math"
	"time"

	"gorm.io/gorm"
)

// PerpetualFundingRateService 负责永续合约资金费率业务。
// 资金费结算是持仓后的周期性现金流，不经过撮合引擎。
type PerpetualFundingRateService struct {
	repo            *repo.PerpetualFundingRateRepo
	positionRepo    *repo.PerpetualPositionRepo
	accountRepo     *repo.PerpetualAccountRepo
	flowRepo        *repo.PerpetualBalanceFlowRepo
	notificationSvc *notificationService.NotificationService
}

// NewPerpetualFundingRateService 创建永续合约资金费率服务。
func NewPerpetualFundingRateService(
	repo *repo.PerpetualFundingRateRepo,
	positionRepo *repo.PerpetualPositionRepo,
	accountRepo *repo.PerpetualAccountRepo,
	flowRepo *repo.PerpetualBalanceFlowRepo,
	notificationSvc *notificationService.NotificationService,
) *PerpetualFundingRateService {
	return &PerpetualFundingRateService{
		repo:            repo,
		positionRepo:    positionRepo,
		accountRepo:     accountRepo,
		flowRepo:        flowRepo,
		notificationSvc: notificationSvc,
	}
}

// Create 新增资金费率记录。
func (s *PerpetualFundingRateService) Create(rate *model.PerpetualFundingRate) error {
	if rate == nil {
		return errors.New("funding rate required")
	}
	if rate.Symbol == "" {
		return errors.New("symbol required")
	}
	if rate.SettleTime.IsZero() {
		return errors.New("settle time required")
	}
	return s.repo.Create(rate)
}

// Latest 查询指定合约最近一条资金费率。
func (s *PerpetualFundingRateService) Latest(symbol string) (*model.PerpetualFundingRate, error) {
	if symbol == "" {
		return nil, errors.New("symbol required")
	}
	return s.repo.Latest(symbol)
}

// ListPending 查询已经到期但尚未结算的资金费率记录。
func (s *PerpetualFundingRateService) ListPending(now time.Time) ([]model.PerpetualFundingRate, error) {
	if now.IsZero() {
		now = time.Now()
	}
	return s.repo.ListPending(now)
}

// SettlePending 结算所有已经到期但尚未结算的资金费率记录。
// 结算公式：资金费 = 标记价格 * 持仓数量 * 资金费率；正费率多方支付空方，负费率空方支付多方。
func (s *PerpetualFundingRateService) SettlePending(now time.Time) (map[string]any, error) {
	if now.IsZero() {
		now = time.Now()
	}
	list, err := s.ListPending(now)
	if err != nil {
		return nil, err
	}

	totalPositions := 0
	totalAmount := 0.0
	for _, rate := range list {
		count, amount, err := s.settleOne(rate)
		if err != nil {
			return nil, err
		}
		totalPositions += count
		totalAmount += amount
	}

	return map[string]any{
		"fundingRates": len(list),
		"positions":    totalPositions,
		"amount":       totalAmount,
	}, nil
}

// settleOne 结算单条资金费率记录。
func (s *PerpetualFundingRateService) settleOne(rate model.PerpetualFundingRate) (int, float64, error) {
	if rate.ID == 0 || rate.Symbol == "" || rate.Settled {
		return 0, 0, nil
	}
	positions, err := s.positionRepo.ListActiveBySymbol(rate.Symbol)
	if err != nil {
		return 0, 0, err
	}

	settledCount := 0
	settledAmount := 0.0
	err = s.repo.DB().Transaction(func(tx *gorm.DB) error {
		for i := range positions {
			position := positions[i]
			amount := calcFundingFeeAmount(position, rate.FundingRate)
			if amount == 0 {
				continue
			}
			if err := s.accountRepo.ApplyFundingFeeTx(tx, position.UserID, amount); err != nil {
				return err
			}
			if err := s.flowRepo.CreateTx(tx, &model.PerpetualBalanceFlow{
				UserID:     position.UserID,
				Symbol:     rate.Symbol,
				SettleCoin: "USDT",
				FlowType:   model.PerpetualFlowFundingFee,
				Amount:     amount,
				RefType:    "funding",
				RefID:      rate.ID,
				Remark:     buildFundingFeeRemark(position, rate.FundingRate, amount),
			}); err != nil {
				return err
			}
			settledCount++
			settledAmount += math.Abs(amount)
		}
		return s.repo.MarkSettledTx(tx, rate.ID)
	})
	if err != nil {
		return 0, 0, err
	}

	for i := range positions {
		amount := calcFundingFeeAmount(positions[i], rate.FundingRate)
		if amount != 0 {
			s.createFundingNotification(positions[i], rate, amount)
		}
	}
	return settledCount, settledAmount, nil
}

// calcFundingFeeAmount 计算单个仓位资金费收付金额。
// FundingRate 使用页面展示口径，0.01 表示 0.01%，返回正数表示收入，负数表示支出。
func calcFundingFeeAmount(position model.PerpetualPosition, fundingRate float64) float64 {
	notional := position.MarkPrice * position.Amount
	if notional <= 0 {
		notional = position.PositionNotional
	}
	if notional <= 0 || fundingRate == 0 {
		return 0
	}

	fee := notional * (fundingRate / 100)
	if position.PositionSide == model.PerpetualPositionSideLong {
		return -fee
	}
	return fee
}

// buildFundingFeeRemark 生成资金流水备注。
func buildFundingFeeRemark(position model.PerpetualPosition, fundingRate float64, amount float64) string {
	side := "多仓"
	if position.PositionSide == model.PerpetualPositionSideShort {
		side = "空仓"
	}
	action := "收取"
	if amount < 0 {
		action = "支付"
	}
	return fmt.Sprintf("%s%s资金费，费率 %.6f%%", side, action, fundingRate)
}

// createFundingNotification 创建资金费结算消息。
func (s *PerpetualFundingRateService) createFundingNotification(position model.PerpetualPosition, rate model.PerpetualFundingRate, amount float64) {
	if s.notificationSvc == nil || position.UserID == 0 {
		return
	}

	level := notificationModel.NotificationLevelSuccess
	if amount < 0 {
		level = notificationModel.NotificationLevelWarning
	}
	_, _ = s.notificationSvc.Create(notificationService.CreateNotificationRequest{
		UserID:  position.UserID,
		Type:    notificationModel.NotificationTypeAsset,
		Level:   level,
		Title:   "资金费率结算",
		Content: fmt.Sprintf("%s 资金费已结算，费率 %.6f%%，金额 %.8f USDT。", rate.Symbol, rate.FundingRate, amount),
		BizType: "perpetual_funding",
		BizID:   rate.ID,
		Symbol:  rate.Symbol,
	})
}
