package handler

import (
	"github.com/gin-gonic/gin"
)

// MarketHandler 专门处理盘口、行情、订单簿
type MarketHandler struct {
}

func NewMarketHandler() *MarketHandler {
	return &MarketHandler{}
}

// Depth 获取盘口深度（买盘+卖盘）
func (h *MarketHandler) Depth(c *gin.Context) {

}
