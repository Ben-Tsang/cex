package handler

import (
	"cex_backend/internal/biz/spot/model"
	"cex_backend/internal/biz/spot/service"
	"cex_backend/internal/support/dto"
	"cex_backend/internal/support/web/response"

	"github.com/gin-gonic/gin"
)

type PairHandler struct {
	marketService *service.PairService
}

func NewPairHandler(pairService *service.PairService) *PairHandler {
	return &PairHandler{marketService: pairService}
}

// 分页列表
func (h *PairHandler) List(c *gin.Context) {
	var req dto.PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(c, -1, "参数错误")
		return
	}

	pageResult, err := h.marketService.PageList(c, req)
	if err != nil {
		response.Fail(c, -1, "查询失败")
		return
	}

	response.OK(c, "", pageResult)
}

// 创建
type CreatePairReq struct {
	Symbol          string  `json:"symbol" binding:"required"`
	Name            string  `json:"name" binding:"required"`
	BaseCoin        string  `json:"baseCoin" binding:"required"`
	QuoteCoin       string  `json:"quoteCoin" binding:"required"`
	PricePrecision  int     `json:"pricePrecision"`
	AmountPrecision int     `json:"amountPrecision"`
	MinAmount       float64 `json:"minAmount"`
	MinTotal        float64 `json:"minTotal"`
	Status          int     `json:"status"`
}

func (h *PairHandler) Create(c *gin.Context) {
	var req CreatePairReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	market := &model.Pair{
		Symbol:          req.Symbol,
		Name:            req.Name,
		BaseCoin:        req.BaseCoin,
		QuoteCoin:       req.QuoteCoin,
		PricePrecision:  req.PricePrecision,
		AmountPrecision: req.AmountPrecision,
		MinAmount:       req.MinAmount,
		MinTotal:        req.MinTotal,
		Status:          req.Status,
	}

	err := h.marketService.Create(market)
	if err != nil {
		response.Fail(c, 500, "创建失败")
		return
	}
	response.OK(c, "创建成功", nil)
}

// 修改 ✅
type UpdatePairReq struct {
	ID              uint    `json:"id" binding:"required"`
	Symbol          string  `json:"symbol" binding:"required"`
	Name            string  `json:"name" binding:"required"`
	BaseCoin        string  `json:"baseCoin" binding:"required"`
	QuoteCoin       string  `json:"quoteCoin" binding:"required"`
	PricePrecision  int     `json:"pricePrecision"`
	AmountPrecision int     `json:"amountPrecision"`
	MinAmount       float64 `json:"minAmount"`
	MinTotal        float64 `json:"minTotal"`
	Status          int     `json:"status"`
}

func (h *PairHandler) Update(c *gin.Context) {
	var req UpdatePairReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	market := &model.Pair{
		Symbol:          req.Symbol,
		Name:            req.Name,
		BaseCoin:        req.BaseCoin,
		QuoteCoin:       req.QuoteCoin,
		PricePrecision:  req.PricePrecision,
		AmountPrecision: req.AmountPrecision,
		MinAmount:       req.MinAmount,
		MinTotal:        req.MinTotal,
		Status:          req.Status,
	}
	market.ID = req.ID

	err := h.marketService.Update(market)
	if err != nil {
		response.Fail(c, 500, "更新失败")
		return
	}

	response.OK(c, "更新成功", nil)
}

// 删除 ✅
func (h *PairHandler) Delete(c *gin.Context) {
	var req struct {
		ID uint `json:"id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	err := h.marketService.Delete(req.ID)
	if err != nil {
		response.Fail(c, 500, "删除失败")
		return
	}

	response.OK(c, "删除成功", nil)
}
