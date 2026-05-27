package handler

import (
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/web/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

// PerpetualRiskEventHandler 处理永续合约风控中心接口。
type PerpetualRiskEventHandler struct {
	riskEventService *service.PerpetualRiskEventService
}

// NewPerpetualRiskEventHandler 创建永续合约风控中心处理器。
func NewPerpetualRiskEventHandler(riskEventService *service.PerpetualRiskEventService) *PerpetualRiskEventHandler {
	return &PerpetualRiskEventHandler{riskEventService: riskEventService}
}

// Dashboard 查询永续合约风控中心看板。
func (h *PerpetualRiskEventHandler) Dashboard(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	data, err := h.riskEventService.Dashboard(limit)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", data)
}
