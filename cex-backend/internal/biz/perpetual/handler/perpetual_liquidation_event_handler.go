package handler

import (
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/web/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

// PerpetualLiquidationEventHandler 处理永续合约强平事件接口。
type PerpetualLiquidationEventHandler struct {
	liquidationEventService *service.PerpetualLiquidationEventService
}

// NewPerpetualLiquidationEventHandler 创建永续合约强平事件处理器。
func NewPerpetualLiquidationEventHandler(liquidationEventService *service.PerpetualLiquidationEventService) *PerpetualLiquidationEventHandler {
	return &PerpetualLiquidationEventHandler{liquidationEventService: liquidationEventService}
}

// List 查询最近强平事件。
func (h *PerpetualLiquidationEventHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	list, err := h.liquidationEventService.ListRecent(limit)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}
