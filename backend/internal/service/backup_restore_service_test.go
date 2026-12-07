package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// newRestoreTestService 建一套指向磁盘库的备份服务。
//
// 恢复需要 ATTACH 真实文件，内存库（mode=memory）无法被另一个连接 ATTACH，
// 因此这里必须用基于临时目录的实体库，不能复用 testutil.NewTestDB。
func newRestoreTestService(t *testing.T) (*AdminBackupService, *gorm.DB, string) {
	t.Helper()

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "borealis.db")
	db := testutil.NewDiskTestDB(t, dbPath)
	testutil.SeedTestDB(t, db)

	backupDir := filepath.Join(dir, "backups")
	svc := NewAdminBackupService(
		db, backupDir,
		repository.NewPostRepository(db), repository.NewProjectRepository(db),
		repository.NewTagRepository(db), repository.NewCommentRepository(db),
		NewSiteCache(),
	)
	return svc, db, backupDir
}

// 恢复应当把备份之后发生的改动整体回退。
func TestAdminBackupService_Restore_RollsBackLaterChanges(t *testing.T) {
	svc, db, _ := newRestoreTestService(t)

	// 建一份备份，此时库里没有这篇标记文章
	backup, err := svc.CreateBackup()
	require.NoError(t, err)

	// 备份之后再写一篇，恢复后它应当消失
	later := &model.Post{Slug: "created-after-backup", Title: "备份之后创建", Status: model.PostStatusDraft}
	require.NoError(t, db.Create(later).Error)

	// 恢复前的快照里没有这篇
	var beforeRestore int64
	require.NoError(t, db.Model(&model.Post{}).Where("slug = ?", later.Slug).Count(&beforeRestore).Error)
	require.EqualValues(t, 1, beforeRestore)

	result, err := svc.RestoreBackup(backup.FileName)
	require.NoError(t, err)

	assert.Equal(t, backup.FileName, result.RestoredFrom)
	assert.NotEmpty(t, result.SafetyBackup, "必须回传安全副本文件名")
	assert.NotEmpty(t, result.RestoredTables)

	var afterRestore int64
	require.NoError(t, db.Model(&model.Post{}).Where("slug = ?", later.Slug).Count(&afterRestore).Error)
	assert.EqualValues(t, 0, afterRestore, "备份之后创建的文章应当被回退掉")
}

// 恢复前生成的安全副本必须真的存在，否则出错时无处可退。
func TestAdminBackupService_Restore_CreatesSafetyBackup(t *testing.T) {
	svc, _, backupDir := newRestoreTestService(t)

	backup, err := svc.CreateBackup()
	require.NoError(t, err)

	result, err := svc.RestoreBackup(backup.FileName)
	require.NoError(t, err)

	safetyPath := filepath.Join(backupDir, result.SafetyBackup)
	info, err := os.Stat(safetyPath)
	require.NoError(t, err, "安全副本应当落盘")
	assert.Positive(t, info.Size())
}

// 恢复完成后 FTS 索引必须与 posts 表一致，否则搜出来的结果对不上当前内容。
func TestAdminBackupService_Restore_RebuildsSearchIndex(t *testing.T) {
	svc, db, _ := newRestoreTestService(t)

	backup, err := svc.CreateBackup()
	require.NoError(t, err)

	// 备份之后塞一条只在索引里、不在 posts 里的孤儿记录
	later := &model.Post{Slug: "fts-orphan", Title: "只在索引里的孤儿", Content: "orphan", Status: model.PostStatusDraft}
	require.NoError(t, db.Create(later).Error)
	require.NoError(t, db.Exec(
		`INSERT OR REPLACE INTO post_fts(post_id, title, excerpt, content) VALUES (?, ?, ?, ?)`,
		later.ID, later.Title, "", later.Content,
	).Error)

	_, err = svc.RestoreBackup(backup.FileName)
	require.NoError(t, err)

	var orphanCount int64
	require.NoError(t, db.Raw(`SELECT COUNT(*) FROM post_fts WHERE post_id = ?`, later.ID).Scan(&orphanCount).Error)
	assert.EqualValues(t, 0, orphanCount, "恢复后不应残留备份之外的索引条目")

	// 恢复后的索引条目数应当与 posts 表一致
	var postCount, ftsCount int64
	require.NoError(t, db.Model(&model.Post{}).Count(&postCount).Error)
	require.NoError(t, db.Raw(`SELECT COUNT(*) FROM post_fts`).Scan(&ftsCount).Error)
	assert.Equal(t, postCount, ftsCount)
}

// 文件名非法（路径穿越）必须被拒，且不产生任何改动。
func TestAdminBackupService_Restore_RejectsPathTraversal(t *testing.T) {
	svc, db, _ := newRestoreTestService(t)

	var before int64
	require.NoError(t, db.Model(&model.Post{}).Count(&before).Error)

	_, err := svc.RestoreBackup("../../etc/passwd")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidRestoreSource)

	var after int64
	require.NoError(t, db.Model(&model.Post{}).Count(&after).Error)
	assert.Equal(t, before, after, "恢复失败时不能动数据")
}

// 备份文件不存在时报错，且不生成安全副本之外的副作用。
func TestAdminBackupService_Restore_MissingFile(t *testing.T) {
	svc, _, _ := newRestoreTestService(t)

	_, err := svc.RestoreBackup("no-such-backup.db")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidRestoreSource)
}

// 随便一个非 SQLite 文件不能被当成备份恢复。
func TestAdminBackupService_Restore_RejectsNonDatabaseFile(t *testing.T) {
	svc, db, backupDir := newRestoreTestService(t)

	require.NoError(t, os.MkdirAll(backupDir, 0o755))
	garbage := filepath.Join(backupDir, "garbage.db")
	require.NoError(t, os.WriteFile(garbage, []byte("this is definitely not a sqlite database"), 0o644))

	var before int64
	require.NoError(t, db.Model(&model.Post{}).Count(&before).Error)

	_, err := svc.RestoreBackup("garbage.db")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidRestoreSource)

	var after int64
	require.NoError(t, db.Model(&model.Post{}).Count(&after).Error)
	assert.Equal(t, before, after, "拒绝非法文件时不能动数据")
}

// 缺关键表的库要拒绝：半份数据比不恢复更难收拾。
func TestAdminBackupService_Restore_RejectsIncompleteSchema(t *testing.T) {
	svc, db, backupDir := newRestoreTestService(t)

	// 造一个只有一张表、缺 admins 的最小库
	require.NoError(t, os.MkdirAll(backupDir, 0o755))
	partialPath := filepath.Join(backupDir, "partial.db")
	partial := testutil.NewDiskTestDB(t, partialPath)
	require.NoError(t, partial.Exec(`CREATE TABLE IF NOT EXISTS posts (id TEXT PRIMARY KEY)`).Error)

	var before int64
	require.NoError(t, db.Model(&model.Post{}).Count(&before).Error)

	_, err := svc.RestoreBackup("partial.db")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidRestoreSource)

	var after int64
	require.NoError(t, db.Model(&model.Post{}).Count(&after).Error)
	assert.Equal(t, before, after)
}
