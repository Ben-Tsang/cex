package handler

import (
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/web/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

// PerpetualOrderHandler 处理永续合约委托相关 HTTP 请求。
type PerpetualOrderHandler struct {
	orderService *service.PerpetualOrderService
}

// NewPerpetualOrderHandler 创建永续合约委托处理器。
func NewPerpetualOrderHandler(orderService *service.PerpetualOrderService) *PerpetualOrderHandler {
	return &PerpetualOrderHandler{orderService: orderService}
}

// Create 创建永续合约委托。
func (h *PerpetualOrderHandler) Create(c *gin.Context) {
	userID := c.GetUint64("userId")
	var req struct {
		service.PerpetualCreateOrderRequest
		MarkPrice float64 `json:"markPrice"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	order, err := h.orderService.CreateOrder(userID, req.PerpetualCreateOrderRequest, req.MarkPrice)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "下单成功", order)
}

// Risk 预估永续合约下单风险。
func (h *PerpetualOrderHandler) Risk(c *gin.Context) {
	var req struct {
		service.PerpetualCreateOrderRequest
		MarkPrice float64 `json:"markPrice"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	estimate, err := h.orderService.EstimateRisk(req.PerpetualCreateOrderRequest, req.MarkPrice)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", estimate)
}

// Open 查询永续合约当前委托。
func (h *PerpetualOrderHandler) Open(c *gin.Context) {
	userID := c.GetUint64("userId")
	symbol := c.Query("symbol")
	list, err := h.orderService.OpenOrders(userID, symbol)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}

// History 查询永续合约历史委托。
func (h *PerpetualOrderHandler) History(c *gin.Context) {
	userID := c.GetUint64("userId")
	symbol := c.Query("symbol")
	list, err := h.orderService.HistoryOrders(userID, symbol)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}

// Cancel 撤销永续合约当前委托。
func (h *PerpetualOrderHandler) Cancel(c *gin.Context) {
	userID := c.GetUint64("userId")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Fail(c, 400, "订单ID错误")
		return
	}
	order, err := h.orderService.CancelOrder(userID, uint(id))
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "撤单成功", order)
}
