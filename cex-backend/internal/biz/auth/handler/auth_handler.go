package handler

import (
	"cex_backend/internal/biz/auth/model"
	"cex_backend/internal/biz/auth/service"
	auth2 "cex_backend/internal/support/auth"
	"cex_backend/internal/support/web/response"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

type AuthHandler struct {
	userService *service.UserService
	rdb         *redis.Client
}

func NewAuthHandler(userService *service.UserService, rdb *redis.Client) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		rdb:         rdb}
}

type LoginCommonReq struct {
	Username string `json:"username" binding:"required" label:"用户名"`
	Password string `json:"password" binding:"required" label:"密码"`
}

type RegisterReq struct {
	Username        string `json:"username" binding:"required" label:"用户名"`
	Password        string `json:"password" binding:"required" label:"密码"`
	ConfirmPassword string `json:"confirmPassword" label:"确认密码"`
	Email           string `json:"email" label:"邮箱"`
	Phone           string `json:"phone" label:"手机号"`
}

// 使用并发map, key和value是interface{}类型，可以存储任意类型的值。
//var nonceMap sync.Map

func (auth *AuthHandler) Nonce(c *gin.Context) {
	nonce, _ := auth2.GenerateNonce(auth.rdb)
	response.OK(c, "", gin.H{
		"nonce": nonce,
	})
}

// 登录, 前端传入钱包地址, nonce,
func (auth *AuthHandler) Login(c *gin.Context) {

	var loginCommonReq LoginCommonReq

	if err := c.ShouldBindJSON(&loginCommonReq); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	// 生成token, 先检查用户是否存在, 如果用户不存在就用当前钱包地址创用户
	currentUser := model.User{
		Username: loginCommonReq.Username,
		Password: loginCommonReq.Password,
	}
	existUser, err := auth.userService.Check(&currentUser)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	token, err := auth2.GenerateToken(existUser)
	if err != nil {
		response.Fail(c, 500, "生成token失败")
		return
	}
	response.OK(c, "", gin.H{
		"user": gin.H{
			"id":       existUser.ID,
			"username": loginCommonReq.Username,
			"email":    existUser.Email,
			"role":     existUser.Role,
		},
		"token": token,
	})
}

// Register 注册普通用户，注册成功后直接返回 token，方便前端进入交易测试流程。
func (auth *AuthHandler) Register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	if req.ConfirmPassword != "" && req.Password != req.ConfirmPassword {
		response.Fail(c, 400, "两次输入的密码不一致")
		return
	}

	user, err := auth.userService.Register(service.RegisterInput{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
		Phone:    req.Phone,
	})
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}

	token, err := auth2.GenerateToken(user)
	if err != nil {
		response.Fail(c, 500, "生成token失败")
		return
	}

	response.OK(c, "", gin.H{
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"role":     user.Role,
		},
		"token": token,
	})
}
