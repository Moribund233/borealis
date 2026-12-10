package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeBuiltinApp 在给定根目录下造一个内置应用目录。
func writeBuiltinApp(t *testing.T, root, slug string, files map[string]string) {
	t.Helper()
	dir := filepath.Join(root, slug)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	for name, content := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644))
	}
}

// TestSyncAppsFromDisk_RegistersDisabled 确认内置应用会被登记，且默认不启用。
//
// 这是「构建产物为什么能出现在后台」的落点：lab-builder 只写磁盘文件，
// 没有这一步的话记录不存在，前台与后台都看不到它。
func TestSyncAppsFromDisk_RegistersDisabled(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := repoForTest(db)

	builtin := t.TempDir()
	writeBuiltinApp(t, builtin, "hello", map[string]string{
		"index.html":  "<html></html>",
		"boot.wasm":   "x",
		"wasm_exec.js": "y",
	})

	created, err := SyncAppsFromDisk(repo, builtin)
	require.NoError(t, err)
	assert.Equal(t, 1, created)

	app, err := repo.FindBySlug("hello")
	require.NoError(t, err)
	assert.Equal(t, "hello", app.Slug)
	assert.Equal(t, "index.html", app.EntryFile)
	assert.False(t, app.Enabled, "内置应用也必须默认不启用")

	// 公开侧不应看到未启用的应用。
	pub := NewLabService(repo)
	result, err := pub.ListApps("", "", 1, 12)
	require.NoError(t, err)
	assert.Empty(t, result.List)
}

// TestSyncAppsFromDisk_IdempotentAndKeepsEdits 确认重复同步不会重置管理员的修改。
//
// 每次启动都会跑一次同步；如果它覆盖已有记录，管理员改的名字、描述、启用状态
// 会在下次重启时凭空消失，而这类问题极难与「我明明保存了」区分开。
func TestSyncAppsFromDisk_IdempotentAndKeepsEdits(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := repoForTest(db)

	builtin := t.TempDir()
	writeBuiltinApp(t, builtin, "hello", map[string]string{"index.html": "<html></html>"})

	created, err := SyncAppsFromDisk(repo, builtin)
	require.NoError(t, err)
	assert.Equal(t, 1, created)

	// 管理员改名 + 启用。
	app, err := repo.FindBySlug("hello")
	require.NoError(t, err)
	app.Name = "管理员改过的名字"
	app.Enabled = true
	require.NoError(t, repo.Update(app))

	// 再同步一次：不应新增，也不应覆盖。
	created, err = SyncAppsFromDisk(repo, builtin)
	require.NoError(t, err)
	assert.Equal(t, 0, created, "已存在的应用不应重复登记")

	again, err := repo.FindBySlug("hello")
	require.NoError(t, err)
	assert.Equal(t, "管理员改过的名字", again.Name, "同步不应覆盖管理员改的名称")
	assert.True(t, again.Enabled, "同步不应重置启用状态")
}

// TestSyncAppsFromDisk_RestoresAfterSoftDelete 覆盖「删掉内置应用后重新登记」。
//
// 这是一个真实的坑：slug 上的唯一索引不包含 deleted_at，软删除的记录仍然占着
// 那个 slug。曾经这里的实现是「Create 失败就 continue」，结果是删掉 hello 之后
// 重启，目录里文件齐全、数据库里没有记录、日志也不报错——完全静默。
func TestSyncAppsFromDisk_RestoresAfterSoftDelete(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := repoForTest(db)

	builtin := t.TempDir()
	writeBuiltinApp(t, builtin, "hello", map[string]string{
		"index.html": "<html></html>",
		"boot.wasm":  "0123456789",
	})

	created, err := SyncAppsFromDisk(repo, builtin)
	require.NoError(t, err)
	require.Equal(t, 1, created)

	app, err := repo.FindBySlug("hello")
	require.NoError(t, err)
	oldID := app.ID

	// 模拟后台删除（软删除）。
	require.NoError(t, repo.Delete(oldID))

	// 删除后应当查不到。
	_, err = repo.FindBySlug("hello")
	require.Error(t, err)

	// 再次同步：应当把记录恢复出来，而不是静默失败。
	created, err = SyncAppsFromDisk(repo, builtin)
	require.NoError(t, err, "软删除后的重新登记不应报错")
	assert.Equal(t, 1, created)

	restored, err := repo.FindBySlug("hello")
	require.NoError(t, err, "记录应当被恢复，而不是一直撞唯一约束")
	assert.Equal(t, oldID, restored.ID, "恢复应保留原 id，避免引用它的地方指向不存在的记录")
	assert.False(t, restored.Enabled)
	assert.Positive(t, restored.Size, "恢复时应重新统计体积")

	// 复活的记录不应再被当作「已删除」。
	assert.False(t, restored.DeletedAt.Valid)
}

// TestSyncAppsFromDisk_MissingDirIsNotAnError 确认目录不存在时安静跳过。
//
// 本地开发通常不跑 lab-builder，内置目录是空的；这里返回错误会让
// `go run ./cmd/server` 直接起不来。
func TestSyncAppsFromDisk_MissingDirIsNotAnError(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := repoForTest(db)

	created, err := SyncAppsFromDisk(repo, filepath.Join(t.TempDir(), "does-not-exist"))
	require.NoError(t, err)
	assert.Equal(t, 0, created)

	// 空字符串同样安全（未配置该目录）。
	created, err = SyncAppsFromDisk(repo, "")
	require.NoError(t, err)
	assert.Equal(t, 0, created)
}

// TestSyncAppsFromDisk_DiscoversNonIndexEntry 确认入口页的回落逻辑。
func TestSyncAppsFromDisk_DiscoversNonIndexEntry(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := repoForTest(db)

	builtin := t.TempDir()
	writeBuiltinApp(t, builtin, "noindex", map[string]string{
		"app.html": "<html></html>",
	})

	_, err := SyncAppsFromDisk(repo, builtin)
	require.NoError(t, err)

	app, err := repo.FindBySlug("noindex")
	require.NoError(t, err)
	assert.Equal(t, "app.html", app.EntryFile, "没有 index.html 时应取目录下第一个 html")
}
