package service

import (
	"testing"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLabService_ListAppsSearchAndPagination 覆盖公开列表新增的三个能力：
// 分页、按名称搜索、按 slug 精确反查。未启用的应用在任何一条路径里都不能出现。
func TestLabService_ListAppsSearchAndPagination(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := repoForTest(db)

	apps := []struct {
		slug    string
		name    string
		enabled bool
	}{
		{"chat", "实时聊天室", true},
		{"snake", "贪吃蛇", true},
		{"doom", "DOOM 射击", true},
		{"hidden", "未上线", false},
	}
	for _, app := range apps {
		require.NoError(t, repo.Create(&model.LabApp{
			Slug: app.slug, Name: app.name, Enabled: app.enabled, EntryFile: "index.html",
		}))
	}

	svc := NewLabService(repo)

	page1, err := svc.ListApps("", "", 1, 2)
	require.NoError(t, err)
	assert.Equal(t, int64(3), page1.Total)
	assert.Equal(t, 1, page1.Page)
	assert.Equal(t, 2, page1.Size)
	require.Len(t, page1.List, 2)

	page2, err := svc.ListApps("", "", 2, 2)
	require.NoError(t, err)
	require.Len(t, page2.List, 1)

	found, err := svc.ListApps("贪吃蛇", "", 1, 12)
	require.NoError(t, err)
	require.Len(t, found.List, 1)
	assert.Equal(t, "snake", found.List[0].Slug)

	bySlug, err := svc.ListApps("", "chat", 1, 12)
	require.NoError(t, err)
	require.Len(t, bySlug.List, 1)
	assert.Equal(t, "chat", bySlug.List[0].Slug)

	normalized, err := svc.ListApps("", "", 0, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, normalized.Page)
	assert.Equal(t, 10, normalized.Size)
}
