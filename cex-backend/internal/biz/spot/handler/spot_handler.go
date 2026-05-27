package handler

import (
	"cex_backend/internal/biz/spot/service"
	"cex_backend/internal/support/web/response"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SpotHandler struct {
	pairService *service.PairService
	spotService *service.SpotService
}

func NewSpotHandler(
	pairService *service.PairService,
	spotService *service.SpotService,
) *SpotHandler {
	return &SpotHandler{
		pairService: pairService,
		spotService: spotService,
	}
}

// ------------------------------
// 交易对
// ------------------------------
func (h *SpotHandler) GetPairList(c *gin.Context) {
	list, err := h.pairService.GetEnabledList()
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}

func (h *SpotHandler) GetPairDetail(c *gin.Context) {
	symbol := c.Query("symbol")
	detail, err := h.pairService.GetEnabledDetail(symbol)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", detail)
}

// ------------------------------
// 行情
// ------------------------------
func (h *SpotHandler) GetKline(c *gin.Context) {
	symbol := c.Query("symbol")
	interval := c.Query("interval")
	startTime := c.Query("startTime")
	endTime := c.Query("endTime")

	log.Printf("【Spot - GetKline】请求参数 => symbol: %s | interval: %s | startTime: %s | endTime: %s",
		symbol, interval, startTime, endTime)

	data, err := h.spotService.GetKline(symbol, interval, startTime, endTime)
	if err != nil {
		log.Printf("【Spot - GetKline】查询失败: %v", err)
		response.Fail(c, 500, err.Error())
		return
	}

	// ✅ 安全获取长度（不会报错）
	count := 0
	if data != nil {
		count = len(data)
	}
	log.Printf("【Spot - GetKline】查询成功 symbol: %s 数据条数: %d", symbol, count)

	response.OK(c, "success", data)
}

func (h *SpotHandler) GetTicker24h(c *gin.Context) {
	symbol := c.Query("symbol")
	data, err := h.spotService.GetTicker24h(symbol)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", data)
}

func (h *SpotHandler) GetDepth(c *gin.Context) {
	symbol := c.Query("symbol")
	limitStr := c.DefaultQuery("limit", "20")
	limit, _ := strconv.Atoi(limitStr)

	data, err := h.spotService.GetDepth(symbol, limit)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", data)
}

func (h *SpotHandler) GetTrades(c *gin.Context) {
	symbol := c.Query("symbol")
	limitStr := c.DefaultQuery("limit", "20")
	limit, _ := strconv.Atoi(limitStr)

	data, err := h.spotService.GetTrades(symbol, limit)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", data)
}

// ------------------------------
// 用户资产（直接用 UserBalance）
// ------------------------------
func (h *SpotHandler) GetUserBalance(c *gin.Context) {
	userId := c.GetUint64("userId")
	data, err := h.spotService.GetUserBalance(userId)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", data)
}
