package handler

import (
	"cex_backend/internal/biz/spot/model"
	"cex_backend/internal/biz/spot/service"
	"cex_backend/internal/support/web/response"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(os *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: os}
}

// Create 创建订单（下单）【修复增强版】
func (h *OrderHandler) Create(c *gin.Context) {
	userId := c.GetUint64("userId")

	var req model.OrderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	// 1. 基础校验
	if req.Amount <= 0 {
		response.Fail(c, 400, "数量必须大于0")
		return
	}
	if req.Type.IsLimit() && req.Price <= 0 {
		response.Fail(c, 400, "价格必须大于0")
		return
	}

	// 2. 生成订单号（唯一）
	orderNo := fmt.Sprintf("O%d%d", time.Now().UnixMilli(), userId)

	// 3. 构建订单
	order := &model.Order{
		OrderNo:    orderNo,
		UserID:     userId,
		Symbol:     req.Symbol,
		Side:       req.Side,
		Type:       req.Type,
		Price:      req.Price,
		Amount:     req.Amount,
		Total:      req.Price * req.Amount,
		Status:     model.OrderStatusWaiting,
		DealAmount: 0,
		DealTotal:  0,
		Fee:        0,
	}

	// ==============================================
	// 这里后面会加入：资产检查 + 冻结资产
	// 现在先保存订单，保证流程能跑
	// ==============================================

	err := h.orderService.Create(order)
	if err != nil {
		response.Fail(c, 500, "下单失败："+err.Error())
		return
	}

	response.OK(c, "下单成功", order)
}

// Cancel 撤单
// Cancel 撤单接口
func (h *OrderHandler) Cancel(c *gin.Context) {
	// 接收参数
	var req struct {
		OrderID    uint `json:"order_id"`
		OrderIDAlt uint `json:"orderId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"msg": "参数错误"})
		return
	}
	if req.OrderID == 0 {
		req.OrderID = req.OrderIDAlt
	}
	if req.OrderID == 0 {
		c.JSON(400, gin.H{"msg": "参数错误"})
		return
	}

	// 获取当前用户ID
	userId := c.GetUint64("userId")

	// 调用 service
	err := h.orderService.Cancel(userId, req.OrderID)
	if err != nil {
		c.JSON(400, gin.H{"msg": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "msg": "撤销成功"})
}

// Open 待成交 / 部分成交
func (h *OrderHandler) Open(c *gin.Context) {
	userId := c.GetUint64("userId")
	symbol := c.Query("symbol")
	list, err := h.orderService.OpenOrders(userId, symbol)
	if err != nil {
		response.Fail(c, 500, "获取失败")
		return
	}
	response.OK(c, "", list)
}

func (h *OrderHandler) Trades(c *gin.Context) {
	userId := c.GetUint64("userId")
	var req struct {
		OrderID uint `form:"order_id"`
	}
	if err := c.ShouldBindQuery(&req); err != nil || req.OrderID == 0 {
		response.Fail(c, 400, "参数错误")
		return
	}

	list, err := h.orderService.OrderTrades(userId, req.OrderID)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, "", list)
}

// History 已成交 / 已取消
func (h *OrderHandler) History(c *gin.Context) {
	userId := c.GetUint64("userId")
	symbol := c.Query("symbol")
	list, err := h.orderService.HistoryOrders(userId, symbol)
	if err != nil {
		response.Fail(c, 500, "获取失败")
		return
	}
	response.OK(c, "", list)
}

// List 所有订单
func (h *OrderHandler) List(c *gin.Context) {
	userId := c.GetUint64("userId")
	list, err := h.orderService.ListUserOrders(userId)
	if err != nil {
		response.Fail(c, 500, "获取失败")
		return
	}
	response.OK(c, "", list)
}
