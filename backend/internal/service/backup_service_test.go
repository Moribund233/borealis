package service

import (
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newBackupTestService(t *testing.T) (*AdminBackupService, string) {
	t.Helper()

	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)
	dir := t.TempDir()

	svc := NewAdminBackupService(
		db, filepath.Join(dir, "backups"),
		repository.NewPostRepository(db), repository.NewProjectRepository(db),
		repository.NewTagRepository(db), repository.NewCommentRepository(db),
		NewSiteCache(),
	)
	return svc, dir
}

// 备份应基于当前连接生成完整快照，而不是依赖磁盘上某个数据库文件。
// 内存库没有可供复制的文件，正好能证明这一点。
func TestAdminBackupService_CreateBackupSnapshotsLiveDB(t *testing.T) {
	svc, dir := newBackupTestService(t)

	item, err := svc.CreateBackup()
	require.NoError(t, err)
	assert.NotZero(t, item.FileSize)

	backup, err := gorm.Open(sqlite.Open(filepath.Join(dir, "backups", item.FileName)), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := backup.DB()
	require.NoError(t, err)
	defer sqlDB.Close()

	var count int64
	require.NoError(t, backup.Model(&model.Post{}).Count(&count).Error)
	assert.Greater(t, count, int64(0), "备份里应包含源库的文章")
}

// 连续备份落在同一秒时不能互相覆盖：备份名需要比秒更高的精度。
func TestAdminBackupService_CreateBackupNamesAreUnique(t *testing.T) {
	svc, _ := newBackupTestService(t)

	seen := make(map[string]struct{}, 3)
	for i := 0; i < 3; i++ {
		item, err := svc.CreateBackup()
		require.NoError(t, err)

		_, duplicate := seen[item.FileName]
		assert.False(t, duplicate, "第 %d 次备份与已有文件重名：%s", i+1, item.FileName)
		seen[item.FileName] = struct{}{}
	}

	list, err := svc.ListBackups()
	require.NoError(t, err)
	assert.Len(t, list, 3)
}
