package handler

import (
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/web/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

// PerpetualInsuranceFundHandler 处理永续合约保险基金接口。
type PerpetualInsuranceFundHandler struct {
	insuranceFundService *service.PerpetualInsuranceFundService
}

// NewPerpetualInsuranceFundHandler 创建永续合约保险基金处理器。
func NewPerpetualInsuranceFundHandler(insuranceFundService *service.PerpetualInsuranceFundService) *PerpetualInsuranceFundHandler {
	return &PerpetualInsuranceFundHandler{insuranceFundService: insuranceFundService}
}

// Detail 查询保险基金余额。
func (h *PerpetualInsuranceFundHandler) Detail(c *gin.Context) {
	settleCoin := c.DefaultQuery("settleCoin", "USDT")
	fund, err := h.insuranceFundService.Detail(settleCoin)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", fund)
}

// Flows 查询保险基金流水。
func (h *PerpetualInsuranceFundHandler) Flows(c *gin.Context) {
	settleCoin := c.DefaultQuery("settleCoin", "USDT")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	list, err := h.insuranceFundService.ListFlows(settleCoin, limit)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}

// InjectRequest 是保险基金注资请求。
type InjectRequest struct {
	SettleCoin string  `json:"settleCoin"`
	Amount     float64 `json:"amount"`
	Remark     string  `json:"remark"`
}

// Inject 后台手动向保险基金注资。
func (h *PerpetualInsuranceFundHandler) Inject(c *gin.Context) {
	var req InjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	fund, err := h.insuranceFundService.Inject(req.SettleCoin, req.Amount, req.Remark)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "注资成功", fund)
}
