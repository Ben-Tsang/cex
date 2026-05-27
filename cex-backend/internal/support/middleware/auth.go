package middleware

import (
	authModel "cex_backend/internal/biz/auth/model"
	"cex_backend/internal/support/auth"
	"cex_backend/internal/support/web/response"
	"strings"

	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		token = strings.TrimPrefix(token, "Bearer ")
		if token == "" {
			response.Fail(c, 401, "未登录")
			c.Abort()
			return
		}
		claims, err := auth.ParseToken(token)
		if err != nil {
			response.Fail(c, 401, "登录已失效")
			c.Abort()
			return
		}
		c.Set("userId", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// Admin 校验当前登录用户是否拥有管理台权限。
func Admin() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		token = strings.TrimPrefix(token, "Bearer ")
		if token == "" {
			response.Fail(c, 401, "未登录")
			c.Abort()
			return
		}
		claims, err := auth.ParseToken(token)
		if err != nil {
			response.Fail(c, 401, "登录已失效")
			c.Abort()
			return
		}
		if claims.Role != authModel.RoleAdmin {
			response.Fail(c, 403, "无管理台权限")
			c.Abort()
			return
		}
		c.Set("userId", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// SuperAdmin 校验当前登录用户是否为默认超级管理员 admin。
// 只有该账号可以创建或移除其他管理员账号，避免普通管理员继续扩权。
func SuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		token = strings.TrimPrefix(token, "Bearer ")
		if token == "" {
			response.Fail(c, 401, "未登录")
			c.Abort()
			return
		}
		claims, err := auth.ParseToken(token)
		if err != nil {
			response.Fail(c, 401, "登录已失效")
			c.Abort()
			return
		}
		if claims.Role != authModel.RoleAdmin || claims.Username != "admin" {
			response.Fail(c, 403, "只有 admin 可以管理管理员账号")
			c.Abort()
			return
		}
		c.Set("userId", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}
