package handler

import (
	"cex_backend/internal/biz/asset/service"
	"cex_backend/internal/support/web/response"

	"github.com/gin-gonic/gin"
)

type UserBalanceHandler struct {
	balanceService *service.UserBalanceService
}

func NewUserBalanceHandler(bs *service.UserBalanceService) *UserBalanceHandler {
	return &UserBalanceHandler{balanceService: bs}
}

func (h *UserBalanceHandler) List(c *gin.Context) {
	uid := c.GetUint64("userId")
	list, err := h.balanceService.ListUserBalances(uid) // ✅ 现在完全匹配
	if err != nil {
		response.Fail(c, 500, "获取失败")
		return
	}
	response.OK(c, "", list)
}
