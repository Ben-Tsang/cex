package router

import (
	"cex_backend/internal/biz/spot/handler"
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

type PairRoute struct {
	pairHandler *handler.PairHandler
}

func NewPairRoute(pairHandler *handler.PairHandler) *PairRoute {
	return &PairRoute{pairHandler: pairHandler}
}

func (m *PairRoute) Register(r *gin.Engine) {
	g := r.Group("/api/v1/admin/pair")
	{
		g.Use(middleware.Admin())
		g.GET("/list", m.pairHandler.List)      // 管理员查询现货交易对列表。
		g.POST("/create", m.pairHandler.Create) // 管理员创建现货交易对。
		g.POST("/update", m.pairHandler.Update) // 管理员更新现货交易对。
		g.POST("/delete", m.pairHandler.Delete) // 管理员删除现货交易对。
	}
}
