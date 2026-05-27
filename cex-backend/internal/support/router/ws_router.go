package router

import (
	wsCore "cex_backend/internal/support/websocket/core"

	"github.com/gin-gonic/gin"
)

type WsRoute struct {
	manager *wsCore.Manager
}

func NewWsRoute(manager *wsCore.Manager) *WsRoute {
	return &WsRoute{manager: manager}
}

func (r *WsRoute) Register(engine *gin.Engine) {
	engine.GET("/ws", r.manager.Handle)
	engine.GET("/ws/public", r.manager.Handle)
	engine.GET("/ws/private", r.manager.Handle)
}
