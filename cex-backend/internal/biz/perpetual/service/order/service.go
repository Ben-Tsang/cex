package order

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/repo"
	perpetualRisk "cex_backend/internal/biz/perpetual/service/risk"
	perpetualEngine "cex_backend/internal/engine/core/perpetual"
	engineModel "cex_backend/internal/engine/model"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Service 是永续合约订单中心。
// 它负责把业务订单转换为撮合引擎订单，并维护当前委托和历史委托状态。
type Service struct {
	orderRepo    *repo.PerpetualOrderRepo
	contractRepo *repo.PerpetualContractRepo
	riskSvc      *perpetualRisk.Service
	engine       *perpetualEngine.PerpetualMatchingEngine
}

// NewService 创建永续合约订单中心。
func NewService(
	orderRepo *repo.PerpetualOrderRepo,
	contractRepo *repo.PerpetualContractRepo,
	riskSvc *perpetualRisk.Service,
	engine *perpetualEngine.PerpetualMatchingEngine,
) *Service {
	if riskSvc == nil {
		riskSvc = perpetualRisk.NewService()
	}
	if engine == nil {
		engine = perpetualEngine.DefaultEngine
	}
	return &Service{
		orderRepo:    orderRepo,
		contractRepo: contractRepo,
		riskSvc:      riskSvc,
		engine:       engine,
	}
}

// BuildOrder 根据已经校验和预估过的请求构造可落库委托。
func (s *Service) BuildOrder(userID uint64, req CreateRequest, estimate *perpetualRisk.OrderEstimate) (*model.PerpetualOrder, error) {
	if userID == 0 {
		return nil, errors.New("user id required")
	}
	if estimate == nil {
		return nil, errors.New("order estimate required")
	}
	return &model.PerpetualOrder{
		OrderNo:         fmt.Sprintf("PO%d", time.Now().UnixNano()),
		UserID:          userID,
		Symbol:          req.Symbol,
		Side:            req.Side,
		Type:            req.Type,
		PositionSide:    req.PositionSide,
		MarginMode:      req.MarginMode,
		ReduceOnly:      req.ReduceOnly,
		Price:           req.Price,
		Amount:          req.Amount,
		Notional:        estimate.Notional,
		Leverage:        req.Leverage,
		Margin:          estimate.InitialMargin,
		TakeProfitPrice: req.TakeProfitPrice,
		StopLossPrice:   req.StopLossPrice,
		Status:          model.PerpetualOrderStatusWaiting,
	}, nil
}

// SubmitToEngineTx 把限价委托提交给永续合约撮合引擎。
// 撮合后的订单成交数量和状态会立即同步回数据库事务。
func (s *Service) SubmitToEngineTx(tx *gorm.DB, order *model.PerpetualOrder) (*engineModel.SubmitResult, error) {
	if order == nil {
		return nil, errors.New("order required")
	}
	result, err := s.engine.SubmitOrder(toEngineOrder(order))
	if err != nil {
		return nil, err
	}
	applyEngineOrder(order, result.Order)
	if err := tx.Save(order).Error; err != nil {
		return nil, err
	}
	return result, nil
}

// CancelFromEngineTx 从永续合约撮合引擎撤销仍在挂单中的限价委托。
// 数据库状态和保证金释放由上层业务服务在同一事务中继续处理。
func (s *Service) CancelFromEngineTx(tx *gorm.DB, order *model.PerpetualOrder) error {
	if order == nil {
		return errors.New("order required")
	}
	_, err := s.engine.CancelOrder(toEngineOrder(order))
	if err != nil {
		return err
	}
	order.Status = model.PerpetualOrderStatusCanceled
	return tx.Save(order).Error
}

// OpenOrders 查询当前委托。
func (s *Service) OpenOrders(userID uint64, symbol string) ([]model.PerpetualOrder, error) {
	return s.orderRepo.OpenOrders(userID, symbol)
}

// HistoryOrders 查询历史委托。
func (s *Service) HistoryOrders(userID uint64, symbol string) ([]model.PerpetualOrder, error) {
	return s.orderRepo.HistoryOrders(userID, symbol)
}

// CreateRequest 是订单中心使用的标准化下单请求。
type CreateRequest struct {
	Symbol          string
	Side            model.PerpetualOrderSide
	Type            model.PerpetualOrderType
	PositionSide    model.PerpetualPositionSide
	MarginMode      model.PerpetualMarginMode
	ReduceOnly      bool
	Price           float64
	Amount          float64
	Leverage        int
	TakeProfitPrice float64
	StopLossPrice   float64
}

// toEngineOrder 把永续业务委托转换为撮合引擎委托。
// 撮合引擎只认识买盘和卖盘，不理解开多、开空、平多、平空等业务语义。
func toEngineOrder(order *model.PerpetualOrder) *engineModel.Order {
	return &engineModel.Order{
		ID:      order.ID,
		OrderNo: order.OrderNo,
		UserID:  order.UserID,
		Symbol:  order.Symbol,
		// 永续合约在进入撮合引擎前，必须先把仓位意图转换成订单簿方向。
		// 开多和平空进入买盘，开空和平多进入卖盘；撮合引擎只识别买盘/卖盘。
		Side:       engineModel.BookSide(order.Side),
		Type:       string(order.Type),
		Price:      order.Price,
		Amount:     order.Amount,
		Total:      order.Notional,
		DealAmount: order.DealAmount,
		DealTotal:  order.DealValue,
		Fee:        order.Fee,
		Status:     int(order.Status),
		CreatedAt:  order.CreatedAt,
	}
}

// applyEngineOrder 把撮合引擎返回的成交数量和状态同步回业务委托。
func applyEngineOrder(order *model.PerpetualOrder, engineOrder *engineModel.Order) {
	if order == nil || engineOrder == nil {
		return
	}
	order.DealAmount = engineOrder.DealAmount
	order.DealValue = engineOrder.DealTotal
	order.Status = model.PerpetualOrderStatus(engineOrder.Status)
}
