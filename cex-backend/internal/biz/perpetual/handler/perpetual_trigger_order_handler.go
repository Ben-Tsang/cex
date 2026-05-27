package handler

import (
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/web/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

// PerpetualTriggerOrderHandler 处理永续合约止盈止损条件单 HTTP 请求。
type PerpetualTriggerOrderHandler struct {
	triggerService *service.PerpetualTriggerOrderService
}

// NewPerpetualTriggerOrderHandler 创建永续合约条件单处理器。
func NewPerpetualTriggerOrderHandler(triggerService *service.PerpetualTriggerOrderService) *PerpetualTriggerOrderHandler {
	return &PerpetualTriggerOrderHandler{triggerService: triggerService}
}

// List 查询当前用户止盈止损条件单列表。
func (h *PerpetualTriggerOrderHandler) List(c *gin.Context) {
	userID := c.GetUint64("userId")
	symbol := c.Query("symbol")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	list, err := h.triggerService.ListByUser(userID, symbol, limit)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}
