package service

import (
	notificationModel "cex_backend/internal/biz/notification/model"
	notificationService "cex_backend/internal/biz/notification/service"
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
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

// PerpetualOrderService 閺勵垱妗堢紒顓炴値缁撅箑顫欓幍妯虹安閻劍婀囬崝掳鈧?// 鐎瑰啳绀嬬拹锝勮閼辨柧绗呴崡鏇樷偓浣规尦閸氬牄鈧焦鎸欓崡鏇樷偓浣风波娴ｅ秲鈧浇澶勯幋宄版嫲鐠у嫰鍣惧ù浣规寜閿涘苯鑸伴幋鎰暚閺佺繝姘﹂弰鎾绘４閻滎垬鈧?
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
	wsManager       *wsCore.Manager
	notificationSvc *notificationService.NotificationService
	triggerMu       sync.RWMutex
	triggerOrders   map[string][]model.PerpetualTriggerOrder
}

// NewPerpetualOrderService 閸掓稑缂撳鍝ョ敾閸氬牏瀹虫慨鏃€澧惔鏃傛暏閺堝秴濮熼妴?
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

// OpenOrders 閺屻儴顕楅悽銊﹀煕瑜版挸澧犳慨鏃€澧妴?
func (s *PerpetualOrderService) OpenOrders(userID uint64, symbol string) ([]model.PerpetualOrder, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	return s.orderCenter.OpenOrders(userID, symbol)
}

// HistoryOrders 閺屻儴顕楅悽銊﹀煕閸樺棗褰舵慨鏃€澧妴?
func (s *PerpetualOrderService) HistoryOrders(userID uint64, symbol string) ([]model.PerpetualOrder, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	return s.orderCenter.HistoryOrders(userID, symbol)
}

// EstimateRisk 妫板嫪鍙婃稉瀣礋娣囨繆鐦夐柌鎴欌偓浣稿繁楠炲厖鐜崪宀勵棑闂勨晝鐡戠痪褋鈧?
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

// CreateOrder 閸掓稑缂撳鍝ョ敾閸氬牏瀹虫慨鏃€澧妴?// 瀵偓娴犳挸顫欓幍妯圭窗閸愯崵绮ㄦ穱婵婄槈闁叉埊绱濋獮鍏呯波婵梹澧稉宥勭窗閸愯崵绮ㄩ弬棰佺箽鐠囦線鍣鹃敍灞藉涧閸忎浇顔忛崙蹇撶毌瀹稿弶婀佹禒鎾茬秴閵?
func (s *PerpetualOrderService) CreateOrder(userID uint64, req PerpetualCreateOrderRequest, markPrice float64) (*model.PerpetualOrder, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	req = normalizePerpetualOrderRequest(req)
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
			// 瀵偓娴犳捇娅庢禍鍡楀灥婵绻氱拠渚€鍣鹃敍宀冪箷鐟曚線顣╅悾娆庣缁楁梹瀵?taker 鐠愬湱宸兼导鎵暬閻ㄥ嫭澧滅紒顓″瀭閵?			// 闂勬劒鐜崡鏇熸付缂佸牆褰查懗鑺ュ瘻 maker 鐠愬湱宸奸幋鎰唉閿涘奔绲炬０鍕殌 taker 鐠愬湱鏁ら崣顖欎簰闁灝鍘ら幋鎰唉閸氬氦澶勯幋宄板讲閻劋绻氱拠渚€鍣剧悮顐ｅ⒏閹存劘绀嬮弫鑸偓?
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
			return errors.New("閻╂ê褰涘ù浣稿З閹傜瑝鐡掔绱濈敮鍌欑幆閸楁洘婀幋鎰唉")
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

// ReloadOpenLimitOrdersToEngine 閹稿鍨卞鐑樻闂傚瓨浠径宥嗘缂侇參妾烘禒宄扮秼閸撳秴顫欓幍妯哄煂閹绢喖鎮庡鏇熸惛閵?// 鐠囥儲鏌熷▔鏇氱窗闁插秵鏌婄挧鐗堟尦閸氬牆绱╅幙搴礉閼板奔绗夐弰顖滄纯閹恒儲濡哥拋銏犲礋婵夌偠绻樼拋銏犲礋缁ㄥ尅绱辨俊鍌涚亯閸樺棗褰堕弫鐗堝祦闁插苯鐡ㄩ崷銊ゆ唉閸欏娲忛崣锝忕礉娴兼艾婀幁銏狀槻閺冭埖鎸抽崥鍫濊嫙缂佹挾鐣婚妴?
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

// isReloadablePerpetualStatus 閸掋倖鏌囬悩鑸碘偓浣规Ц閸氾缚绮涚仦鐐扮艾闂団偓鐟曚焦浠径宥堢箻鐠併垹宕熺花璺ㄦ畱瑜版挸澧犳慨鏃€澧妴?
func isReloadablePerpetualStatus(status model.PerpetualOrderStatus) bool {
	return status == model.PerpetualOrderStatusWaiting ||
		status == model.PerpetualOrderStatusPartial ||
		status == model.PerpetualOrderStatus(8) ||
		status == model.PerpetualOrderStatus(9)
}

// normalizeSinglePositionIntent 閹稿宕熼崥鎴炲瘮娴犳挻膩瀵繋鎱ㄥ锝囨暏閹磋渹绗呴崡鏇熷壈閸ヤ勘鈧?// 閸楁洖鎮滈幐浣风波娑撳绱濋崥灞肩閻劍鍩涢崥灞肩閸氬牏瀹抽崣顏勫帒鐠侀晲绻氶悾娆庣娑擃亪娼梿鑸垫煙閸氭垳绮ㄦ担宥忕幢
// 婵″倹鐏夐悽銊﹀煕閻劉鈧粌绱戠粚琛♀偓婵嗗箵閹垫挸鍑￠張澶婎樋娴犳搫绱濋幋鏍暏閳ユ粌绱戞径姘ｂ偓婵嗗箵閹垫挸鍑￠張澶屸敄娴犳搫绱濇稉鏃€鏆熼柌蹇庣瑝鐡掑懓绻冨鍙夋箒娴犳挷缍呴敍?// 閸氬海顏导姘Ω鐎瑰啳鍤滈崝銊ㄦ祮閹存劕顕惔鏃€鏌熼崥鎴犳畱閸欘亜鍣烘禒鎾抽挬娴犳挸宕熼敍宀勪缉閸忓秴鎮撻弮鏈甸獓閻㈢喎顦挎禒鎾虫嫲缁岃桨绮ㄩ妴?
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
		return req, errors.New("閸楁洖鎮滈幐浣风波濡€崇础閺嗗倷绗夐弨顖涘瘮娑撯偓缁楁棁顓归崡鏇炴倱閺冭泛閽╂禒鎾宠嫙閸欏秴鎮滃鈧禒鎿勭礉鐠囧嘲鍘涢獮铏竴瀹稿弶婀佹禒鎾茬秴")
	}
	req.ReduceOnly = true
	req.PositionSide = oppositeSide
	req.MarginMode = oppositePosition.MarginMode
	req.Leverage = oppositePosition.Leverage
	return req, nil
}

// getActivePosition 閺屻儴顕楅棃鐐烘祩娴犳挷缍呴敍灞借嫙閸忕厧顔愭禒鎾茬秴娑撳秴鐡ㄩ崷銊ф畱閹懎鍠岄妴?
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

// oppositePerpetualPositionSide 鏉╂柨娲栫紒娆忕暰娴犳挷缍呴弬鐟版倻閻ㄥ嫬寮介崥鎴炴煙閸氭垯鈧?
func oppositePerpetualPositionSide(side model.PerpetualPositionSide) model.PerpetualPositionSide {
	if side == model.PerpetualPositionSideLong {
		return model.PerpetualPositionSideShort
	}
	if side == model.PerpetualPositionSideShort {
		return model.PerpetualPositionSideLong
	}
	return ""
}

// CancelOrder 閹俱倝鏀㈠鍝ョ敾閸氬牏瀹宠ぐ鎾冲婵梹澧妴?// 閺堫亝鍨氭禍銈呯磻娴犳挻鏆熼柌蹇擃嚠鎼存梻娈戦崘鑽ょ波娣囨繆鐦夐柌鎴滅窗闁插﹥鏂侀崶鐐插讲閻劋绻氱拠渚€鍣鹃敍宀勫劥閸掑棙鍨氭禍銈堫吂閸楁洖鍘戠拋鍛婃寵闁库偓閸撯晙缍戦弫浼村櫤閵?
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
				Remark:     "市价委托未成交部分释放预冻结保证金",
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

// settleEngineTradesTx 缂佹挾鐣婚幘顔兼値瀵洘鎼告潻鏂挎礀閻ㄥ嫭鍨氭禍銈囩波閺嬫嚎鈧?// 濮ｅ繒鐟幋鎰唉娴兼艾鍨庨崚顐ょ波缁犳ぞ鎷遍弬纭咁吂閸楁洖鎷伴崡鏍ㄦ煙鐠併垹宕熼敍宀冾吂閸楁洘婀伴煬顐㈠枀鐎规碍妲稿鈧禒鎾圭箷閺勵垰閽╂禒鎾扁偓?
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
		buyOrder := s.mustGetPerpetualOrderTx(tx, trade.BuyID)
		sellOrder := s.mustGetPerpetualOrderTx(tx, trade.SellID)
		s.createPerpetualTradeNotifications(item, buyOrder, sellOrder)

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

// settleMatchedOrderTx 閺嶈宓佺拋銏犲礋閻?ReduceOnly 閺嶅洩顔囬柅澶嬪瀵偓娴犳挾绮ㄧ粻妤佸灗楠炲厖绮ㄧ紒鎾剁暬閵?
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

// settleMatchedOrderOpenTx 閹跺﹣绔寸粭鏂跨磻娴犳挻鍨氭禍銈呭晸閸忋儲瀵旀禒鎿勭礉楠炶埖濡哥€电懓绨查崘鑽ょ波娣囨繆鐦夐柌鎴ｆ祮娑撶儤瀵旀禒鎾茬箽鐠囦線鍣鹃妴?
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
		// 瀹告彃鍙忛獮宕囨畱娴犳挷缍呯拋鏉跨秿娴犲秴褰?user_id + symbol + position_side 閸烆垯绔寸槐銏犵穿缁撅附娼妴?		// 閸愬秵顐煎鈧崥灞炬煙閸氭垳绮ㄦ担宥嗘韫囧懘銆忔径宥囨暏閸樼喕顔囪ぐ鏇礉娑撳秷鍏橀柌宥嗘煀閹绘帒鍙嗘稉鈧弶鈩冩煀娴犳挷缍呴妴?		position.MarginMode = order.MarginMode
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

// settleMatchedOrderCloseTx 缂佹挾鐣绘稉鈧粭鏃堟娴犲嘲閽╂禒鎾村灇娴溿們鈧?// 楠炲厖绮ㄦ导姘櫤鐏忔垳绮ㄦ担宥冣偓渚€鍣撮弨鎯ь嚠鎼存梹瀵旀禒鎾茬箽鐠囦線鍣鹃敍灞借嫙閹跺﹤鍑＄€圭偟骞囬惄鍫滅碍閸愭瑥鍙嗛崥鍫㈠鐠愶附鍩涢妴?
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
		position.PositionNotional = settlement.RemainingNotional
		position.PositionMargin = settlement.RemainingMargin
		position.MaintenanceMargin = settlement.MaintenanceMargin
		position.UnrealizedPnl = settlement.UnrealizedPnl
		position.LiquidationPrice = settlement.LiquidationPrice
		// 鐎瑰苯鍙忛獮鍏呯波閺冩湹绻氶悾娆庣波娴ｅ秷顔囪ぐ鏇炶嫙閹跺﹥鏆熼柌蹇旂闂嗚绱濋柆鍨帳鏉烆垰鍨归梽銈堫唶瑜版洜鎴风紒顓炲窗閻劌鏁稉鈧槐銏犵穿閵?
		if err := s.positionRepo.SaveTx(tx, position); err != nil {
			return err
		}
		if s.triggerRepo != nil {
			if err := s.triggerRepo.CancelByPositionTx(tx, order.UserID, order.Symbol, order.PositionSide); err != nil {
				return err
			}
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
		Remark:     "楠炲厖绮ㄩ幋鎰唉閿涘瞼绮ㄧ粻妤€鍑＄€圭偟骞囬惄鍫滅碍",
	}); err != nil {
		return err
	}
	return s.createFeeFlowTx(tx, contract, order, fee, "平仓成交手续费")
}

// createTriggerOrdersForFillTx 娑撳搫绱戞禒鎾村灇娴溿倖鏆熼柌蹇曟晸閹存劖顒涢惄鍫燁剾閹圭喐娼禒璺哄礋閵?// 閺夆€叉閸楁洘鏆熼柌蹇氱闂呭繐鐤勯梽鍛灇娴溿倖鏆熼柌蹇ョ礉闁灝鍘ら梽鎰幆瀵偓娴犳捇鍎撮崚鍡樺灇娴溿倖妞傞幓鎰缂佹瑦婀幋鎰唉閺佷即鍣虹拋鍓х枂楠炲厖绮ㄧ憴锕€褰傞妴?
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

// reloadWaitingTriggerOrders 娴犲孩鏆熼幑顔肩氨閹垹顦查崗銊╁劥缁涘绶熺憴锕€褰傞弶鈥叉閸楁洖鍩岄崘鍛摠鐟欙箑褰傛稉顓炵妇閵?// 閺佺増宓佹惔鎾圭鐠愶絾瀵旀稊鍛閸滃矂鍣搁崥顖涗划婢跺稄绱濇禒閿嬬壐閺囧瓨鏌婇弮璺哄涧閹殿偅寮块崘鍛摠閿涘奔绗夐崑姘槨濞嗏剝鐓＄悰銊ｂ偓?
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

// reloadWaitingTriggerOrdersForSymbol 娴犲孩鏆熼幑顔肩氨閸掗攱鏌婇崡鏇氶嚋閸氬牏瀹抽惃鍕搼瀵板懓袝閸欐垶娼禒璺哄礋閵?// 閺傛澘顤冮妴浣稿絿濞戝牄鈧浇袝閸欐垶娼禒璺哄礋閸氬骸褰ч崚閿嬫煀鐎电懓绨叉禍銈嗘鐎电櫢绱濋柆鍨帳妫版垹绠掗柌宥呯紦閸忋劑鍎撮崘鍛摠缁便垹绱╅妴?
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

// snapshotWaitingTriggerOrders 鏉╂柨娲栭弻鎰嚋閸氬牏瀹冲鍛靶曢崣鎴炴蒋娴犺泛宕熼惃鍕敶鐎涙ê鎻╅悡褋鈧?
func (s *PerpetualOrderService) snapshotWaitingTriggerOrders(symbol string) []model.PerpetualTriggerOrder {
	s.triggerMu.RLock()
	defer s.triggerMu.RUnlock()
	list := s.triggerOrders[symbol]
	return append([]model.PerpetualTriggerOrder(nil), list...)
}

// CheckAndTriggerOrders 閺嶈宓侀張鈧弬鎷岊攽閹懍鐜弽鍏碱梾閺屻儱鑻熺憴锕€褰傚銏㈡畅濮濄垺宕弶鈥叉閸楁洏鈧?// 鐟欙箑褰傞崥搴濈窗閻㈢喐鍨氶崣顏勫櫤娴犳挸绔舵禒宄伴挬娴犳挸顫欓幍姗堢幢婵″倹鐏夐惄妯哄經濞翠礁濮╅幀褌绗夌搾绛圭礉閺夆€叉閸楁洑绻氶幐浣虹搼瀵板懐濮搁幀渚婄礉娑撳顐兼禒閿嬬壐閺囧瓨鏌婄紒褏鐢荤亸婵婄槸閵?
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

// createTriggeredCloseOrder 閺嶈宓侀弶鈥叉閸楁洖鍨卞鍝勫涧閸戝繋绮ㄧ敮鍌欑幆楠炲厖绮ㄦ慨鏃€澧妴?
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

// isValidTriggerPrice 閺嶏繝鐛欏銏㈡畅濮濄垺宕禒閿嬬壐閺勵垰鎯佺粭锕€鎮庢径姘扁敄閺傜懓鎮滈妴?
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

// shouldTriggerPerpetualOrder 閸掋倖鏌囪ぐ鎾冲娴犻攱鐗搁弰顖氭儊鏉堟儳鍩岄弶鈥叉閸楁洝袝閸欐垳鐜妴?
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

// releaseMarketUnfilledMarginTx 闁插﹥鏂佺敮鍌欑幆瀵偓娴犳挻婀幋鎰唉闁劌鍨庣€电懓绨查惃鍕暕閸愯崵绮ㄦ穱婵婄槈闁叉垯鈧?// 鐢倷鐜崡鏇炲涧閸氬啫缍嬮崜宥堫吂閸楁洜缈卞鍙夋箒鐎佃澧滈惄姗堢礉娑撳秳绱伴幎濠傚⒖娴ｆ瑦鏆熼柌蹇曟埛缂侇厽瀵曢崗銉吂閸楁洜缈遍妴?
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

// executeMarketOpenTx 閹笛嗩攽鐢倷鐜鈧禒鎾扁偓?// 瑜版挸澧犳い鍦窗閻ㄥ嫬绔舵禒宄板礋閹稿澧犵粩顖欑炊閸忋儳娈戦弽鍥唶娴犻娲块幒銉﹀灇娴溿倧绱濋悽銊ょ艾閸忓牊澧﹂柅姘壋韫囧啩绗熼崝锟犳４閻滎垬鈧?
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

// executeMarketCloseTx 閹笛嗩攽鐢倷鐜獮鍏呯波閵?// 鐢倷鐜獮鍏呯波娑撳秷绻橀崗銉︽尦閸氬牐顓归崡鏇犵勘閿涘瞼娲块幒銉﹀瘻瑜版挸澧犻弽鍥唶娴犲嘲鍣虹亸鎴滅波娴ｅ秴鑻熺紒鎾剁暬閻╁牅绨妴?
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

// calcTradeFee 閺嶈宓侀幋鎰唉鐟欐帟澹婄拋锛勭暬閹靛鐢荤拹骞库偓?// maker 娴ｈ法鏁ら幐鍌氬礋鐠愬湱宸奸敍瀹糰ker 娴ｈ法鏁ら崥鍐ㄥ礋鐠愬湱宸奸敍娑樼娴犲嘲宕熸径鈺冨姧閹?taker 婢跺嫮鎮婇妴?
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

// createFeeFlowTx 閸愭瑥鍙嗗鍝ョ敾閸氬牏瀹抽幍瀣敾鐠愮绁柌鎴炵ウ濮樻番鈧?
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

// pushPerpetualDepth 閹恒劑鈧焦妗堢紒顓炴値缁撅妇瀚粩瀣吂閸楁洜缈卞ǎ鍗炲閵?
func (s *PerpetualOrderService) pushPerpetualDepth(symbol string) {
	if s.wsManager == nil || symbol == "" {
		return
	}
	bids, asks := perpetualEngine.GetOrderBook(symbol).Depth8Aggregate()
	bids, asks = sanitizePerpetualDepthRows(bids, asks)
	_ = push.SendPerpetualDepth(s.wsManager, symbol, bids, asks)
}

// pushPerpetualTrade 閹恒劑鈧焦妗堢紒顓炴値缁撅附鍨氭禍銈嗘缂佸棛绮伴崗顒€绱戠悰灞惧剰妫版垿浜鹃妴?
func (s *PerpetualOrderService) pushPerpetualTrade(trade *model.PerpetualTrade) {
	if s.wsManager == nil || trade == nil || trade.Symbol == "" {
		return
	}
	push.SendPerpetualTrade(s.wsManager, trade.Symbol, trade)
}

// mustGetPerpetualOrderTx 閸︺劋绨ㄩ崝鈥冲敶鐠囪褰囩拋銏犲礋閿涘瞼鏁ゆ禍搴㈠Ω閹存劒姘﹀☉鍫熶紖缂堟槒鐦ч幋鎰磻娴犳挻鍨ㄩ獮鍏呯波鐠囶厺绠熼妴?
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

// createPerpetualTradeNotifications 娑撶儤妗堢紒顓炴値缁撅附鍨氭禍銈呭蓟閺傜懓鍨卞铏圭彲閸愬懏绉烽幁顖樷偓?
func (s *PerpetualOrderService) createPerpetualTradeNotifications(trade *model.PerpetualTrade, buyOrder *model.PerpetualOrder, sellOrder *model.PerpetualOrder) {
	if s.notificationSvc == nil || trade == nil {
		return
	}
	content := fmt.Sprintf("%s 永续成交，价格 %.8f，数量 %.8f，名义价值 %.8f。", trade.Symbol, trade.Price, trade.Amount, trade.Notional)
	if trade.BuyerID > 0 {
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
	if trade.SellerID > 0 && trade.SellerID != trade.BuyerID {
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

// perpetualOrderActionTitle 閺嶈宓佺拋銏犲礋閺傜懓鎮滈崪灞藉涧閸戝繋绮ㄩ弽鍥唶閻㈢喐鍨氶悽銊﹀煕閼崇晫婀呴幊鍌滄畱閹存劒姘﹂弽鍥暯閵?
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

// pushPerpetualOrderUpdate 閹恒劑鈧礁宕熺粭鏃€妗堢紒顓烆潤閹垫ê褰夐崠鏍モ偓?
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

// pushPerpetualUserRefresh 闁氨鐓￠惄绋垮彠閻劍鍩涢崚閿嬫煀濮樺摜鐢荤拹锔藉煕閵嗕椒绮ㄦ担宥冣偓浣割潤閹垫ǜ鈧焦鍨氭禍銈呮嫲鐠у嫰鍣惧ù浣规寜閵?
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

// validateOrderRequest 閺嶏繝鐛欏鍝ョ敾閸氬牏瀹抽崺铏诡攨娑撳宕熼崣鍌涙殶閵?// 鏉╂瑩鍣烽弽锟犵崣閸氬牏瀹抽悩鑸碘偓浣碘偓浣规殶闁插繈鈧焦娼弶鍡愨偓浣风箽鐠囦線鍣惧Ο鈥崇础閵嗕焦鏌熼崥鎴欌偓浣筋吂閸楁洜琚崹瀣嫲閺堚偓鐏忓繐鎮曟稊澶夌幆閸婄鈧?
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

// validatePositionIntent 閺嶏繝鐛欐禒鎾茬秴閹板繐娴橀崪宀冾吂閸楁洜缈辨稊鏉垮礌閺傜懓鎮滈弰顖氭儊閸栧綊鍘ら妴?// 瀵偓婢舵艾鎷伴獮宕団敄韫囧懘銆忔潻娑樺弳娑旀壆娲忛敍灞界磻缁屽搫鎷伴獮鍐差樋韫囧懘銆忔潻娑樺弳閸楁牜娲忛妴?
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
			return fmt.Errorf("閸欘垰閽╅弫浼村櫤娑撳秷鍐婚敍灞界秼閸撳秳绮ㄦ担?%.8f閿涘苯鍑￠幐鍌氶挬娴?%.8f閿涘苯褰查獮?%.8f", position.Amount, reservedAmount, availableAmount)
		}
	}
	if req.Side != expectedSide {
		return errors.New("order side does not match position intent")
	}
	return nil
}

// openReduceOnlyAmount 缂佺喕顓歌ぐ鎾冲娴犲秴婀拋銏犲礋缁ㄥじ鑵戦惃鍕涧閸戝繋绮ㄦ慨鏃€澧崜鈺€缍戦弫浼村櫤閵?// 閸欘亜鍣烘禒鎾愁潤閹垫ü绱伴崡鐘垫暏閸欘垰閽╂禒鎾存殶闁插骏绱濋柆鍨帳閻劍鍩涙潻鐐电敾閹绘劒姘︽径姘辩應楠炲厖绮ㄩ崡鏇炴倵鐡掑懓绻冮惇鐔风杽娴犳挷缍呴妴?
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

// calcRemainingFrozenMargin 鐠侊紕鐣婚幘銈呭礋閺冨爼娓剁憰渚€鍣撮弨鍓ф畱閸撯晙缍戦崘鑽ょ波娣囨繆鐦夐柌鎴欌偓?// 闁劌鍨庨幋鎰唉鐠併垹宕熼崣顏堝櫞閺€鐐弓閹存劒姘﹂弫浼村櫤鐎电懓绨查惃鍕箽鐠囦線鍣鹃敍灞藉嚒缂佸繑鍨氭禍銈囨畱闁劌鍨庡鑼病鏉烆兛璐熼幐浣风波娣囨繆鐦夐柌鎴欌偓?
func (s *PerpetualOrderService) calcRemainingFrozenMargin(order *model.PerpetualOrder) float64 {
	if order == nil || order.Amount <= 0 || order.Margin <= 0 {
		return 0
	}
	return order.Margin * order.RemainingAmount() / order.Amount
}

// toRiskEstimateRequest 閹跺﹥妫惔鏃傛暏閺堝秴濮熺拠閿嬬湴鏉烆剚宕叉稉娲棑闂勨晙鑵戣箛鍐嚞濮瑰倶鈧?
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

// toOrderCenterCreateRequest 閹跺﹤绨查悽銊︽箛閸斅ゎ嚞濮瑰倽娴嗛幑顫礋鐠併垹宕熸稉顓炵妇鐠囬攱鐪伴妴?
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

// toLegacyRiskEstimate 閹跺﹪顥撻梽鈺€鑵戣箛鍐波閺嬫粏娴嗛幑顫礋瑜版挸澧犻幒銉ュ經鏉╂柨娲栫紒鎾寸€妴?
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
