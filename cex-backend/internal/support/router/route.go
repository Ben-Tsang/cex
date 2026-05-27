package router

import "github.com/gin-gonic/gin"

type Route interface {
	Register(r *gin.Engine)
}

type RouteGroup struct {
	routes []Route
}

func NewRouteGroup(routes ...Route) *RouteGroup {
	return &RouteGroup{routes: routes}
}

func (g *RouteGroup) Register(r *gin.Engine) {
	for _, route := range g.routes {
		if route != nil {
			route.Register(r)
		}
	}
}
