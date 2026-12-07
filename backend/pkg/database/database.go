package database

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"github.com/molder/borealis/pkg/migration"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 是全局数据库连接实例。
var DB *gorm.DB

// New 打开 SQLite 并跑完 versioned migration，返回可用连接。
//
// 副作用有三处，调用方需要知道：dbPath 所在目录不存在时会被创建（0755）；
// 迁移失败会连带打开失败返回 error，不会留下半迁移的连接；成功时把连接存进包级
// 变量 DB（供少数直接读它的代码使用），同一进程内多次调用会互相覆盖。
// debug 为 true 时把 GORM 的 SQL 日志打到 Info 级别。
func New(dbPath, migrationsDir string, debug bool) (*gorm.DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	logLevel := logger.Silent
	if debug {
		logLevel = logger.Info
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := migration.Run(db, migrationsDir); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	DB = db
	slog.Info("database connected", slog.String("path", dbPath))
	return db, nil
}
