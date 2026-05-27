package repo

import (
	"cex_backend/internal/biz/auth/model"
	"errors"
	"log"
	"strings"

	"gorm.io/gorm"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

// CreateUser 创建用户记录。
func (r *UserRepo) CreateUser(user *model.User) error {
	return r.db.Create(user).Error
}

// GetUserByUsername 根据用户名查询用户，用户不存在时返回 nil。
func (r *UserRepo) GetUserByUsername(username string) (*model.User, error) {
	log.Printf("获取user传入的信息: %s\n", username)
	var user model.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Println("用户不存在")
			return nil, nil
		}
		log.Println("查询用户失败:", err)
		return nil, err
	}
	return &user, nil
}

// ListAdmins 分页查询管理员账号，支持按用户名或邮箱模糊搜索。
func (r *UserRepo) ListAdmins(pageNo, pageSize int, keyword string) ([]model.User, int64, error) {
	var list []model.User
	var total int64
	db := r.db.Model(&model.User{}).Where("role = ?", model.RoleAdmin)
	keyword = strings.TrimSpace(keyword)
	if keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("username ILIKE ? OR email ILIKE ?", like, like)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if pageNo <= 0 {
		pageNo = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	err := db.Order("id ASC").Offset((pageNo - 1) * pageSize).Limit(pageSize).Find(&list).Error
	return list, total, err
}

// UpdateRole 更新用户角色，用于超级管理员授予或移除管理员权限。
func (r *UserRepo) UpdateRole(id uint64, role model.RoleType) error {
	return r.db.Model(&model.User{}).Where("id = ?", id).Update("role", role).Error
}

// ================================================================================
// 【修复】GetByID 不输出冗余错误
// ================================================================================
func (r *UserRepo) GetByID(uid uint64) (*model.User, error) {
	var user model.User
	err := r.db.Where("id = ?", uid).First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // 正常不存在，不打错误日志
	}
	if err != nil {
		log.Println("GetByID 查询错误:", err)
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) DB() *gorm.DB {
	return r.db
}
