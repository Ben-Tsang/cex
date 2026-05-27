package router

import (
	"cex_backend/internal/biz/auth/handler"

	"github.com/gin-gonic/gin"
)

type AuthRoute struct {
	authHandler *handler.AuthHandler
}

func NewAuthRoute(authHandler *handler.AuthHandler) *AuthRoute {
	return &AuthRoute{authHandler: authHandler}
}

func (a *AuthRoute) Register(r *gin.Engine) {
	g := r.Group("/auth")
	{
		g.POST("/register", a.authHandler.Register) // 用户注册，成功后返回登录 token。
		g.POST("/login", a.authHandler.Login)       // 用户登录，校验用户名和密码。
		g.GET("/nonce", a.authHandler.Nonce)        // 获取钱包登录随机数，保留兼容旧流程。
	}
}
