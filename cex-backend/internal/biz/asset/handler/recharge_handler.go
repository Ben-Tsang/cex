package handler

import (
	"cex_backend/internal/biz/asset/service"
	"cex_backend/internal/support/web/response"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RechargeHandler struct {
	rechargeService *service.RechargeService
}

func NewRechargeHandler(rs *service.RechargeService) *RechargeHandler {
	return &RechargeHandler{rechargeService: rs}
}

type RechargeReq struct {
	Symbol string  `json:"symbol" binding:"required"`
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

func (h *RechargeHandler) ManualRecharge(c *gin.Context) {
	// 【修复】这里必须判断 userId 是否存在
	uid := c.GetUint64("userId")
	fmt.Println("uid:", uid)
	/*userId, ok := uid.(uint)
	if !ok {
		response.Fail(c, 401, "用户ID格式错误")
		return
	}*/

	var req RechargeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	// 传入正确的 userId，并返回本次生成的充值流水，方便前端立即展示记录。
	log, err := h.rechargeService.ManualRechargeWithLog(uid, req.Symbol, req.Amount)
	if err != nil {
		response.Fail(c, 500, "充值失败："+err.Error())
		return
	}

	response.OK(c, "充值成功", log)
}

// List 查询当前用户最近充值记录。
func (h *RechargeHandler) List(c *gin.Context) {
	uid := c.GetUint64("userId")
	symbol := c.Query("symbol")
	pageNo, _ := strconv.Atoi(c.DefaultQuery("pageNo", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", c.DefaultQuery("limit", "20")))
	minAmount, _ := strconv.ParseFloat(c.DefaultQuery("minAmount", "0"), 64)
	list, err := h.rechargeService.ListRechargeLogs(uid, symbol, pageNo, pageSize, minAmount)
	if err != nil {
		response.Fail(c, 500, "查询充值记录失败："+err.Error())
		return
	}
	response.OK(c, "", list)
}
