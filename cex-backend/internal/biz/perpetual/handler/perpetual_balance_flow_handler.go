package handler

import (
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/web/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PerpetualBalanceFlowHandler struct {
	flowService *service.PerpetualBalanceFlowService
}

func NewPerpetualBalanceFlowHandler(flowService *service.PerpetualBalanceFlowService) *PerpetualBalanceFlowHandler {
	return &PerpetualBalanceFlowHandler{flowService: flowService}
}

func (h *PerpetualBalanceFlowHandler) List(c *gin.Context) {
	userID := c.GetUint64("userId")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	list, err := h.flowService.ListByUser(userID, limit)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}
