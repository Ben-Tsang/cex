package model

import "time"

// ====================== 角色枚举 ======================
type RoleType int

const (
	RoleUnknown RoleType = iota // 0 未使用
	RoleUser                    // 1 普通用户
	RoleAdmin                   // 2 管理员
)

func (r RoleType) String() string {
	switch r {
	case RoleUser:
		return "普通用户"
	case RoleAdmin:
		return "管理员"
	default:
		return "未知角色"
	}
}

func (r RoleType) IsAdmin() bool { return r == RoleAdmin }
func (r RoleType) IsUser() bool  { return r == RoleUser }

// ====================== 状态枚举 ======================
type UserStatus int

const (
	StatusDisabled UserStatus = iota // 0 禁用（不用）
	StatusNormal                     // 1 正常
	StatusBanned                     // 2 封禁
	StatusInactive                   // 3 未激活
)

func (s UserStatus) String() string {
	switch s {
	case StatusNormal:
		return "正常"
	case StatusBanned:
		return "封禁"
	case StatusInactive:
		return "未激活"
	default:
		return "未知状态"
	}
}

// 常用判断方法
func (s UserStatus) IsNormal() bool { return s == StatusNormal }
func (s UserStatus) IsBanned() bool { return s == StatusBanned }

// ====================== 用户结构体 ======================
type User struct {
	ID         uint64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Username   string     `gorm:"column:username;unique;not null" json:"username"`
	Password   string     `gorm:"column:password;not null" json:"-"`
	Email      string     `gorm:"column:email" json:"email"`
	Phone      string     `gorm:"column:phone" json:"phone"`
	Avatar     string     `gorm:"column:avatar" json:"avatar"`
	Role       RoleType   `gorm:"column:role;type:int;default:1" json:"role"`
	Status     UserStatus `gorm:"column:status;type:int;default:1" json:"status"`
	InviteCode string     `gorm:"column:invite_code;unique" json:"invite_code"`
	ParentID   uint64     `gorm:"column:parent_id;default:0" json:"parent_id"`
	CreatedAt  time.Time  `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
	// 👇 只改了这一行！去掉了 ON UPDATE
	UpdatedAt time.Time `gorm:"column:updated_at;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (User) TableName() string {
	return "user"
}
