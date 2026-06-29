package admininit

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// InitDefaultAdmin 在管理员表为空时，使用配置创建默认管理员账号。
//
// 该初始化属于系统默认行为，与业务 seed 数据解耦：无论是否执行 seed，
// 只要数据库中尚不存在管理员账号，就会尝试创建默认账号。
func InitDefaultAdmin(db *gorm.DB, cfg *config.Config) error {
	if cfg == nil {
		return errors.New("config is required to init admin account")
	}

	var count int64
	if err := db.Model(&model.Admin{}).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to count admins: %w", err)
	}
	if count > 0 {
		slog.Info("admin init skipped: admin account already exists")
		return nil
	}

	if cfg.DefaultAdminPassword == "" {
		return errors.New("DEFAULT_ADMIN_PASSWORD is not configured; cannot create default admin account")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.DefaultAdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash admin password: %w", err)
	}

	admin := model.Admin{
		Username:     cfg.DefaultAdminUsername,
		PasswordHash: string(hash),
		Email:        cfg.DefaultAdminUsername + "@example.com",
		Role:         model.AdminRoleOwner,
	}
	if err := db.Create(&admin).Error; err != nil {
		return fmt.Errorf("failed to create default admin account: %w", err)
	}

	slog.Info("default admin account created", slog.String("username", admin.Username))
	return nil
}
