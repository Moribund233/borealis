package seed

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/model"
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

func testSeedPath() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "./data/seed.sql"
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "data", "seed.sql")
}

func testConfig() *config.Config {
	return &config.Config{
		DefaultAdminUsername: "admin",
		DefaultAdminPassword: "admin123",
		SeedSQLPath:          testSeedPath(),
	}
}

func TestRun_Force(t *testing.T) {
	db := newTestDB(t)

	require.NoError(t, Run(db, testConfig(), true))

	var postCount int64
	require.NoError(t, db.Model(&model.Post{}).Count(&postCount).Error)
	assert.Greater(t, postCount, int64(0))

	var admin model.Admin
	require.NoError(t, db.Where("username = ?", "admin").First(&admin).Error)
	assert.Equal(t, model.AdminRoleOwner, admin.Role)
}

func TestRun_AutoSeedEmpty(t *testing.T) {
	db := newTestDB(t)
	cfg := testConfig()
	cfg.AutoSeed = true

	require.NoError(t, Run(db, cfg, false))

	var postCount int64
	require.NoError(t, db.Model(&model.Post{}).Count(&postCount).Error)
	assert.Greater(t, postCount, int64(0))
}

func TestRun_AutoSeedNonEmpty(t *testing.T) {
	db := newTestDB(t)
	cfg := testConfig()
	cfg.AutoSeed = true

	// 预先写入一篇文章，使数据库不为空
	require.NoError(t, db.Create(&model.Post{Slug: "existing", Title: "Existing"}).Error)

	require.NoError(t, Run(db, cfg, false))

	var postCount int64
	require.NoError(t, db.Model(&model.Post{}).Count(&postCount).Error)
	assert.Equal(t, int64(1), postCount)
}

func TestRun_AutoSeedDisabled(t *testing.T) {
	db := newTestDB(t)
	cfg := testConfig()
	cfg.AutoSeed = false

	require.NoError(t, Run(db, cfg, false))

	var postCount int64
	require.NoError(t, db.Model(&model.Post{}).Count(&postCount).Error)
	assert.Zero(t, postCount)
}
