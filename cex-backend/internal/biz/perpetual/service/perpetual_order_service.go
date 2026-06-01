package service

import (
	notificationModel "cex_backend/internal/biz/notification/model"
	notificationService "cex_backend/internal/biz/notification/service"
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	perpetualKline "cex_backend/internal/biz/perpetual/service/kline"
	perpetualOrderCenter "cex_backend/internal/biz/perpetual/service/order"
	perpetualRiskCenter "cex_backend/internal/biz/perpetual/service/risk"
	perpetualEngine "cex_backend/internal/engine/core/perpetual"
	engineModel "cex_backend/internal/engine/model"
	wsCore "cex_backend/internal/support/websocket/core"
	"cex_backend/internal/support/websocket/push"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"
)

// PerpetualOrderService 永续合约订单核心服务。
// 负责下单、撮合结算、持仓与保证金变动、触发单管理及行情推送的编排。
type PerpetualOrderService struct {
	orderRepo       *repo.PerpetualOrderRepo
	contractRepo    *repo.PerpetualContractRepo
	accountRepo     *repo.PerpetualAccountRepo
	positionRepo    *repo.PerpetualPositionRepo
	tradeRepo       *repo.PerpetualTradeRepo
	flowRepo        *repo.PerpetualBalanceFlowRepo
	triggerRepo     *repo.PerpetualTriggerOrderRepo
	insuranceRepo   *repo.PerpetualInsuranceFundRepo
	liquidationRepo *repo.PerpetualLiquidationEventRepo
	orderCenter     *perpetualOrderCenter.Service
	riskCenter      *perpetualRiskCenter.Service
	marketSvc       *PerpetualMarketService
	wsManager       *wsCore.Manager
	notificationSvc *notificationService.NotificationService
	triggerMu       sync.RWMutex
	triggerOrders   map[string][]model.PerpetualTriggerOrder
}

// NewPerpetualOrderService 创建永续合约订单服务及其依赖。
func NewPerpetualOrderService(
	orderRepo *repo.PerpetualOrderRepo,
	contractRepo *repo.PerpetualContractRepo,
	accountRepo *repo.PerpetualAccountRepo,
	positionRepo *repo.PerpetualPositionRepo,
	tradeRepo *repo.PerpetualTradeRepo,
	flowRepo *repo.PerpetualBalanceFlowRepo,
	triggerRepo *repo.PerpetualTriggerOrderRepo,
	insuranceRepo *repo.PerpetualInsuranceFundRepo,
	liquidationRepo *repo.PerpetualLiquidationEventRepo,
	wsManager *wsCore.Manager,
	notificationSvc *notificationService.NotificationService,
) *PerpetualOrderService {
	riskCenter := perpetualRiskCenter.NewService()
	service := &PerpetualOrderService{
		orderRepo:       orderRepo,
		contractRepo:    contractRepo,
		accountRepo:     accountRepo,
		positionRepo:    positionRepo,
		tradeRepo:       tradeRepo,
		flowRepo:        flowRepo,
		triggerRepo:     triggerRepo,
		insuranceRepo:   insuranceRepo,
		liquidationRepo: liquidationRepo,
		orderCenter: perpetualOrderCenter.NewService(
			orderRepo,
			contractRepo,
			riskCenter,
			perpetualEngine.DefaultEngine,
		),
		riskCenter:      riskCenter,
		wsManager:       wsManager,
		notificationSvc: notificationSvc,
		triggerOrders:   make(map[string][]model.PerpetualTriggerOrder),
	}
	service.reloadWaitingTriggerOrders()
	return service
}

// SetMarketService 注入已初始化的永续行情服务，用于成交后推送 ticker。
func (s *PerpetualOrderService) SetMarketService(marketSvc *PerpetualMarketService) {
	s.marketSvc = marketSvc
}

// OpenOrders 查询用户当前委托。
func (s *PerpetualOrderService) OpenOrders(userID uint64, symbol string) ([]model.PerpetualOrder, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	return s.orderCenter.OpenOrders(userID, symbol)
}

// HistoryOrders 查询用户历史委托。
func (s *PerpetualOrderService) HistoryOrders(userID uint64, symbol string) ([]model.PerpetualOrder, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	return s.orderCenter.HistoryOrders(userID, symbol)
}

// EstimateRisk 预估下单风险（保证金、强平价等），不落库。
func (s *PerpetualOrderService) EstimateRisk(req PerpetualCreateOrderRequest, markPrice float64) (*PerpetualRiskEstimate, error) {
	req = normalizePerpetualOrderRequest(req)
	contract, err := s.validateOrderRequest(req, markPrice)
	if err != nil {
		return nil, err
	}
	estimate, err := s.riskCenter.EstimateOrder(contract, toRiskEstimateRequest(req), markPrice)
	if err != nil {
		return nil, err
	}
	return toLegacyRiskEstimate(estimate), nil
}

// CreateOrder 创建永续合约订单。
// 完整流程：校验请求、规整单向持仓意图、风控预估、构建订单，再在事务内冻结保证金、提交撮合并结算成交。
func (s *PerpetualOrderService) CreateOrder(userID uint64, req PerpetualCreateOrderRequest, markPrice float64) (*model.PerpetualOrder, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	req = normalizePerpetualOrderRequest(req)

	// 单向持仓反手：开仓数量超过反向持仓时，先全平反向持仓，再用剩余数量反向开仓，
	// 保证"开多/开空"始终能下单，最终净持仓即用户选择的方向。
	if !req.ReduceOnly {
		if reversed, order, rerr := s.tryReversePosition(userID, req, markPrice); reversed {
			return order, rerr
		}
	}

	contract, err := s.validateOrderRequest(req, markPrice)
	if err != nil {
		return nil, err
	}
	req, err = s.normalizeSinglePositionIntent(userID, req)
	if err != nil {
		return nil, err
	}
	if err := s.validatePositionIntent(userID, req); err != nil {
		return nil, err
	}
	centerEstimate, err := s.riskCenter.EstimateOrder(contract, toRiskEstimateRequest(req), markPrice)
	if err != nil {
		return nil, err
	}
	order, err := s.orderCenter.BuildOrder(userID, toOrderCenterCreateRequest(contract.Symbol, req), centerEstimate)
	if err != nil {
		return nil, err
	}
	estimate := toLegacyRiskEstimate(centerEstimate)
	affectedUsers := map[uint64]bool{userID: true}

	err = s.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
		account, err := s.accountRepo.GetOrCreateTx(tx, userID, contract.SettleCoin)
		if err != nil {
			return err
		}
		if !req.ReduceOnly {
			// 非平仓单需要预先冻结初始保证金与预估手续费，taker 还要额外预留吃单成本。
			estimatedFee := s.calcTradeFee(contract, estimate.Notional, false)
			if account.AvailableMargin < estimate.InitialMargin+estimatedFee {
				return errors.New("perpetual available margin insufficient for margin and fee")
			}
			if err := s.accountRepo.FreezeMarginTx(tx, userID, estimate.InitialMargin); err != nil {
				return err
			}
		}
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		result, err := s.orderCenter.SubmitToEngineTx(tx, order)
		if err != nil {
			return err
		}
		if req.Type == model.PerpetualOrderTypeMarket && len(result.Trades) == 0 {
			return errors.New("永续市价单未能成交：对手盘深度不足")
		}
		if err := s.settleEngineTradesTx(tx, contract, result.Trades, result.MakerOrders, affectedUsers); err != nil {
			return err
		}
		if req.Type == model.PerpetualOrderTypeMarket && !order.ReduceOnly {
			return s.releaseMarketUnfilledMarginTx(tx, contract, order)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// 每个订单成交后只给下单用户发一条汇总成交通知（bot 不发），避免逐笔成交刷屏。
	if order.DealAmount > 0 && !isPerpetualSimUser(userID) {
		s.notifyPerpetualOrderFilled(order)
	}
	s.pushPerpetualOrderUpdate(userID, order)
	s.pushPerpetualDepth(contract.Symbol)
	s.pushPerpetualUserRefresh(affectedUsers, contract.Symbol, "order")
	s.reloadWaitingTriggerOrdersForSymbol(contract.Symbol)
	triggerPrice := markPrice
	if order.DealAmount > 0 {
		triggerPrice = order.DealValue / order.DealAmount
	}
	if triggerPrice > 0 {
		s.CheckAndTriggerOrders(contract.Symbol, triggerPrice)
	}
	return order, nil
}

// ReloadOpenLimitOrdersToEngine 服务启动时把数据库中未完成的限价单恢复到内存撮合引擎。
func (s *PerpetualOrderService) ReloadOpenLimitOrdersToEngine() error {
	var orders []model.PerpetualOrder
	err := s.orderRepo.DB().
		Where("type = ? AND status IN ?", model.PerpetualOrderTypeLimit, []model.PerpetualOrderStatus{
			model.PerpetualOrderStatusWaiting,
			model.PerpetualOrderStatusPartial,
			model.PerpetualOrderStatus(8),
			model.PerpetualOrderStatus(9),
		}).
		Order("created_at ASC, id ASC").
		Find(&orders).Error
	if err != nil {
		return err
	}

	contractCache := make(map[string]*model.PerpetualContract)
	for _, item := range orders {
		orderID := item.ID
		if orderID == 0 {
			continue
		}
		err := s.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
			var order model.PerpetualOrder
			if err := tx.First(&order, orderID).Error; err != nil {
				return err
			}
			if order.Type != model.PerpetualOrderTypeLimit || !isReloadablePerpetualStatus(order.Status) || order.RemainingAmount() <= 0 {
				return nil
			}
			contract := contractCache[order.Symbol]
			if contract == nil {
				nextContract, err := s.contractRepo.GetBySymbol(order.Symbol)
				if err != nil {
					return err
				}
				contract = nextContract
				contractCache[order.Symbol] = contract
			}
			result, err := s.orderCenter.SubmitToEngineTx(tx, &order)
			if err != nil {
				return err
			}
			affectedUsers := map[uint64]bool{order.UserID: true}
			return s.settleEngineTradesTx(tx, contract, result.Trades, result.MakerOrders, affectedUsers)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// isReloadablePerpetualStatus 判断订单状态是否可恢复到内存订单簿。
func isReloadablePerpetualStatus(status model.PerpetualOrderStatus) bool {
	return status == model.PerpetualOrderStatusWaiting ||
		status == model.PerpetualOrderStatusPartial ||
		status == model.PerpetualOrderStatus(8) ||
		status == model.PerpetualOrderStatus(9)
}

// tryReversePosition 处理单向持仓模式下的反手下单。
// 当开仓数量超过反向持仓时：先全平反向持仓，再用剩余数量反向开仓。
// 返回 reversed=true 表示本次下单已由反手流程接管，调用方应直接返回其结果。
// 递归安全：拆出的平仓单 ReduceOnly=true 不会再进入反手；开仓单执行时反向持仓已清空。
func (s *PerpetualOrderService) tryReversePosition(userID uint64, req PerpetualCreateOrderRequest, markPrice float64) (bool, *model.PerpetualOrder, error) {
	oppositeSide := oppositePerpetualPositionSide(req.PositionSide)
	if oppositeSide == "" {
		return false, nil, nil
	}
	oppositePos, err := s.getActivePosition(userID, req.Symbol, oppositeSide)
	if err != nil {
		return false, nil, err
	}
	if oppositePos == nil || oppositePos.Amount <= 0 {
		return false, nil, nil // 无反向持仓，按普通开仓处理
	}
	if req.Amount <= oppositePos.Amount+1e-9 {
		return false, nil, nil // 数量不超过反向持仓，交给 normalizeSinglePositionIntent 按平仓处理
	}

	// 第一步：全平反向持仓。
	closeReq := req
	closeReq.PositionSide = oppositeSide
	closeReq.ReduceOnly = true
	closeReq.Amount = oppositePos.Amount
	closeOrder, err := s.CreateOrder(userID, closeReq, markPrice)
	if err != nil {
		return true, nil, err
	}

	// 平仓若未完全成交（盘口深度不足），不再反向开仓，避免剩余开仓单又被转成平仓。
	if stillOpp, _ := s.getActivePosition(userID, req.Symbol, oppositeSide); stillOpp != nil && stillOpp.Amount > 0 {
		return true, closeOrder, nil
	}

	// 第二步：用剩余数量反向开仓。
	openReq := req
	openReq.ReduceOnly = false
	openReq.Amount = req.Amount - oppositePos.Amount
	openOrder, err := s.CreateOrder(userID, openReq, markPrice)
	if err != nil {
		// 反向开仓的尾量过小或保证金不足时，保留已完成的平仓结果，不阻塞用户。
		return true, closeOrder, nil
	}
	return true, openOrder, nil
}

// normalizeSinglePositionIntent 规整单向持仓模式下的下单意图。
// 单向持仓时，与持仓方向相反的下单会被转换为对该持仓的平仓（ReduceOnly）。
func (s *PerpetualOrderService) normalizeSinglePositionIntent(userID uint64, req PerpetualCreateOrderRequest) (PerpetualCreateOrderRequest, error) {
	if req.ReduceOnly {
		return req, nil
	}
	oppositeSide := oppositePerpetualPositionSide(req.PositionSide)
	if oppositeSide == "" {
		return req, nil
	}
	oppositePosition, err := s.getActivePosition(userID, req.Symbol, oppositeSide)
	if err != nil {
		return req, err
	}
	if oppositePosition == nil || oppositePosition.Amount <= 0 {
		return req, nil
	}
	if req.Amount > oppositePosition.Amount+1e-9 {
		return req, errors.New("平仓数量超过反向持仓可平数量")
	}
	req.ReduceOnly = true
	req.PositionSide = oppositeSide
	req.MarginMode = oppositePosition.MarginMode
	req.Leverage = oppositePosition.Leverage
	return req, nil
}

// getActivePosition 查询用户在指定交易对和方向上的有效持仓。
func (s *PerpetualOrderService) getActivePosition(userID uint64, symbol string, side model.PerpetualPositionSide) (*model.PerpetualPosition, error) {
	position, err := s.positionRepo.GetOne(userID, symbol, side)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if position == nil || position.Amount <= 1e-9 {
		return nil, nil
	}
	return position, nil
}

// oppositePerpetualPositionSide 返回与给定持仓方向相反的方向。
func oppositePerpetualPositionSide(side model.PerpetualPositionSide) model.PerpetualPositionSide {
	if side == model.PerpetualPositionSideLong {
		return model.PerpetualPositionSideShort
	}
	if side == model.PerpetualPositionSideShort {
		return model.PerpetualPositionSideLong
	}
	return ""
}

// CancelOrder 撤销永续合约委托。
// 校验订单归属与状态后，从内存订单簿移除并退还冻结保证金，同时推送盘口和用户数据刷新。
func (s *PerpetualOrderService) CancelOrder(userID uint64, orderID uint) (*model.PerpetualOrder, error) {
	if userID == 0 || orderID == 0 {
		return nil, errors.New("order identity required")
	}

	var canceled model.PerpetualOrder
	affectedUsers := map[uint64]bool{userID: true}
	err := s.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
		var order model.PerpetualOrder
		if err := tx.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
			return err
		}
		contract, err := s.contractRepo.GetBySymbol(order.Symbol)
		if err != nil {
			return errors.New("perpetual contract not found")
		}
		if !order.IsOpen() {
			return errors.New("order is not cancelable")
		}
		if order.Type == model.PerpetualOrderTypeLimit && order.RemainingAmount() > 0 {
			if err := s.orderCenter.CancelFromEngineTx(tx, &order); err != nil {
				return err
			}
		} else {
			order.Status = model.PerpetualOrderStatusCanceled
			if err := tx.Save(&order).Error; err != nil {
				return err
			}
		}

		releaseMargin := s.calcRemainingFrozenMargin(&order)
		if !order.ReduceOnly {
			if err := s.accountRepo.ReleaseFrozenMarginTx(tx, order.UserID, releaseMargin); err != nil {
				return err
			}
			if err := s.flowRepo.CreateTx(tx, &model.PerpetualBalanceFlow{
				UserID:     order.UserID,
				Symbol:     order.Symbol,
				SettleCoin: contract.SettleCoin,
				FlowType:   model.PerpetualFlowMarginRelease,
				Amount:     releaseMargin,
				RefType:    "order",
				RefID:      order.ID,
				Remark:     "撤单释放预冻结保证金",
			}); err != nil {
				return err
			}
		}
		canceled = order
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.pushPerpetualOrderUpdate(userID, &canceled)
	s.pushPerpetualDepth(canceled.Symbol)
	s.pushPerpetualUserRefresh(affectedUsers, canceled.Symbol, "cancel")
	return &canceled, nil
}

// settleEngineTradesTx 在事务中结算撮合产生的成交。
// 逐笔写入成交、更新双方订单与持仓、计算手续费与已实现盈亏，并推送成交与盘口。
func (s *PerpetualOrderService) settleEngineTradesTx(
	tx *gorm.DB,
	contract *model.PerpetualContract,
	trades []*engineModel.Trade,
	makerOrders []*engineModel.Order,
	affectedUsers map[uint64]bool,
) error {
	makerIDs := make(map[uint]bool, len(makerOrders))
	for _, makerEngineOrder := range makerOrders {
		if makerEngineOrder == nil {
			continue
		}
		var makerOrder model.PerpetualOrder
		if err := tx.First(&makerOrder, makerEngineOrder.ID).Error; err != nil {
			return err
		}
		makerOrder.DealAmount = makerEngineOrder.DealAmount
		makerOrder.DealValue = makerEngineOrder.DealTotal
		makerOrder.Status = model.PerpetualOrderStatus(makerEngineOrder.Status)
		if err := tx.Save(&makerOrder).Error; err != nil {
			return err
		}
		makerIDs[makerOrder.ID] = true
		affectedUsers[makerOrder.UserID] = true
	}

	for _, trade := range trades {
		if trade == nil || trade.Amount <= 0 || trade.Total <= 0 {
			continue
		}
		buyFee := s.calcTradeFee(contract, trade.Total, makerIDs[trade.BuyID])
		sellFee := s.calcTradeFee(contract, trade.Total, makerIDs[trade.SellID])
		item := &model.PerpetualTrade{
			Symbol:      trade.Symbol,
			Side:        string(trade.Side),
			Price:       trade.Price,
			Amount:      trade.Amount,
			Notional:    trade.Total,
			BuyOrderID:  trade.BuyID,
			SellOrderID: trade.SellID,
			BuyerID:     trade.BuyerID,
			SellerID:    trade.SellerID,
			Fee:         buyFee + sellFee,
		}
		if err := s.tradeRepo.CreateTx(tx, item); err != nil {
			return err
		}
		s.pushPerpetualTrade(item)
		// 成交通知按"每个订单一条"在下单流程末尾统一发送，这里不再逐笔成交发通知，
		// 避免一个市价单吃掉多档做市挂单时给用户刷出大量通知。

		if trade.BuyerID > 0 {
			affectedUsers[trade.BuyerID] = true
		}
		if trade.SellerID > 0 {
			affectedUsers[trade.SellerID] = true
		}

		if err := s.settleMatchedOrderTx(tx, contract, trade.BuyID, trade.Price, trade.Amount, buyFee); err != nil {
			return err
		}
		if err := s.settleMatchedOrderTx(tx, contract, trade.SellID, trade.Price, trade.Amount, sellFee); err != nil {
			return err
		}
	}
	return nil
}

// settleMatchedOrderTx 在事务中结算单笔撮合订单，按 ReduceOnly 区分开仓与平仓。
func (s *PerpetualOrderService) settleMatchedOrderTx(
	tx *gorm.DB,
	contract *model.PerpetualContract,
	orderID uint,
	price float64,
	amount float64,
	fee float64,
) error {
	if orderID == 0 || amount <= 0 || price <= 0 {
		return nil
	}

	var order model.PerpetualOrder
	if err := tx.First(&order, orderID).Error; err != nil {
		return err
	}
	if order.ReduceOnly {
		return s.settleMatchedOrderCloseTx(tx, contract, &order, price, amount, fee)
	}
	return s.settleMatchedOrderOpenTx(tx, contract, &order, price, amount, fee)
}

// settleMatchedOrderOpenTx 结算开仓成交：更新持仓均价、数量、保证金，并刷新强平价。
func (s *PerpetualOrderService) settleMatchedOrderOpenTx(
	tx *gorm.DB,
	contract *model.PerpetualContract,
	order *model.PerpetualOrder,
	price float64,
	amount float64,
	fee float64,
) error {
	fillNotional := price * amount
	fillMargin := 0.0
	if order.Amount > 0 {
		fillMargin = order.Margin * amount / order.Amount
	}
	if fillMargin <= 0 && order.Leverage > 0 {
		fillMargin = fillNotional / float64(order.Leverage)
	}

	position, err := s.positionRepo.GetOneTx(tx, order.UserID, order.Symbol, order.PositionSide)
	if err != nil {
		return err
	}
	if position == nil {
		position = &model.PerpetualPosition{
			UserID:            order.UserID,
			Symbol:            order.Symbol,
			PositionSide:      order.PositionSide,
			MarginMode:        order.MarginMode,
			Leverage:          order.Leverage,
			Amount:            amount,
			EntryPrice:        price,
			MarkPrice:         price,
			PositionNotional:  fillNotional,
			PositionMargin:    fillMargin,
			MaintenanceMargin: fillNotional * contract.MaintenanceMarginRate,
		}
		position.Leverage = CalcPerpetualEffectiveLeverage(position.PositionNotional, position.PositionMargin)
		position.LiquidationPrice = CalcPerpetualLiquidationPriceByMargin(position.EntryPrice, position.Amount, position.PositionMargin, position.MaintenanceMargin, position.PositionSide)
	} else if position.Amount <= 0 {
		// 持仓不存在时按 user_id + symbol + position_side 新建一条持仓记录。
		position.MarginMode = order.MarginMode
		position.Leverage = order.Leverage
		position.Amount = amount
		position.EntryPrice = price
		position.MarkPrice = price
		position.PositionNotional = fillNotional
		position.PositionMargin = fillMargin
		position.MaintenanceMargin = fillNotional * contract.MaintenanceMarginRate
		position.RealizedPnl = 0
		position.UnrealizedPnl = 0
		position.LiquidationPrice = CalcPerpetualLiquidationPriceByMargin(position.EntryPrice, position.Amount, position.PositionMargin, position.MaintenanceMargin, position.PositionSide)
	} else {
		oldNotional := position.EntryPrice * position.Amount
		newAmount := position.Amount + amount
		if newAmount <= 0 {
			return errors.New("invalid position amount")
		}
		position.EntryPrice = (oldNotional + fillNotional) / newAmount
		position.Amount = newAmount
		position.MarkPrice = price
		position.PositionNotional = position.EntryPrice * position.Amount
		position.PositionMargin += fillMargin
		position.MaintenanceMargin = position.PositionNotional * contract.MaintenanceMarginRate
		position.Leverage = CalcPerpetualEffectiveLeverage(position.PositionNotional, position.PositionMargin)
		position.LiquidationPrice = CalcPerpetualLiquidationPriceByMargin(position.EntryPrice, position.Amount, position.PositionMargin, position.MaintenanceMargin, position.PositionSide)
		position.UnrealizedPnl = CalcPerpetualUnrealizedPnl(position.PositionSide, position.EntryPrice, position.MarkPrice, position.Amount)
	}

	if err := s.accountRepo.MoveFrozenToPositionTx(tx, order.UserID, fillMargin); err != nil {
		return err
	}
	if err := s.positionRepo.SaveTx(tx, position); err != nil {
		return err
	}
	if err := s.createTriggerOrdersForFillTx(tx, order, price, amount); err != nil {
		return err
	}
	order.Fee += fee
	if err := tx.Save(order).Error; err != nil {
		return err
	}
	if err := s.accountRepo.ChargeFeeTx(tx, order.UserID, fee); err != nil {
		return err
	}
	if err := s.flowRepo.CreateTx(tx, &model.PerpetualBalanceFlow{
		UserID:     order.UserID,
		Symbol:     order.Symbol,
		SettleCoin: contract.SettleCoin,
		FlowType:   model.PerpetualFlowMarginFreeze,
		Amount:     -fillMargin,
		RefType:    "trade",
		RefID:      order.ID,
		Remark:     "限价开仓成交，冻结保证金转为持仓保证金",
	}); err != nil {
		return err
	}
	return s.createFeeFlowTx(tx, contract, order, fee, "限价开仓成交手续费")
}

// settleMatchedOrderCloseTx 结算平仓成交：扣减持仓、释放保证金、计算并入账已实现盈亏。
func (s *PerpetualOrderService) settleMatchedOrderCloseTx(
	tx *gorm.DB,
	contract *model.PerpetualContract,
	order *model.PerpetualOrder,
	price float64,
	amount float64,
	fee float64,
) error {
	position, err := s.positionRepo.GetOneTx(tx, order.UserID, order.Symbol, order.PositionSide)
	if err != nil {
		return err
	}
	if position == nil || position.Amount+1e-9 < amount {
		return errors.New("position amount insufficient")
	}

	settlement, err := CalcPerpetualCloseSettlement(position, price, amount)
	if err != nil {
		return err
	}
	releasedMargin := settlement.ReleasedMargin
	realizedPnl := settlement.RealizedPnl

	position.Amount = settlement.RemainingAmount
	position.RealizedPnl += realizedPnl
	position.MarkPrice = settlement.RemainingMarkPrice
	if settlement.PositionFullyClosed {
		// 全平：先取消该方向的触发单，再物理删除持仓记录（主流做法，保持持仓表干净）。
		// 已实现盈亏与释放保证金已通过下方资金流水入账，不依赖持仓行保留。
		if s.triggerRepo != nil {
			if err := s.triggerRepo.CancelByPositionTx(tx, order.UserID, order.Symbol, order.PositionSide); err != nil {
				return err
			}
		}
		if err := s.positionRepo.DeleteTx(tx, position); err != nil {
			return err
		}
	} else {
		position.PositionMargin = settlement.RemainingMargin
		position.PositionNotional = settlement.RemainingNotional
		position.MaintenanceMargin = settlement.MaintenanceMargin
		position.UnrealizedPnl = settlement.UnrealizedPnl
		position.LiquidationPrice = settlement.LiquidationPrice
		position.Leverage = settlement.EffectiveLeverage
		if err := s.positionRepo.SaveTx(tx, position); err != nil {
			return err
		}
	}

	order.Fee += fee
	if err := tx.Save(order).Error; err != nil {
		return err
	}
	if err := s.accountRepo.SettleCloseTx(tx, order.UserID, releasedMargin, realizedPnl, fee); err != nil {
		return err
	}
	if err := s.flowRepo.CreateTx(tx, &model.PerpetualBalanceFlow{
		UserID:     order.UserID,
		Symbol:     order.Symbol,
		SettleCoin: contract.SettleCoin,
		FlowType:   model.PerpetualFlowMarginRelease,
		Amount:     releasedMargin,
		RefType:    "trade",
		RefID:      order.ID,
		Remark:     "平仓成交，释放对应持仓保证金",
	}); err != nil {
		return err
	}
	if err := s.flowRepo.CreateTx(tx, &model.PerpetualBalanceFlow{
		UserID:     order.UserID,
		Symbol:     order.Symbol,
		SettleCoin: contract.SettleCoin,
		FlowType:   model.PerpetualFlowRealizedPnl,
		Amount:     realizedPnl,
		RefType:    "trade",
		RefID:      order.ID,
		Remark:     "平仓成交，结算已实现盈亏",
	}); err != nil {
		return err
	}
	return s.createFeeFlowTx(tx, contract, order, fee, "平仓成交手续费")
}

// createTriggerOrdersForFillTx 成交后根据下单携带的止盈止损价创建触发单。
func (s *PerpetualOrderService) createTriggerOrdersForFillTx(tx *gorm.DB, order *model.PerpetualOrder, entryPrice float64, amount float64) error {
	if s.triggerRepo == nil || order == nil || order.ReduceOnly || amount <= 0 {
		return nil
	}
	if order.TakeProfitPrice > 0 && isValidTriggerPrice(order.PositionSide, model.PerpetualTriggerTakeProfit, entryPrice, order.TakeProfitPrice) {
		if err := s.triggerRepo.CreateTx(tx, &model.PerpetualTriggerOrder{
			UserID:        order.UserID,
			Symbol:        order.Symbol,
			PositionSide:  order.PositionSide,
			TriggerType:   model.PerpetualTriggerTakeProfit,
			TriggerPrice:  order.TakeProfitPrice,
			Amount:        amount,
			SourceOrderID: order.ID,
			Status:        model.PerpetualTriggerStatusWaiting,
			Remark:        "开仓成交后生成止盈条件单",
		}); err != nil {
			return err
		}
	}
	if order.StopLossPrice > 0 && isValidTriggerPrice(order.PositionSide, model.PerpetualTriggerStopLoss, entryPrice, order.StopLossPrice) {
		if err := s.triggerRepo.CreateTx(tx, &model.PerpetualTriggerOrder{
			UserID:        order.UserID,
			Symbol:        order.Symbol,
			PositionSide:  order.PositionSide,
			TriggerType:   model.PerpetualTriggerStopLoss,
			TriggerPrice:  order.StopLossPrice,
			Amount:        amount,
			SourceOrderID: order.ID,
			Status:        model.PerpetualTriggerStatusWaiting,
			Remark:        "开仓成交后生成止损条件单",
		}); err != nil {
			return err
		}
	}
	return nil
}

// reloadWaitingTriggerOrders 启动时把数据库中等待触发的触发单加载到内存索引。
func (s *PerpetualOrderService) reloadWaitingTriggerOrders() {
	if s.triggerRepo == nil {
		return
	}
	list, err := s.triggerRepo.ListWaiting()
	if err != nil {
		return
	}
	next := make(map[string][]model.PerpetualTriggerOrder)
	for _, item := range list {
		if item.Symbol == "" {
			continue
		}
		next[item.Symbol] = append(next[item.Symbol], item)
	}
	s.triggerMu.Lock()
	s.triggerOrders = next
	s.triggerMu.Unlock()
}

// reloadWaitingTriggerOrdersForSymbol 按交易对重新加载等待触发的触发单到内存。
func (s *PerpetualOrderService) reloadWaitingTriggerOrdersForSymbol(symbol string) {
	if s.triggerRepo == nil || symbol == "" {
		return
	}
	list, err := s.triggerRepo.ListWaitingBySymbol(symbol)
	if err != nil {
		return
	}
	s.triggerMu.Lock()
	s.triggerOrders[symbol] = append([]model.PerpetualTriggerOrder(nil), list...)
	s.triggerMu.Unlock()
}

// snapshotWaitingTriggerOrders 复制内存中等待触发的触发单快照，避免持锁执行回调。
func (s *PerpetualOrderService) snapshotWaitingTriggerOrders(symbol string) []model.PerpetualTriggerOrder {
	s.triggerMu.RLock()
	defer s.triggerMu.RUnlock()
	list := s.triggerOrders[symbol]
	return append([]model.PerpetualTriggerOrder(nil), list...)
}

// CheckAndTriggerOrders 根据最新标记价检查并触发满足条件的止盈止损单。
func (s *PerpetualOrderService) CheckAndTriggerOrders(symbol string, price float64) {
	if s.triggerRepo == nil || symbol == "" || price <= 0 {
		return
	}
	list := s.snapshotWaitingTriggerOrders(symbol)
	for _, trigger := range list {
		if !shouldTriggerPerpetualOrder(trigger, price) {
			continue
		}
		claimed := false
		if err := s.triggerRepo.DB().Transaction(func(tx *gorm.DB) error {
			nextClaimed, err := s.triggerRepo.ClaimTriggeredTx(tx, trigger.ID, price)
			claimed = nextClaimed
			return err
		}); err != nil {
			continue
		}
		if !claimed {
			s.reloadWaitingTriggerOrdersForSymbol(symbol)
			continue
		}
		s.reloadWaitingTriggerOrdersForSymbol(symbol)
		order, err := s.createTriggeredCloseOrder(&trigger, price)
		if err != nil || order == nil || order.ID == 0 {
			_ = s.triggerRepo.DB().Transaction(func(tx *gorm.DB) error {
				return s.triggerRepo.RestoreWaitingTx(tx, trigger.ID)
			})
			s.reloadWaitingTriggerOrdersForSymbol(symbol)
			continue
		}
		_ = s.triggerRepo.DB().Transaction(func(tx *gorm.DB) error {
			return s.triggerRepo.SetTriggerOrderIDTx(tx, trigger.ID, order.ID)
		})
		s.reloadWaitingTriggerOrdersForSymbol(symbol)
	}
}

// UpdateMarkPriceAndTrigger 使用最新标记价格刷新持仓风控，并检查止盈止损条件单。
// 标记价格是永续合约风控口径，未实现盈亏、强平距离、止盈止损触发都应统一使用它。
func (s *PerpetualOrderService) UpdateMarkPriceAndTrigger(symbol string, markPrice float64) error {
	if symbol == "" || markPrice <= 0 || s.positionRepo == nil {
		return nil
	}
	positions, err := s.positionRepo.ListActiveBySymbol(symbol)
	if err != nil {
		return err
	}
	affectedUsers := make(map[uint64]bool)
	liquidationPositions := make([]model.PerpetualPosition, 0)
	for i := range positions {
		position := positions[i]
		position.MarkPrice = markPrice
		position.PositionNotional = position.EntryPrice * position.Amount
		position.UnrealizedPnl = CalcPerpetualUnrealizedPnl(position.PositionSide, position.EntryPrice, markPrice, position.Amount)
		position.Leverage = CalcPerpetualEffectiveLeverage(position.PositionNotional, position.PositionMargin)
		position.LiquidationPrice = CalcPerpetualLiquidationPriceByMargin(position.EntryPrice, position.Amount, position.PositionMargin, position.MaintenanceMargin, position.PositionSide)
		if err := s.positionRepo.Save(&position); err != nil {
			return err
		}
		affectedUsers[position.UserID] = true
		if isPerpetualPositionLiquidatable(position, markPrice) {
			liquidationPositions = append(liquidationPositions, position)
		}
	}
	for i := range liquidationPositions {
		if err := s.liquidatePosition(liquidationPositions[i], markPrice); err != nil {
			return err
		}
		affectedUsers[liquidationPositions[i].UserID] = true
	}
	if len(affectedUsers) > 0 {
		s.pushPerpetualUserRefresh(affectedUsers, symbol, "mark_price")
	}
	s.CheckAndTriggerOrders(symbol, markPrice)
	return nil
}

// createTriggeredCloseOrder 触发后按市价创建对应的平仓委托。
func (s *PerpetualOrderService) createTriggeredCloseOrder(trigger *model.PerpetualTriggerOrder, price float64) (*model.PerpetualOrder, error) {
	if trigger == nil {
		return nil, errors.New("trigger order required")
	}
	position, err := s.positionRepo.GetOne(trigger.UserID, trigger.Symbol, trigger.PositionSide)
	if err != nil {
		return nil, err
	}
	if position == nil || position.Amount <= 0 {
		return nil, errors.New("position not found")
	}
	side := model.PerpetualOrderSideSell
	if trigger.PositionSide == model.PerpetualPositionSideShort {
		side = model.PerpetualOrderSideBuy
	}
	return s.CreateOrder(trigger.UserID, PerpetualCreateOrderRequest{
		Symbol:       trigger.Symbol,
		Side:         side,
		Type:         model.PerpetualOrderTypeMarket,
		PositionSide: trigger.PositionSide,
		MarginMode:   position.MarginMode,
		ReduceOnly:   true,
		Price:        0,
		Amount:       trigger.Amount,
		Leverage:     position.Leverage,
	}, price)
}

// liquidatePosition 对已经触发强平价的仓位执行系统强平。
// 强平复用只减仓市价平仓链路，保证仓位、账户、成交、资金流水和消息推送保持同一套结算逻辑。
func (s *PerpetualOrderService) liquidatePosition(position model.PerpetualPosition, markPrice float64) error {
	if position.UserID == 0 || position.Symbol == "" || position.Amount <= 0 || markPrice <= 0 {
		return nil
	}
	contract, err := s.contractRepo.GetBySymbol(position.Symbol)
	if err != nil {
		return err
	}
	insuranceCover := s.calcLiquidationInsuranceCover(contract, position, markPrice)
	settlement, err := CalcPerpetualCloseSettlement(&position, markPrice, position.Amount)
	if err != nil {
		return err
	}
	side := model.PerpetualOrderSideSell
	if position.PositionSide == model.PerpetualPositionSideShort {
		side = model.PerpetualOrderSideBuy
	}
	order, err := s.CreateOrder(position.UserID, PerpetualCreateOrderRequest{
		Symbol:       position.Symbol,
		Side:         side,
		Type:         model.PerpetualOrderTypeMarket,
		PositionSide: position.PositionSide,
		MarginMode:   position.MarginMode,
		ReduceOnly:   true,
		Price:        0,
		Amount:       position.Amount,
		Leverage:     position.Leverage,
	}, markPrice)
	if err != nil {
		return err
	}
	if err := s.applyLiquidationInsuranceCover(contract, position, order, insuranceCover); err != nil {
		return err
	}
	if err := s.recordLiquidationEvent(contract, position, order, markPrice, insuranceCover, settlement); err != nil {
		return err
	}
	s.createLiquidationNotification(position, order, markPrice)
	return nil
}

// recordLiquidationEvent 记录系统强平事件。
// 强平事件是风控审计的核心事实表，风险中心会直接读取它统计今日强平数量和最近强平明细。
func (s *PerpetualOrderService) recordLiquidationEvent(
	contract *model.PerpetualContract,
	position model.PerpetualPosition,
	order *model.PerpetualOrder,
	markPrice float64,
	insuranceCover float64,
	settlement *PerpetualCloseSettlement,
) error {
	if s.liquidationRepo == nil || contract == nil || order == nil || settlement == nil {
		return nil
	}
	closePrice := markPrice
	if order.DealAmount > 0 && order.DealValue > 0 {
		closePrice = order.DealValue / order.DealAmount
	}
	event := &model.PerpetualLiquidationEvent{
		UserID:         position.UserID,
		Symbol:         position.Symbol,
		PositionSide:   position.PositionSide,
		MarginMode:     position.MarginMode,
		Leverage:       position.Leverage,
		TriggerPrice:   position.LiquidationPrice,
		MarkPrice:      markPrice,
		EntryPrice:     position.EntryPrice,
		Amount:         position.Amount,
		ClosePrice:     closePrice,
		CloseOrderID:   order.ID,
		PositionMargin: position.PositionMargin,
		ReleasedMargin: settlement.ReleasedMargin,
		RealizedPnl:    settlement.RealizedPnl,
		Fee:            order.Fee,
		InsuranceCover: insuranceCover,
		Status:         model.PerpetualLiquidationStatusCompleted,
		TriggeredAt:    time.Now(),
		Remark:         fmt.Sprintf("%s 强平 %.8f %s，标记价格 %.8f", position.Symbol, position.Amount, contract.BaseCoin, markPrice),
	}
	return s.liquidationRepo.Create(event)
}

// createLiquidationNotification 创建强平风险消息。
// 该消息用于让用户在消息中心明确知道仓位是因为标记价格触达强平价而被系统平仓。
func (s *PerpetualOrderService) createLiquidationNotification(position model.PerpetualPosition, order *model.PerpetualOrder, markPrice float64) {
	if s.notificationSvc == nil || position.UserID == 0 {
		return
	}
	sideText := "多仓"
	if position.PositionSide == model.PerpetualPositionSideShort {
		sideText = "空仓"
	}
	var orderID uint
	if order != nil {
		orderID = order.ID
	}
	_, _ = s.notificationSvc.Create(notificationService.CreateNotificationRequest{
		UserID:  position.UserID,
		Type:    notificationModel.NotificationTypeRisk,
		Level:   notificationModel.NotificationLevelError,
		Title:   "永续合约触发强平",
		Content: fmt.Sprintf("%s %s 标记价格 %.8f 已触达强平价 %.8f，系统已按市价只减仓平仓。", position.Symbol, sideText, markPrice, position.LiquidationPrice),
		BizType: "perpetual_liquidation",
		BizID:   orderID,
		Symbol:  position.Symbol,
	})
}

// isPerpetualPositionLiquidatable 判断仓位是否触发强平。
// 多仓标记价格低于等于强平价触发，空仓标记价格高于等于强平价触发；1x 无强平价时不触发。
func isPerpetualPositionLiquidatable(position model.PerpetualPosition, markPrice float64) bool {
	if position.Amount <= 0 || markPrice <= 0 || position.LiquidationPrice <= 0 {
		return false
	}
	if position.PositionSide == model.PerpetualPositionSideShort {
		return markPrice >= position.LiquidationPrice
	}
	return markPrice <= position.LiquidationPrice
}

// isValidTriggerPrice 校验触发价是否合法。
func isValidTriggerPrice(side model.PerpetualPositionSide, triggerType model.PerpetualTriggerType, entryPrice float64, triggerPrice float64) bool {
	if entryPrice <= 0 || triggerPrice <= 0 {
		return false
	}
	if side == model.PerpetualPositionSideShort {
		if triggerType == model.PerpetualTriggerTakeProfit {
			return triggerPrice < entryPrice
		}
		return triggerPrice > entryPrice
	}
	if triggerType == model.PerpetualTriggerTakeProfit {
		return triggerPrice > entryPrice
	}
	return triggerPrice < entryPrice
}

// shouldTriggerPerpetualOrder 判断给定标记价是否满足触发单的触发条件。
func shouldTriggerPerpetualOrder(trigger model.PerpetualTriggerOrder, price float64) bool {
	if price <= 0 || trigger.TriggerPrice <= 0 {
		return false
	}
	if trigger.PositionSide == model.PerpetualPositionSideShort {
		if trigger.TriggerType == model.PerpetualTriggerTakeProfit {
			return price <= trigger.TriggerPrice
		}
		return price >= trigger.TriggerPrice
	}
	if trigger.TriggerType == model.PerpetualTriggerTakeProfit {
		return price >= trigger.TriggerPrice
	}
	return price <= trigger.TriggerPrice
}

// releaseMarketUnfilledMarginTx 释放市价单未成交部分占用的保证金。
func (s *PerpetualOrderService) releaseMarketUnfilledMarginTx(tx *gorm.DB, contract *model.PerpetualContract, order *model.PerpetualOrder) error {
	releaseMargin := s.calcRemainingFrozenMargin(order)
	if releaseMargin <= 0 {
		return nil
	}
	if err := s.accountRepo.ReleaseFrozenMarginTx(tx, order.UserID, releaseMargin); err != nil {
		return err
	}
	return s.flowRepo.CreateTx(tx, &model.PerpetualBalanceFlow{
		UserID:     order.UserID,
		Symbol:     order.Symbol,
		SettleCoin: contract.SettleCoin,
		FlowType:   model.PerpetualFlowMarginRelease,
		Amount:     releaseMargin,
		RefType:    "order",
		RefID:      order.ID,
		Remark:     "市价委托未成交部分释放预冻结保证金",
	})
}

// executeMarketOpenTx 在事务中执行市价开仓。
func (s *PerpetualOrderService) executeMarketOpenTx(tx *gorm.DB, contract *model.PerpetualContract, order *model.PerpetualOrder, estimate *PerpetualRiskEstimate) error {
	if order.ReduceOnly {
		return errors.New("市价平仓应使用平仓结算流程")
	}
	position, err := s.positionRepo.GetOneTx(tx, order.UserID, order.Symbol, order.PositionSide)
	if err != nil {
		return err
	}

	if position == nil {
		position = &model.PerpetualPosition{
			UserID:            order.UserID,
			Symbol:            order.Symbol,
			PositionSide:      order.PositionSide,
			MarginMode:        order.MarginMode,
			Leverage:          order.Leverage,
			Amount:            order.Amount,
			EntryPrice:        estimate.EffectivePrice,
			MarkPrice:         estimate.EffectivePrice,
			PositionNotional:  estimate.Notional,
			PositionMargin:    estimate.InitialMargin,
			UnrealizedPnl:     0,
			MaintenanceMargin: estimate.MaintenanceMargin,
		}
		position.Leverage = CalcPerpetualEffectiveLeverage(position.PositionNotional, position.PositionMargin)
		position.LiquidationPrice = CalcPerpetualLiquidationPriceByMargin(position.EntryPrice, position.Amount, position.PositionMargin, position.MaintenanceMargin, position.PositionSide)
	} else {
		oldNotional := position.EntryPrice * position.Amount
		newAmount := position.Amount + order.Amount
		if newAmount <= 0 {
			return errors.New("invalid position amount")
		}
		position.EntryPrice = (oldNotional + estimate.Notional) / newAmount
		position.Amount = newAmount
		position.MarkPrice = estimate.EffectivePrice
		position.PositionNotional = position.EntryPrice * position.Amount
		position.PositionMargin += estimate.InitialMargin
		position.MaintenanceMargin = position.PositionNotional * contract.MaintenanceMarginRate
		position.Leverage = CalcPerpetualEffectiveLeverage(position.PositionNotional, position.PositionMargin)
		position.LiquidationPrice = CalcPerpetualLiquidationPriceByMargin(position.EntryPrice, position.Amount, position.PositionMargin, position.MaintenanceMargin, position.PositionSide)
		position.UnrealizedPnl = CalcPerpetualUnrealizedPnl(position.PositionSide, position.EntryPrice, position.MarkPrice, position.Amount)
	}

	order.DealAmount = order.Amount
	order.DealValue = estimate.Notional
	order.Status = model.PerpetualOrderStatusCompleted
	order.Fee = s.calcTradeFee(contract, estimate.Notional, false)

	trade := &model.PerpetualTrade{
		Symbol:   order.Symbol,
		Side:     string(model.PerpetualOrderSideBuy),
		Price:    estimate.EffectivePrice,
		Amount:   order.Amount,
		Notional: estimate.Notional,
		Fee:      order.Fee,
	}
	if order.PositionSide == model.PerpetualPositionSideLong {
		trade.BuyOrderID = order.ID
		trade.BuyerID = order.UserID
	} else {
		trade.Side = string(model.PerpetualOrderSideSell)
		trade.SellOrderID = order.ID
		trade.SellerID = order.UserID
	}

	if err := s.accountRepo.MoveFrozenToPositionTx(tx, order.UserID, estimate.InitialMargin); err != nil {
		return err
	}
	if err := s.positionRepo.SaveTx(tx, position); err != nil {
		return err
	}
	if err := s.tradeRepo.CreateTx(tx, trade); err != nil {
		return err
	}
	s.pushPerpetualTrade(trade)
	s.createPerpetualTradeNotifications(trade, order, nil)
	if err := s.accountRepo.ChargeFeeTx(tx, order.UserID, order.Fee); err != nil {
		return err
	}
	if err := s.createFeeFlowTx(tx, contract, order, order.Fee, "市价开仓成交手续费"); err != nil {
		return err
	}
	if err := s.flowRepo.CreateTx(tx, &model.PerpetualBalanceFlow{
		UserID:       order.UserID,
		Symbol:       order.Symbol,
		SettleCoin:   contract.SettleCoin,
		FlowType:     model.PerpetualFlowMarginFreeze,
		Amount:       -estimate.InitialMargin,
		BeforeAmount: 0,
		AfterAmount:  0,
		RefType:      "order",
		RefID:        order.ID,
		Remark:       "市价开仓成交，冻结保证金转为持仓保证金",
	}); err != nil {
		return err
	}
	return tx.Save(order).Error
}

// executeMarketCloseTx 在事务中执行市价平仓。
func (s *PerpetualOrderService) executeMarketCloseTx(tx *gorm.DB, contract *model.PerpetualContract, order *model.PerpetualOrder, closePrice float64) error {
	if !order.ReduceOnly {
		return errors.New("market close requires reduce only")
	}
	if closePrice <= 0 {
		return errors.New("close price required")
	}

	position, err := s.positionRepo.GetOneTx(tx, order.UserID, order.Symbol, order.PositionSide)
	if err != nil {
		return err
	}
	if position == nil || position.Amount+1e-9 < order.Amount {
		return errors.New("position amount insufficient")
	}

	notional := closePrice * order.Amount
	order.DealAmount = order.Amount
	order.DealValue = notional
	order.Status = model.PerpetualOrderStatusCompleted
	order.Fee = s.calcTradeFee(contract, notional, false)

	trade := &model.PerpetualTrade{
		Symbol:   order.Symbol,
		Side:     string(model.PerpetualOrderSideSell),
		Price:    closePrice,
		Amount:   order.Amount,
		Notional: notional,
		Fee:      order.Fee,
	}
	if order.PositionSide == model.PerpetualPositionSideLong {
		trade.SellOrderID = order.ID
		trade.SellerID = order.UserID
	} else {
		trade.Side = string(model.PerpetualOrderSideBuy)
		trade.BuyOrderID = order.ID
		trade.BuyerID = order.UserID
	}

	if err := s.settleMatchedOrderCloseTx(tx, contract, order, closePrice, order.Amount, order.Fee); err != nil {
		return err
	}
	if err := s.tradeRepo.CreateTx(tx, trade); err != nil {
		return err
	}
	s.pushPerpetualTrade(trade)
	s.createPerpetualTradeNotifications(trade, nil, order)
	return tx.Save(order).Error
}

// calcTradeFee 计算成交手续费：maker 用 maker 费率，taker 用 taker 费率。
func (s *PerpetualOrderService) calcTradeFee(contract *model.PerpetualContract, notional float64, maker bool) float64 {
	if contract == nil || notional <= 0 {
		return 0
	}
	rate := contract.TakerFeeRate
	if maker {
		rate = contract.MakerFeeRate
	}
	if rate <= 0 {
		return 0
	}
	return notional * rate
}

// createFeeFlowTx 写入手续费资金流水。
func (s *PerpetualOrderService) createFeeFlowTx(tx *gorm.DB, contract *model.PerpetualContract, order *model.PerpetualOrder, fee float64, remark string) error {
	if fee <= 0 {
		return nil
	}
	return s.flowRepo.CreateTx(tx, &model.PerpetualBalanceFlow{
		UserID:     order.UserID,
		Symbol:     order.Symbol,
		SettleCoin: contract.SettleCoin,
		FlowType:   model.PerpetualFlowFee,
		Amount:     -fee,
		RefType:    "order",
		RefID:      order.ID,
		Remark:     remark,
	})
}

// pushPerpetualDepth 推送永续合约订单簿深度。
func (s *PerpetualOrderService) pushPerpetualDepth(symbol string) {
	if s.wsManager == nil || symbol == "" {
		return
	}
	bids, asks := perpetualEngine.GetOrderBook(symbol).Depth8Aggregate()
	bids, asks = sanitizePerpetualDepthRows(bids, asks)
	_ = push.SendPerpetualDepth(s.wsManager, symbol, bids, asks)
}

// pushPerpetualTrade 推送永续合约最新成交，并喂给 K 线工作器。
func (s *PerpetualOrderService) pushPerpetualTrade(trade *model.PerpetualTrade) {
	if trade == nil || trade.Symbol == "" {
		return
	}
	// 把成交喂给永续 K 线工作器，驱动实时聚合、WS 推送与 InfluxDB 持久化。
	perpetualKline.PushTrade(trade.Symbol, trade.Price, trade.Amount)
	if s.wsManager == nil {
		return
	}
	push.SendPerpetualTrade(s.wsManager, trade.Symbol, trade)
	s.pushPerpetualTicker(trade)
}

// pushPerpetualTicker 推送永续合约行情摘要，驱动前端 24H、标记价、资金费率等实时数据。
func (s *PerpetualOrderService) pushPerpetualTicker(trade *model.PerpetualTrade) {
	if s.wsManager == nil || s.marketSvc == nil || trade == nil || trade.Symbol == "" {
		return
	}
	ticker, err := s.marketSvc.BuildTickerFromTrade(trade)
	if err != nil {
		return
	}
	push.SendPerpetualTicker(s.wsManager, trade.Symbol, ticker)
}

// mustGetPerpetualOrderTx 在事务中按订单 ID 读取订单，失败返回 nil。
func (s *PerpetualOrderService) mustGetPerpetualOrderTx(tx *gorm.DB, orderID uint) *model.PerpetualOrder {
	if tx == nil || orderID == 0 {
		return nil
	}
	var order model.PerpetualOrder
	if err := tx.First(&order, orderID).Error; err != nil {
		return nil
	}
	return &order
}

// notifyPerpetualOrderFilled 在订单成交后给下单用户发送一条汇总成交通知。
// 按订单维度发送（而非逐笔成交），避免一个市价单吃掉多档挂单时刷出大量未读消息。
func (s *PerpetualOrderService) notifyPerpetualOrderFilled(order *model.PerpetualOrder) {
	if s.notificationSvc == nil || order == nil || order.DealAmount <= 0 {
		return
	}
	avgPrice := order.DealValue / order.DealAmount
	_, _ = s.notificationSvc.Create(notificationService.CreateNotificationRequest{
		UserID:  order.UserID,
		Type:    notificationModel.NotificationTypeTrade,
		Level:   notificationModel.NotificationLevelSuccess,
		Title:   perpetualOrderActionTitle(order, "永续订单成交"),
		Content: fmt.Sprintf("%s 成交数量 %.8f，成交均价 %.8f。", order.Symbol, order.DealAmount, avgPrice),
		BizType: "perpetual_order",
		BizID:   order.ID,
		Symbol:  order.Symbol,
	})
}

// createPerpetualTradeNotifications 为成交双方创建成交通知。
func (s *PerpetualOrderService) createPerpetualTradeNotifications(trade *model.PerpetualTrade, buyOrder *model.PerpetualOrder, sellOrder *model.PerpetualOrder) {
	if s.notificationSvc == nil || trade == nil {
		return
	}
	content := fmt.Sprintf("%s 永续成交，价格 %.8f，数量 %.8f，名义价值 %.8f。", trade.Symbol, trade.Price, trade.Amount, trade.Notional)
	if trade.BuyerID > 0 && !isPerpetualSimUser(trade.BuyerID) {
		_, _ = s.notificationSvc.Create(notificationService.CreateNotificationRequest{
			UserID:  trade.BuyerID,
			Type:    notificationModel.NotificationTypeTrade,
			Level:   notificationModel.NotificationLevelSuccess,
			Title:   perpetualOrderActionTitle(buyOrder, "永续买入成交"),
			Content: content,
			BizType: "perpetual_trade",
			BizID:   trade.ID,
			Symbol:  trade.Symbol,
		})
	}
	if trade.SellerID > 0 && trade.SellerID != trade.BuyerID && !isPerpetualSimUser(trade.SellerID) {
		_, _ = s.notificationSvc.Create(notificationService.CreateNotificationRequest{
			UserID:  trade.SellerID,
			Type:    notificationModel.NotificationTypeTrade,
			Level:   notificationModel.NotificationLevelSuccess,
			Title:   perpetualOrderActionTitle(sellOrder, "永续卖出成交"),
			Content: content,
			BizType: "perpetual_trade",
			BizID:   trade.ID,
			Symbol:  trade.Symbol,
		})
	}
}

// perpetualOrderActionTitle 根据订单生成成交通知标题。
func perpetualOrderActionTitle(order *model.PerpetualOrder, fallback string) string {
	if order == nil {
		return fallback
	}
	if order.ReduceOnly {
		if order.PositionSide == model.PerpetualPositionSideShort {
			return "永续平空成交"
		}
		return "永续平多成交"
	}
	if order.PositionSide == model.PerpetualPositionSideShort {
		return "永续开空成交"
	}
	return "永续开多成交"
}

// pushPerpetualOrderUpdate 向指定用户推送订单更新事件。
func (s *PerpetualOrderService) pushPerpetualOrderUpdate(userID uint64, order *model.PerpetualOrder) {
	if s.wsManager == nil || userID == 0 || order == nil {
		return
	}
	payload, err := json.Marshal(map[string]any{
		"event": "perpetual_order_update",
		"data":  order,
	})
	if err == nil {
		s.wsManager.PushToUser(userID, payload)
	}
}

// pushPerpetualUserRefresh 向受影响用户推送数据刷新通知。
func (s *PerpetualOrderService) pushPerpetualUserRefresh(users map[uint64]bool, symbol string, reason string) {
	if s.wsManager == nil {
		return
	}
	payload, err := json.Marshal(map[string]any{
		"event": "perpetual_update",
		"data": map[string]any{
			"symbol": symbol,
			"reason": reason,
		},
	})
	if err != nil {
		return
	}
	for userID := range users {
		if userID > 0 {
			s.wsManager.PushToUser(userID, payload)
		}
	}
}

// validateOrderRequest 校验下单请求并返回对应合约配置。
func (s *PerpetualOrderService) validateOrderRequest(req PerpetualCreateOrderRequest, markPrice float64) (*model.PerpetualContract, error) {
	contract, err := s.contractRepo.GetBySymbol(req.Symbol)
	if err != nil {
		return nil, errors.New("perpetual contract not found")
	}
	if contract.Status != 1 {
		return nil, errors.New("perpetual contract disabled")
	}
	if req.Amount < contract.MinAmount {
		return nil, fmt.Errorf("amount must be >= %f", contract.MinAmount)
	}
	if req.Leverage <= 0 || req.Leverage > contract.MaxLeverage {
		return nil, fmt.Errorf("leverage must be between 1 and %d", contract.MaxLeverage)
	}
	if req.MarginMode != model.PerpetualMarginModeIsolated && req.MarginMode != model.PerpetualMarginModeCross {
		return nil, errors.New("invalid margin mode")
	}
	if req.PositionSide != model.PerpetualPositionSideLong && req.PositionSide != model.PerpetualPositionSideShort {
		return nil, errors.New("invalid position side")
	}
	if req.Side != model.PerpetualOrderSideBuy && req.Side != model.PerpetualOrderSideSell {
		return nil, errors.New("invalid order side")
	}
	if req.Type != model.PerpetualOrderTypeLimit && req.Type != model.PerpetualOrderTypeMarket {
		return nil, errors.New("invalid order type")
	}
	effectivePrice := req.Price
	if req.Type == model.PerpetualOrderTypeMarket {
		effectivePrice = markPrice
	}
	if effectivePrice <= 0 {
		return nil, errors.New("price required")
	}
	if effectivePrice*req.Amount < contract.MinNotional {
		return nil, fmt.Errorf("notional must be >= %f", contract.MinNotional)
	}
	return contract, nil
}

// validatePositionIntent 校验下单的持仓意图，确保方向与开/平仓一致。
func (s *PerpetualOrderService) validatePositionIntent(userID uint64, req PerpetualCreateOrderRequest) error {
	expectedSide := model.PerpetualOrderSideBuy
	if req.PositionSide == model.PerpetualPositionSideShort {
		expectedSide = model.PerpetualOrderSideSell
	}
	if req.ReduceOnly {
		expectedSide = model.PerpetualOrderSideSell
		if req.PositionSide == model.PerpetualPositionSideShort {
			expectedSide = model.PerpetualOrderSideBuy
		}
		position, err := s.positionRepo.GetOne(userID, req.Symbol, req.PositionSide)
		if err != nil {
			return errors.New("position not found")
		}
		reservedAmount, err := s.openReduceOnlyAmount(userID, req.Symbol, req.PositionSide)
		if err != nil {
			return err
		}
		availableAmount := position.Amount - reservedAmount
		if availableAmount < 0 {
			availableAmount = 0
		}
		if availableAmount+1e-9 < req.Amount {
			return fmt.Errorf("平仓可用数量不足：当前持仓 %.8f，已挂平仓 %.8f，可用 %.8f", position.Amount, reservedAmount, availableAmount)
		}
	}
	if req.Side != expectedSide {
		return errors.New("order side does not match position intent")
	}
	return nil
}

// openReduceOnlyAmount 统计指定持仓方向上已挂出的平仓（ReduceOnly）委托数量。
func (s *PerpetualOrderService) openReduceOnlyAmount(userID uint64, symbol string, side model.PerpetualPositionSide) (float64, error) {
	var orders []model.PerpetualOrder
	err := s.orderRepo.DB().
		Where(
			"user_id = ? AND symbol = ? AND position_side = ? AND reduce_only = ? AND status IN ?",
			userID,
			symbol,
			side,
			true,
			[]model.PerpetualOrderStatus{
				model.PerpetualOrderStatusWaiting,
				model.PerpetualOrderStatusPartial,
				model.PerpetualOrderStatus(8),
				model.PerpetualOrderStatus(9),
			},
		).
		Find(&orders).Error
	if err != nil {
		return 0, err
	}
	total := 0.0
	for _, order := range orders {
		total += order.RemainingAmount()
	}
	return total, nil
}

// calcRemainingFrozenMargin 计算撤单后应保留的冻结保证金。
func (s *PerpetualOrderService) calcRemainingFrozenMargin(order *model.PerpetualOrder) float64 {
	if order == nil || order.Amount <= 0 || order.Margin <= 0 {
		return 0
	}
	return order.Margin * order.RemainingAmount() / order.Amount
}

// toRiskEstimateRequest 把下单请求转换为风控中心的预估请求。
func toRiskEstimateRequest(req PerpetualCreateOrderRequest) perpetualRiskCenter.OrderEstimateRequest {
	return perpetualRiskCenter.OrderEstimateRequest{
		Type:         req.Type,
		Price:        req.Price,
		Amount:       req.Amount,
		Leverage:     req.Leverage,
		PositionSide: req.PositionSide,
		MarginMode:   req.MarginMode,
	}
}

// toOrderCenterCreateRequest 把下单请求转换为订单中心的创建请求。
func toOrderCenterCreateRequest(symbol string, req PerpetualCreateOrderRequest) perpetualOrderCenter.CreateRequest {
	return perpetualOrderCenter.CreateRequest{
		Symbol:          symbol,
		Side:            req.Side,
		Type:            req.Type,
		PositionSide:    req.PositionSide,
		MarginMode:      req.MarginMode,
		ReduceOnly:      req.ReduceOnly,
		Price:           req.Price,
		Amount:          req.Amount,
		Leverage:        req.Leverage,
		TakeProfitPrice: req.TakeProfitPrice,
		StopLossPrice:   req.StopLossPrice,
	}
}

// toLegacyRiskEstimate 把风控中心预估结果转换为旧版结构。
func toLegacyRiskEstimate(estimate *perpetualRiskCenter.OrderEstimate) *PerpetualRiskEstimate {
	if estimate == nil {
		return nil
	}
	return &PerpetualRiskEstimate{
		EffectivePrice:      estimate.EffectivePrice,
		Notional:            estimate.Notional,
		InitialMargin:       estimate.InitialMargin,
		MaintenanceMargin:   estimate.MaintenanceMargin,
		LiquidationPrice:    estimate.LiquidationPrice,
		LiquidationDistance: estimate.LiquidationDistance,
		RiskLevel:           estimate.RiskLevel,
	}
}

// calcLiquidationInsuranceCover 计算强平后需要保险基金兜底的穿仓亏损。
// 简化规则：持仓保证金 + 平仓盈亏 - 手续费小于 0 时，差额由保险基金支出。
func (s *PerpetualOrderService) calcLiquidationInsuranceCover(contract *model.PerpetualContract, position model.PerpetualPosition, markPrice float64) float64 {
	if contract == nil || position.Amount <= 0 || markPrice <= 0 {
		return 0
	}
	pnl := CalcPerpetualUnrealizedPnl(position.PositionSide, position.EntryPrice, markPrice, position.Amount)
	fee := s.calcTradeFee(contract, markPrice*position.Amount, false)
	net := position.PositionMargin + pnl - fee
	if net >= 0 {
		return 0
	}
	return -net
}

// applyLiquidationInsuranceCover 把强平穿仓亏损转由保险基金兜底。
func (s *PerpetualOrderService) applyLiquidationInsuranceCover(contract *model.PerpetualContract, position model.PerpetualPosition, order *model.PerpetualOrder, amount float64) error {
	if s.insuranceRepo == nil || contract == nil || order == nil || amount <= 0 {
		return nil
	}
	return s.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
		if err := s.insuranceRepo.PayExpenseTx(tx, contract.SettleCoin, amount, model.PerpetualInsuranceFundFlow{
			Symbol:  position.Symbol,
			RefType: "order",
			RefID:   order.ID,
			Remark:  "强平穿仓亏损由保险基金兜底",
		}); err != nil {
			return err
		}
		if err := s.accountRepo.ApplyInsuranceCoverTx(tx, position.UserID, amount); err != nil {
			return err
		}
		return s.flowRepo.CreateTx(tx, &model.PerpetualBalanceFlow{
			UserID:     position.UserID,
			Symbol:     position.Symbol,
			SettleCoin: contract.SettleCoin,
			FlowType:   model.PerpetualFlowInsuranceCover,
			Amount:     amount,
			RefType:    "order",
			RefID:      order.ID,
			Remark:     "强平穿仓亏损由保险基金补偿",
		})
	})
}
