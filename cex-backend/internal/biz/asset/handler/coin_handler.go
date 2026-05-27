package handler

import (
	"cex_backend/internal/biz/asset/model"
	"cex_backend/internal/biz/asset/service"
	"cex_backend/internal/support/dto"
	"cex_backend/internal/support/web/response"
	"fmt"

	"github.com/gin-gonic/gin"
)

type CoinHandler struct {
	coinService *service.CoinService
}

func NewCoinHandler(coinService *service.CoinService) *CoinHandler {
	return &CoinHandler{coinService: coinService}
}

// List 分页列表
func (h *CoinHandler) List(c *gin.Context) {
	var req dto.PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(c, -1, fmt.Sprintf("分页参数解析失败：%s", err.Error()))
		return
	}

	pageResult, err := h.coinService.PageList(c, req)
	if err != nil {
		response.Fail(c, -1, "查询失败")
		return
	}

	response.OK(c, "", pageResult)
}

// ------------------------------
// 创建币种
// ------------------------------
type CreateCoinReq struct {
	CoinCode    string `json:"coinCode" binding:"required"`
	CoinName    string `json:"coinName" binding:"required"`
	Precision   int    `json:"precision" binding:"required"`
	CanDeposit  bool   `json:"canDeposit"`
	CanWithdraw bool   `json:"canWithdraw"`
	IsQuote     bool   `json:"isQuote"`
	Status      int    `json:"status"`
}

func (h *CoinHandler) Create(c *gin.Context) {
	var req CreateCoinReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	coin := &model.Coin{
		CoinCode:    req.CoinCode,
		CoinName:    req.CoinName,
		Precision:   req.Precision,
		CanDeposit:  req.CanDeposit,
		CanWithdraw: req.CanWithdraw,
		IsQuote:     req.IsQuote,
		Status:      req.Status,
	}

	err := h.coinService.Create(coin)
	if err != nil {
		response.Fail(c, 500, "创建失败")
		return
	}

	response.OK(c, "创建成功", nil)
}

// ------------------------------
// ✅ 已修复：更新币种（完全不报错）
// ------------------------------
type UpdateCoinReq struct {
	ID          uint   `json:"id" binding:"required"`
	CoinCode    string `json:"coinCode" binding:"required"`
	CoinName    string `json:"coinName" binding:"required"`
	Precision   int    `json:"precision" binding:"required"`
	CanDeposit  bool   `json:"canDeposit"`
	CanWithdraw bool   `json:"canWithdraw"`
	IsQuote     bool   `json:"isQuote"`
	Status      int    `json:"status"`
}

func (h *CoinHandler) Update(c *gin.Context) {
	var req UpdateCoinReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	// ✅ 正确写法
	coin := &model.Coin{
		CoinCode:    req.CoinCode,
		CoinName:    req.CoinName,
		Precision:   req.Precision,
		CanDeposit:  req.CanDeposit,
		CanWithdraw: req.CanWithdraw,
		IsQuote:     req.IsQuote,
		Status:      req.Status,
	}
	coin.ID = req.ID // 单独设置 ID

	err := h.coinService.Update(coin)
	if err != nil {
		response.Fail(c, 500, "更新失败")
		return
	}

	response.OK(c, "更新成功", nil)
}

// ------------------------------
// 删除币种
// ------------------------------
func (h *CoinHandler) Delete(c *gin.Context) {
	var req struct {
		ID uint `json:"id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	err := h.coinService.Delete(req.ID)
	if err != nil {
		response.Fail(c, 500, "删除失败")
		return
	}

	response.OK(c, "删除成功", nil)
}

// List 分页列表
func (h *CoinHandler) PageList(c *gin.Context) {
	var req dto.PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(c, -1, "分页参数解析失败："+err.Error())
		return
	}

	// ✅ 这里已经是泛型了
	pageResult, err := h.coinService.PageList(c, req)
	if err != nil {
		response.Fail(c, -1, "查询失败")
		return
	}

	response.OK(c, "", pageResult)
}

// ------------------------------
// 用户端：获取可充值的计价币列表（充值中心用）
// ------------------------------
func (h *CoinHandler) ListQuoteDepositCoins(c *gin.Context) {
	coins, err := h.coinService.ListQuoteDepositCoins()
	if err != nil {
		response.Fail(c, 500, "获取充值币种失败")
		return
	}
	response.OK(c, "", coins)
}
