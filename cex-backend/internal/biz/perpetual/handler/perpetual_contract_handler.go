package handler

import (
	"cex_backend/internal/biz/perpetual/model"
	"cex_backend/internal/biz/perpetual/service"
	"cex_backend/internal/support/dto"
	"cex_backend/internal/support/web/response"

	"github.com/gin-gonic/gin"
)

type PerpetualContractHandler struct {
	contractService *service.PerpetualContractService
}

type perpetualContractDeleteReq struct {
	ID uint `json:"id" binding:"required"` // 永续合约配置 ID。
}

func NewPerpetualContractHandler(contractService *service.PerpetualContractService) *PerpetualContractHandler {
	return &PerpetualContractHandler{contractService: contractService}
}

func (h *PerpetualContractHandler) List(c *gin.Context) {
	list, err := h.contractService.ListEnabled()
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", list)
}

func (h *PerpetualContractHandler) AdminList(c *gin.Context) {
	var req dto.PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	pageResult, err := h.contractService.PageList(c, req)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", pageResult)
}

func (h *PerpetualContractHandler) Detail(c *gin.Context) {
	symbol := c.Query("symbol")
	detail, err := h.contractService.GetBySymbol(symbol)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "success", detail)
}

func (h *PerpetualContractHandler) Create(c *gin.Context) {
	var req model.PerpetualContract
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	if err := h.contractService.Create(&req); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "创建成功", req)
}

func (h *PerpetualContractHandler) Update(c *gin.Context) {
	var req model.PerpetualContract
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	if err := h.contractService.Update(&req); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "更新成功", req)
}

func (h *PerpetualContractHandler) Delete(c *gin.Context) {
	var req perpetualContractDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	if err := h.contractService.Delete(req.ID); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, "删除成功", nil)
}
