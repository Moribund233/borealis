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

// NewDiskTestDB 创建落在磁盘上的测试数据库并执行迁移。
//
// 内存库（mode=memory）只能被创建它的连接看到，另一个连接无法 ATTACH 它；
// 备份恢复这类需要跨连接读同一个文件的场景必须用实体库。
// dbPath 的父目录必须已存在（调用方通常传 t.TempDir() 下的路径）。
//
// 连接会注册到 t.Cleanup，在所有断言跑完后关闭——Windows 上占用中的文件无法被
// TempDir 的清理逻辑删除，不关会让测试以 "being used by another process" 失败，
// 而且错误信息与真正的断言失败混在一起很难看。
func NewDiskTestDB(t *testing.T, dbPath string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	require.NoError(t, err)

	if sqlDB, err := db.DB(); err == nil {
		t.Cleanup(func() { _ = sqlDB.Close() })
	}

	migrationsDir := migrationsDirFromCaller()
	err = migration.Run(db, migrationsDir)
	require.NoError(t, err)

	return db
}

// migrationsDirFromCaller 用 runtime.Caller 定位 testutil.go 自身，再上溯两级得到
// 仓库的 migrations 目录。
//
// 这样测试无论由哪个包的工作目录启动都能找到同一个绝对路径；取不到调用栈信息时
// 退回相对路径 "migrations"（此时只能碰运气）。
func migrationsDirFromCaller() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "migrations"
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "migrations")
}

// SeedTestDB 把测试库拉到一致的初始状态：先建默认管理员，再强制灌一遍 seed。
//
// 固定使用 force=true，所以同一个测试库里重复调用会把已有的文章/项目/标签等
// 软删除后重建，而管理员账号是幂等的（已存在就跳过）。默认管理员名与密码是写死的
// 测试值，生产配置无关。任何一步失败都用 require 直接终止当前测试。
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

// seedSQLPathFromCaller 同样以 testutil.go 的位置为锚点，上溯两级指向
// data/seed.sql。
//
// 这个文件是构建产物（由 cmd/generate-seed 生成）且被 gitignore，干净 checkout
// 里不存在，测试会卡在 "failed to open seed sql file"；需要先跑一次
// go run ./cmd/generate-seed 生成它。
func seedSQLPathFromCaller() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "./data/seed.sql"
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "data", "seed.sql")
}
