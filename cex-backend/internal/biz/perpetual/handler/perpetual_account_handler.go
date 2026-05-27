package handler

import (
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/web/response"

	"github.com/gin-gonic/gin"
)

type PerpetualAccountHandler struct {
	accountService *service.PerpetualAccountService
}

type perpetualTransferInReq struct {
	SettleCoin string  `json:"settleCoin"`
	Amount     float64 `json:"amount" binding:"required,gt=0"`
}

type perpetualTransferOutReq struct {
	SettleCoin string  `json:"settleCoin"`
	Amount     float64 `json:"amount" binding:"required,gt=0"`
}

func NewPerpetualAccountHandler(accountService *service.PerpetualAccountService) *PerpetualAccountHandler {
	return &PerpetualAccountHandler{accountService: accountService}
}

func (h *PerpetualAccountHandler) Detail(c *gin.Context) {
	userID := c.GetUint64("userId")
	account, err := h.accountService.GetByUserID(userID)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", account)
}

func (h *PerpetualAccountHandler) TransferIn(c *gin.Context) {
	userID := c.GetUint64("userId")
	var req perpetualTransferInReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "划入金额不能为空")
		return
	}
	account, err := h.accountService.TransferIn(userID, req.SettleCoin, req.Amount)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", account)
}

func (h *PerpetualAccountHandler) TransferOut(c *gin.Context) {
	userID := c.GetUint64("userId")
	var req perpetualTransferOutReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "划出金额不能为空")
		return
	}
	account, err := h.accountService.TransferOut(userID, req.SettleCoin, req.Amount)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", account)
}
