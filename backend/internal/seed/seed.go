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
	"gorm.io/gorm"
)

// Run 根据配置执行业务 seed 数据。
//
// 行为规则：
//   - force 为 true 时，先清空业务相关表，然后执行 SQL seed 文件；
//   - force 为 false 时，仅当 cfg.AutoSeed 为 true 且数据库为空时才执行 seed；
//   - 其他情况直接跳过，避免污染已有数据。
//
// 注意：管理员账号初始化不属于 seed，由 internal/admininit 在启动时独立处理。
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

	slog.Info("seed completed", slog.String("path", seedPath), slog.Bool("force", force))
	return nil
}

// isDBEmpty 用 posts 表是否为空来代表"数据库是否为空"。
//
// 只看 posts 是刻意的简化：有文章就认为已经初始化过，因此一个只有站点配置或
// 标签、还没写文章的新库仍会被当成空库再灌一次 seed。只统计未软删除的行，
// 但计数本身包含草稿。
func isDBEmpty(db *gorm.DB) (bool, error) {
	var count int64
	if err := db.Model(&model.Post{}).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to count posts: %w", err)
	}
	return count == 0, nil
}

// clearTables 清空 seed 会重建的数据表，只在 force 模式下调用。
//
// 走 Delete 而非 DROP，所以是软删除：行还在，只是 deleted_at 被填上。删除涉及
// 关联表，SQLite 下靠临时关闭 foreign_keys 绕开顺序问题；这个 PRAGMA 是连接级的，
// 事务里改完立刻恢复。admin 与 comments 不在清理范围内。
func clearTables(db *gorm.DB) error {
	// SQLite 下关闭外键检查，避免关联表清理顺序问题。
	return db.Transaction(func(tx *gorm.DB) error {
		tx.Exec("PRAGMA foreign_keys = OFF")
		defer tx.Exec("PRAGMA foreign_keys = ON")
		models := []interface{}{
			&model.Post{}, &model.Project{}, &model.Tag{}, &model.Category{},
			&model.Asset{}, &model.SiteConfig{},
		}
		for _, m := range models {
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(m).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// execSeedSQL 逐行读取 SQL 文本，按行尾分号切分语句后依次执行。
//
// 切分规则很朴素：跳过空行与 "--" 开头的整行注释，把行拼起来，遇到以 ';' 结尾
// 的行就当成一条完整语句。这要求 seed.sql 中每条语句都以分号结束且分号位于行尾，
// 多行字符串里出现行尾分号会被错误切断。失败时报出出错语句所在的行号与原文，
// 便于定位；只执行第一条失败的语句之前的部分，不做回滚。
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
