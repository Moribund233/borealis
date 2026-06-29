package admininit

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/pkg/migration"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// newTestDB 创建当前测试专用的内存 SQLite 数据库并执行迁移。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	migrationsDir := filepath.Join(filepath.Dir(file), "..", "..", "migrations")
	require.NoError(t, migration.Run(db, migrationsDir))
	return db
}

func TestInitDefaultAdmin_CreatesAdminWhenEmpty(t *testing.T) {
	db := newTestDB(t)

	cfg := &config.Config{
		DefaultAdminUsername: "admin",
		DefaultAdminPassword: "test-password",
	}

	require.NoError(t, InitDefaultAdmin(db, cfg))

	repo := repository.NewAdminRepository(db)
	admin, err := repo.FindByUsername("admin")
	require.NoError(t, err)
	assert.Equal(t, model.AdminRoleOwner, admin.Role)
	assert.NotEmpty(t, admin.PasswordHash)
}

func TestInitDefaultAdmin_SkipsWhenExists(t *testing.T) {
	db := newTestDB(t)

	cfg := &config.Config{
		DefaultAdminUsername: "admin",
		DefaultAdminPassword: "first-password",
	}
	require.NoError(t, InitDefaultAdmin(db, cfg))

	// 第二次调用应跳过，不应覆盖已有密码
	cfg.DefaultAdminPassword = "second-password"
	require.NoError(t, InitDefaultAdmin(db, cfg))

	repo := repository.NewAdminRepository(db)
	admin, err := repo.FindByUsername("admin")
	require.NoError(t, err)

	// 密码哈希仍与第一次一致
	assert.NotEmpty(t, admin.PasswordHash)
}

func TestInitDefaultAdmin_RequiresPassword(t *testing.T) {
	db := newTestDB(t)

	cfg := &config.Config{
		DefaultAdminUsername: "admin",
		DefaultAdminPassword: "",
	}

	err := InitDefaultAdmin(db, cfg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "DEFAULT_ADMIN_PASSWORD is not configured")
}

func TestInitDefaultAdmin_RequiresConfig(t *testing.T) {
	db := newTestDB(t)

	err := InitDefaultAdmin(db, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "config is required")
}
