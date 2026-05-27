package handler

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/web/response"
	"time"

	"github.com/gin-gonic/gin"
)

// PerpetualFundingRateHandler 处理永续合约资金费率接口。
type PerpetualFundingRateHandler struct {
	fundingRateService *service.PerpetualFundingRateService
}

// NewPerpetualFundingRateHandler 创建永续合约资金费率处理器。
func NewPerpetualFundingRateHandler(fundingRateService *service.PerpetualFundingRateService) *PerpetualFundingRateHandler {
	return &PerpetualFundingRateHandler{fundingRateService: fundingRateService}
}

// Latest 查询指定合约最近一条资金费率。
func (h *PerpetualFundingRateHandler) Latest(c *gin.Context) {
	symbol := c.Query("symbol")
	rate, err := h.fundingRateService.Latest(symbol)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", rate)
}

// Create 创建一条资金费率记录。
func (h *PerpetualFundingRateHandler) Create(c *gin.Context) {
	var req model.PerpetualFundingRate
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	if err := h.fundingRateService.Create(&req); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "创建成功", req)
}

// Pending 查询已经到期但尚未结算的资金费率记录。
func (h *PerpetualFundingRateHandler) Pending(c *gin.Context) {
	list, err := h.fundingRateService.ListPending(time.Now())
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}

// SettlePending 结算已经到期但尚未结算的资金费率记录。
func (h *PerpetualFundingRateHandler) SettlePending(c *gin.Context) {
	result, err := h.fundingRateService.SettlePending(time.Now())
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "结算成功", result)
}
