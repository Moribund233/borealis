package testutil

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/molder/borealis/internal/admininit"
	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/seed"
	"github.com/molder/borealis/pkg/migration"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// NewTestDB 创建用于测试的内存 SQLite 数据库，并按 migrations 目录执行版本化迁移。
// 每个测试使用独立的数据库名，避免并行或顺序执行时的数据污染。
func NewTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	migrationsDir := migrationsDirFromCaller()
	err = migration.Run(db, migrationsDir)
	require.NoError(t, err)

	return db
}

// migrationsDirFromCaller 根据 testutil.go 所在位置推导 migrations 目录绝对路径。
func migrationsDirFromCaller() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "migrations"
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "migrations")
}

// SeedTestDB 向测试数据库插入初始 seed 数据并初始化默认管理员账号。
func SeedTestDB(t *testing.T, db *gorm.DB) {
	t.Helper()
	cfg := &config.Config{
		DefaultAdminUsername: "admin",
		DefaultAdminPassword: "test-password-for-testutil-only",
		SeedSQLPath:          seedSQLPathFromCaller(),
	}

	err := admininit.InitDefaultAdmin(db, cfg)
	require.NoError(t, err)

	err = seed.Run(db, cfg, true)
	require.NoError(t, err)
}

// seedSQLPathFromCaller 根据 testutil.go 所在位置推导 seed.sql 绝对路径。
func seedSQLPathFromCaller() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "./data/seed.sql"
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "data", "seed.sql")
}
