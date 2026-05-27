package router

import (
	"cex_backend/internal/biz/asset/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type CoinRoute struct {
	coinHandler *handler.CoinHandler
}

func NewCoinRoute(coinHandler *handler.CoinHandler) *CoinRoute {
	return &CoinRoute{coinHandler: coinHandler}
}

func (c *CoinRoute) Register(r *gin.Engine) {
	g := r.Group("/api/v1/admin/coin")
	{
		g.Use(middleware.Admin())
		g.GET("/list", c.coinHandler.List)      // 管理员查询币种列表。
		g.POST("/create", c.coinHandler.Create) // 管理员创建币种。
		g.POST("/update", c.coinHandler.Update) // 管理员更新币种。
		g.POST("/delete", c.coinHandler.Delete) // 管理员删除币种。
	}

	userGroup := r.Group("/api/v1/user/coin")
	{
		userGroup.Use(middleware.Auth())
		userGroup.GET("/quote-deposit", c.coinHandler.ListQuoteDepositCoins)
	}
}
