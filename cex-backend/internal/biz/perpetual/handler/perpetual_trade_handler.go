package handler

import (
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/web/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PerpetualTradeHandler struct {
	tradeService *service.PerpetualTradeService
}

func NewPerpetualTradeHandler(tradeService *service.PerpetualTradeService) *PerpetualTradeHandler {
	return &PerpetualTradeHandler{tradeService: tradeService}
}

func (h *PerpetualTradeHandler) List(c *gin.Context) {
	userID := c.GetUint64("userId")
	symbol := c.Query("symbol")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	list, err := h.tradeService.ListByUser(userID, symbol, limit)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}
