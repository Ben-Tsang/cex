package handler

import (
	"cex_backend/internal/biz/auth/service"
	"cex_backend/internal/support/dto"
	"cex_backend/internal/support/web/response"
	"fmt"

	"github.com/gin-gonic/gin"
)

// AdminUserHandler 负责管理员账号管理。
// 该 handler 只挂在超级管理员路由下，普通管理员不能创建或移除管理员账号。
type AdminUserHandler struct {
	userService *service.UserService
}

// NewAdminUserHandler 创建管理员账号管理 handler。
func NewAdminUserHandler(userService *service.UserService) *AdminUserHandler {
	return &AdminUserHandler{userService: userService}
}

// List 分页查询管理员账号列表。
func (h *AdminUserHandler) List(c *gin.Context) {
	var req dto.PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(c, 400, fmt.Sprintf("分页参数解析失败：%s", err.Error()))
		return
	}
	pageResult, err := h.userService.ListAdmins(req)
	if err != nil {
		response.Fail(c, 500, "查询管理员列表失败")
		return
	}
	response.OK(c, "", pageResult)
}

type CreateAdminReq struct {
	Username        string `json:"username" binding:"required" label:"用户名"`
	Password        string `json:"password" binding:"required" label:"密码"`
	ConfirmPassword string `json:"confirmPassword" label:"确认密码"`
	Email           string `json:"email" label:"邮箱"`
	Phone           string `json:"phone" label:"手机号"`
}

// Create 创建管理员账号。
func (h *AdminUserHandler) Create(c *gin.Context) {
	var req CreateAdminReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	if req.ConfirmPassword != "" && req.Password != req.ConfirmPassword {
		response.Fail(c, 400, "两次输入的密码不一致")
		return
	}
	user, err := h.userService.CreateAdmin(service.RegisterInput{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
		Phone:    req.Phone,
	})
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, "创建成功", gin.H{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
		"role":     user.Role,
	})
}

// Delete 移除管理员权限，被移除的账号会降级为普通用户。
func (h *AdminUserHandler) Delete(c *gin.Context) {
	var req struct {
		ID uint64 `json:"id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}
	if err := h.userService.RemoveAdmin(req.ID); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, "已移除管理员权限", nil)
}
