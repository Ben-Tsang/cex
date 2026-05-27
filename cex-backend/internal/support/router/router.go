package router

import (
	"cex_backend/internal/support/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(routeGroup *RouteGroup) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Logger(), gin.Recovery(), middleware.Cors())
	if routeGroup != nil {
		routeGroup.Register(r)
	}
	return r
}
