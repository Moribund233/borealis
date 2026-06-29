package model

import (
	"time"
)

// AdminRole 管理员角色。
type AdminRole string

const (
	AdminRoleOwner  AdminRole = "owner"
	AdminRoleEditor AdminRole = "editor"
)

// Admin 管理员账号模型。
type Admin struct {
	Base
	Username     string     `gorm:"type:text;uniqueIndex:idx_admins_username" json:"username"`
	PasswordHash string     `gorm:"type:text" json:"-"`
	Email        string     `gorm:"type:text" json:"email"`
	Role         AdminRole  `gorm:"type:text" json:"role"`
	LastLoginAt  *time.Time `json:"last_login_at"`
}

// TableName 指定表名。
func (Admin) TableName() string {
	return "admins"
}
