package router

import (
	"cex_backend/internal/biz/spot/handler"

	"github.com/gin-gonic/gin"
)

type MarketRoute struct {
	marketHandler *handler.MarketHandler
}

func NewOrderBookRoute(h *handler.MarketHandler) *MarketRoute {
	return &MarketRoute{marketHandler: h}
}

func (obr *MarketRoute) Register(r *gin.Engine) {
	/*g := r.Group("/api/v1/user/market")
	{
		g.GET("/depth", obr.marketHandler.Depth)
	}*/
}
