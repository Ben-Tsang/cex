package handler

import (
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/web/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

// PerpetualMarketHandler 处理永续合约公开行情请求。
type PerpetualMarketHandler struct {
	marketService *service.PerpetualMarketService
	orderService  *service.PerpetualOrderService
}

// NewPerpetualMarketHandler 创建永续合约行情处理器。
func NewPerpetualMarketHandler(marketService *service.PerpetualMarketService, orderService *service.PerpetualOrderService) *PerpetualMarketHandler {
	return &PerpetualMarketHandler{marketService: marketService, orderService: orderService}
}

// Depth 查询永续合约订单簿深度。
func (h *PerpetualMarketHandler) Depth(c *gin.Context) {
	symbol := c.Query("symbol")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "16"))
	data, err := h.marketService.GetDepth(symbol, limit)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", data)
}

// Trades 查询永续合约公开最新成交。
func (h *PerpetualMarketHandler) Trades(c *gin.Context) {
	symbol := c.Query("symbol")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "24"))
	list, err := h.marketService.GetRecentTrades(symbol, limit)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}

// Price 查询永续合约最新价、指数价、标记价和实时资金费率估算。
func (h *PerpetualMarketHandler) Price(c *gin.Context) {
	symbol := c.Query("symbol")
	data, err := h.marketService.GetPrice(symbol)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	if h.orderService != nil {
		if markPrice, ok := data["markPrice"].(float64); ok && markPrice > 0 {
			if err := h.orderService.UpdateMarkPriceAndTrigger(symbol, markPrice); err != nil {
				response.Fail(c, 500, err.Error())
				return
			}
		}
	}
	response.OK(c, "success", data)
}

// Kline 查询永续合约 K 线。
func (h *PerpetualMarketHandler) Kline(c *gin.Context) {
	symbol := c.Query("symbol")
	interval := c.DefaultQuery("interval", "1m")
	startTime := c.Query("startTime")
	endTime := c.Query("endTime")
	list, err := h.marketService.GetKline(symbol, interval, startTime, endTime)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}
