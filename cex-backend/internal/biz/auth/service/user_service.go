package service

import (
	"cex_backend/internal/biz/auth/model"
	"cex_backend/internal/biz/auth/repo"
	"cex_backend/internal/infra/logger"
	"cex_backend/internal/support/dto"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repo.UserRepo
}

func NewUserService(repo *repo.UserRepo) *UserService {
	return &UserService{
		repo: repo,
	}
}

// RegisterInput 是用户注册需要的基础参数。
type RegisterInput struct {
	Username string // 用户名，用于登录和展示。
	Password string // 登录密码，入库前会使用 bcrypt 加密。
	Email    string // 邮箱，当前作为可选联系方式。
	Phone    string // 手机号，当前作为可选联系方式。
	Role     model.RoleType
}

// Register 创建普通用户，并返回可用于生成 token 的完整用户信息。
func (s *UserService) Register(input RegisterInput) (*model.User, error) {
	username := strings.TrimSpace(input.Username)
	email := strings.TrimSpace(input.Email)
	phone := strings.TrimSpace(input.Phone)
	password := strings.TrimSpace(input.Password)
	if username == "" {
		return nil, errors.New("用户名不能为空")
	}
	if len(password) < 8 {
		return nil, errors.New("密码长度至少8位")
	}

	existUser, err := s.repo.GetUserByUsername(username)
	if err != nil {
		return nil, err
	}
	if existUser != nil {
		return nil, errors.New("用户名已存在")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}
	role := input.Role
	if role == model.RoleUnknown {
		role = model.RoleUser
	}

	user := &model.User{
		Username:   username,
		Password:   string(hashedPassword),
		Email:      email,
		Phone:      phone,
		Role:       role,
		Status:     model.StatusNormal,
		InviteCode: fmt.Sprintf("U%d", time.Now().UnixNano()),
	}
	if err := s.repo.CreateUser(user); err != nil {
		return nil, err
	}
	logger.L.Info("注册成功，用户：" + username)
	return user, nil
}

// ListAdmins 分页查询管理员账号列表。
func (s *UserService) ListAdmins(req dto.PageQuery) (*dto.PageResult[model.User], error) {
	if req.PageNo <= 0 {
		req.PageNo = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	list, total, err := s.repo.ListAdmins(req.PageNo, req.PageSize, req.Keyword)
	if err != nil {
		return nil, err
	}
	return &dto.PageResult[model.User]{
		Records: list,
		Total:   int(total),
		Current: req.PageNo,
		Size:    req.PageSize,
		Pages:   (int(total) + req.PageSize - 1) / req.PageSize,
	}, nil
}

// CreateAdmin 创建管理员账号，只能由默认超级管理员调用。
func (s *UserService) CreateAdmin(input RegisterInput) (*model.User, error) {
	input.Role = model.RoleAdmin
	return s.Register(input)
}

// RemoveAdmin 移除管理员权限，把账号降级为普通用户。
func (s *UserService) RemoveAdmin(id uint64) error {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("管理员账号不存在")
	}
	if user.Username == "admin" {
		return errors.New("默认admin账号不能移除")
	}
	if user.Role != model.RoleAdmin {
		return errors.New("该账号不是管理员")
	}
	return s.repo.UpdateRole(id, model.RoleUser)
}

// Check 校验用户名和密码，校验成功时返回用户信息。
func (s *UserService) Check(user *model.User) (*model.User, error) {
	jsonBytes, _ := json.MarshalIndent(user, "", "  ")
	fmt.Println("service传入的user: " + string(jsonBytes))

	// ========== 1. 只根据 用户名 查询用户（关键！） ==========
	existUser, err := s.repo.GetUserByUsername(user.Username)
	if err != nil {
		logger.L.Warn("用户不存在: " + err.Error())
		return nil, errors.New("用户名或密码不正确")
	}
	if existUser == nil {
		logger.L.Warn("用户不存在: " + user.Username)
		return nil, errors.New("用户名或密码不正确")
	}

	log.Println("查询到的user:", existUser)

	// ========== 2. 用 bcrypt 比对密码（正确！）, 注意加密后的字符串里包含了盐值, 所以这个方法会自动提取盐值重新加密比对 ==========
	err = bcrypt.CompareHashAndPassword(
		[]byte(existUser.Password), // 数据库里的哈希密码
		[]byte(user.Password),      // 用户输入的明文密码
	)

	if err != nil {
		logger.L.Warn("密码错误")
		return nil, errors.New("用户名或密码不正确")
	}

	// ========== 3. 走到这里 = 登录成功 ==========
	logger.L.Info("登录成功，用户：" + user.Username)
	return existUser, nil
}

//
