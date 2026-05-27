package database

import (
	"cex_backend/internal/biz/auth/model"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// EnsureDefaultAdmin 保证系统启动后至少存在默认超级管理员 admin。
// admin 是唯一可以管理其他管理员账号的账号，默认密码为 12345678。
func EnsureDefaultAdmin(db *gorm.DB) error {
	const defaultAdminUsername = "admin"
	const defaultAdminPassword = "12345678"

	var admin model.User
	err := db.Where("username = ?", defaultAdminUsername).First(&admin).Error
	if err == nil {
		return db.Model(&admin).Updates(map[string]any{
			"role":       model.RoleAdmin,
			"status":     model.StatusNormal,
			"updated_at": time.Now(),
		}).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(defaultAdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin = model.User{
		Username:   defaultAdminUsername,
		Password:   string(passwordHash),
		Role:       model.RoleAdmin,
		Status:     model.StatusNormal,
		InviteCode: fmt.Sprintf("ADMIN%d", time.Now().UnixNano()),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	return db.Create(&admin).Error
}
