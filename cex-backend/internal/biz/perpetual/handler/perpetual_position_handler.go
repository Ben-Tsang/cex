package handler

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/web/response"
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PerpetualPositionHandler struct {
	positionService *service.PerpetualPositionService
	orderService    *service.PerpetualOrderService
}

// NewPerpetualPositionHandler 创建永续合约持仓处理器。
func NewPerpetualPositionHandler(positionService *service.PerpetualPositionService, orderService *service.PerpetualOrderService) *PerpetualPositionHandler {
	return &PerpetualPositionHandler{positionService: positionService, orderService: orderService}
}

func (h *PerpetualPositionHandler) List(c *gin.Context) {
	userID := c.GetUint64("userId")
	symbol := c.Query("symbol")
	list, err := h.positionService.ListViewByUser(userID, symbol)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}

func (h *PerpetualPositionHandler) Detail(c *gin.Context) {
	userID := c.GetUint64("userId")
	symbol := c.Query("symbol")
	side := model.PerpetualPositionSide(c.Query("positionSide"))
	position, err := h.positionService.GetOne(userID, symbol, side)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", position)
}

// Close 提交只减仓委托，用于市价或限价部分平仓、全部平仓。
// 平仓不会直接改仓位，仍然要先进入撮合流程；只有成交部分才会减少仓位并结算盈亏。
func (h *PerpetualPositionHandler) Close(c *gin.Context) {
	userID := c.GetUint64("userId")
	var req struct {
		Symbol       string  `json:"symbol"`
		PositionSide string  `json:"positionSide"`
		Type         string  `json:"type"`
		Price        float64 `json:"price"`
		Amount       float64 `json:"amount"`
		MarkPrice    float64 `json:"markPrice"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	side := model.PerpetualPositionSide(req.PositionSide)
	position, err := h.positionService.GetOne(userID, req.Symbol, side)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Fail(c, 400, "暂无可平仓位")
		return
	}
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	if position == nil || position.Amount <= 0 {
		response.Fail(c, 400, "暂无可平仓位")
		return
	}
	if req.Amount <= 0 || req.Amount > position.Amount {
		response.Fail(c, 400, "平仓数量错误")
		return
	}

	orderType := model.PerpetualOrderType(req.Type)
	if orderType == "" {
		orderType = model.PerpetualOrderTypeMarket
	}
	if orderType != model.PerpetualOrderTypeMarket && orderType != model.PerpetualOrderTypeLimit {
		response.Fail(c, 400, "平仓方式错误")
		return
	}
	if orderType == model.PerpetualOrderTypeLimit && req.Price <= 0 {
		response.Fail(c, 400, "限价平仓价格必填")
		return
	}

	orderSide := model.PerpetualOrderSideSell
	if side == model.PerpetualPositionSideShort {
		orderSide = model.PerpetualOrderSideBuy
	}
	order, err := h.orderService.CreateOrder(userID, service.PerpetualCreateOrderRequest{
		Symbol:       position.Symbol,
		Side:         orderSide,
		Type:         orderType,
		PositionSide: position.PositionSide,
		MarginMode:   position.MarginMode,
		ReduceOnly:   true,
		Price:        req.Price,
		Amount:       req.Amount,
		Leverage:     position.Leverage,
	}, req.MarkPrice)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, buildCloseOrderMessage(order), order)
}

// buildCloseOrderMessage 根据平仓委托状态返回更准确的前端提示。
func buildCloseOrderMessage(order *model.PerpetualOrder) string {
	if order == nil {
		return "平仓委托已提交"
	}
	if order.Status == model.PerpetualOrderStatusCompleted {
		return "平仓成交成功"
	}
	if order.Status == model.PerpetualOrderStatusPartial {
		return "平仓部分成交，剩余数量等待成交"
	}
	if order.Status == model.PerpetualOrderStatusWaiting {
		return "平仓委托已提交，等待成交"
	}
	return "平仓委托已提交"
}
