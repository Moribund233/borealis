package seed

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Run 根据配置执行 seed。
//
// 行为规则：
//   - force 为 true 时，先清空相关表，然后执行 SQL seed 文件并重新创建管理员账号；
//   - force 为 false 时，仅当 cfg.AutoSeed 为 true 且数据库为空时才执行 seed；
//   - 其他情况直接跳过，避免污染已有数据。
func Run(db *gorm.DB, cfg *config.Config, force bool) error {
	if cfg == nil {
		cfg = &config.Config{}
	}

	if !force && !cfg.AutoSeed {
		slog.Info("seed skipped: AUTO_SEED is not enabled")
		return nil
	}

	if !force {
		empty, err := isDBEmpty(db)
		if err != nil {
			return fmt.Errorf("failed to check database emptiness: %w", err)
		}
		if !empty {
			slog.Info("seed skipped: database is not empty")
			return nil
		}
	}

	if force {
		if err := clearTables(db); err != nil {
			return err
		}
	}

	seedPath := cfg.SeedSQLPath
	if seedPath == "" {
		seedPath = "./data/seed.sql"
	}

	if err := execSeedSQL(db, seedPath); err != nil {
		return err
	}

	if err := seedAdmin(db, cfg); err != nil {
		return err
	}

	slog.Info("seed completed", slog.String("path", seedPath), slog.Bool("force", force))
	return nil
}

// isDBEmpty 以 posts 表是否有数据作为“数据库是否为空”的判断依据。
func isDBEmpty(db *gorm.DB) (bool, error) {
	var count int64
	if err := db.Model(&model.Post{}).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to count posts: %w", err)
	}
	return count == 0, nil
}

// clearTables 清空 seed 涉及的数据表。仅在 force 模式下使用。
func clearTables(db *gorm.DB) error {
	// SQLite 下关闭外键检查，避免关联表清理顺序问题。
	return db.Transaction(func(tx *gorm.DB) error {
		tx.Exec("PRAGMA foreign_keys = OFF")
		defer tx.Exec("PRAGMA foreign_keys = ON")
		models := []interface{}{
			&model.Post{}, &model.Project{}, &model.Tag{}, &model.Category{},
			&model.Asset{}, &model.SiteConfig{}, &model.Admin{},
		}
		for _, m := range models {
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(m).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// execSeedSQL 读取 SQL seed 文件并按语句逐条执行。
func execSeedSQL(db *gorm.DB, path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve seed sql path %q: %w", path, err)
	}

	f, err := os.Open(absPath)
	if err != nil {
		return fmt.Errorf("failed to open seed sql file %q: %w", absPath, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var stmt strings.Builder
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "--") {
			continue
		}

		stmt.WriteString(line)
		stmt.WriteByte(' ')
		if strings.HasSuffix(line, ";") {
			sql := strings.TrimSpace(stmt.String())
			if sql != "" {
				if err := db.Exec(sql).Error; err != nil {
					return fmt.Errorf("failed to execute seed sql near line %d [%s]: %w", lineNo, sql, err)
				}
			}
			stmt.Reset()
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read seed sql file: %w", err)
	}
	return nil
}

// seedAdmin 创建默认管理员账号。密码由配置提供，不写入 seed.sql。
func seedAdmin(db *gorm.DB, cfg *config.Config) error {
	if cfg == nil {
		cfg = &config.Config{
			DefaultAdminUsername: "admin",
			DefaultAdminPassword: "admin123",
		}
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
	return db.Create(&admin).Error
}
