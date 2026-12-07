package service

import (
	"testing"

	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 项目此前有两个缺口：列表一次性全量返回（不分页），且没有按 slug 取详情
// 的公开入口（仓库层 FindBySlug 写了却没人调用）。这组测试锁住补上的两件事。

func newProjectService(t *testing.T) *ProjectService {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)
	return NewProjectService(repository.NewProjectRepository(db), NewSiteCache())
}

func TestProjectService_ListProjects_Paginated(t *testing.T) {
	svc := newProjectService(t)

	first, err := svc.ListProjects("", 1, 3)
	require.NoError(t, err)
	require.NotNil(t, first)
	assert.Equal(t, int64(7), first.Total, "total 是筛选后、分页前的总数")
	assert.Len(t, first.List, 3)
	assert.Equal(t, 1, first.Page)
	assert.Equal(t, 3, first.Size)

	last, err := svc.ListProjects("", 3, 3)
	require.NoError(t, err)
	assert.Len(t, last.List, 1)

	// 三页拼起来恰好是全部 7 条，不重不漏。
	seen := make(map[string]bool, 7)
	for page := 1; page <= 3; page++ {
		result, err := svc.ListProjects("", page, 3)
		require.NoError(t, err)
		for _, p := range result.List {
			assert.False(t, seen[p.Slug], "项目 %s 重复出现", p.Slug)
			seen[p.Slug] = true
		}
	}
	assert.Len(t, seen, 7)
}

// 排序仍是 stars 倒序，分页只是切片，不改变顺序。
func TestProjectService_ListProjects_KeepsStarOrder(t *testing.T) {
	svc := newProjectService(t)

	result, err := svc.ListProjects("", 1, 10)
	require.NoError(t, err)
	require.NotEmpty(t, result.List)
	assert.Equal(t, "scheduler", result.List[0].Slug)

	for i := 1; i < len(result.List); i++ {
		assert.GreaterOrEqual(t, result.List[i-1].Stars, result.List[i].Stars, "第 %d 项破坏了 stars 倒序", i)
	}
}

func TestProjectService_ListProjects_NormalizesPagination(t *testing.T) {
	svc := newProjectService(t)

	// page<=0 → 1；page_size 非正数或 >100 → 10，与文章、标签、分类一致。
	result, err := svc.ListProjects("", 0, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.Size)

	result, err = svc.ListProjects("", -5, 500)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.Size)
}

// 语言筛选与分页要叠加生效：total 是筛选后的总数，不是全库总数。
func TestProjectService_ListProjects_ByLanguageWithPagination(t *testing.T) {
	svc := newProjectService(t)

	result, err := svc.ListProjects("Python", 1, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(2), result.Total, "Python 项目共 2 个")
	assert.Len(t, result.List, 1)

	page2, err := svc.ListProjects("Python", 2, 1)
	require.NoError(t, err)
	assert.Len(t, page2.List, 1)
	assert.NotEqual(t, result.List[0].Slug, page2.List[0].Slug)
}

// 超出末页返回空列表而不是报错，total 仍如实反映总数。
func TestProjectService_ListProjects_PageBeyondEnd(t *testing.T) {
	svc := newProjectService(t)

	result, err := svc.ListProjects("", 99, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(7), result.Total)
	assert.Empty(t, result.List)
}

func TestProjectService_GetProject(t *testing.T) {
	svc := newProjectService(t)

	project, err := svc.GetProject("scheduler")
	require.NoError(t, err)
	require.NotNil(t, project)
	assert.Equal(t, "scheduler", project.Slug)
	assert.NotEmpty(t, project.Name)
	assert.NotEmpty(t, project.Language, "详情应带上语言，前端用来显示语言色点")
}

// 不存在时返回 (nil, nil)：公开接口把它翻译成 404，而不是 500 或空对象。
func TestProjectService_GetProject_NotFound(t *testing.T) {
	svc := newProjectService(t)

	project, err := svc.GetProject("no-such-project")
	require.NoError(t, err)
	assert.Nil(t, project)
}

// 详情带 links：列表也带，但详情页是唯一会把它渲染成按钮的地方，
// JSON 文本解析失败时必须降级成空列表而不是整个请求失败。
func TestProjectService_GetProject_WithLinks(t *testing.T) {
	svc := newProjectService(t)

	project, err := svc.GetProject("scheduler")
	require.NoError(t, err)
	require.NotNil(t, project)
	assert.NotNil(t, project.Links, "links 不应是 nil，前端可以直接 range")
}

// 缓存命中与回源必须返回同样的分页结果：缓存键若漏掉 page/size，
// 第 2 页会拿到第 1 页的数据。
func TestProjectService_ListProjects_CacheSeparatesPages(t *testing.T) {
	svc := newProjectService(t)

	page1, err := svc.ListProjects("", 1, 3)
	require.NoError(t, err)

	page2, err := svc.ListProjects("", 2, 3)
	require.NoError(t, err)

	assert.Len(t, page1.List, 3)
	assert.Len(t, page2.List, 3)
	assert.NotEqual(t, page1.List[0].Slug, page2.List[0].Slug, "两页不应是同一份缓存")

	// 再取一次第 1 页，应该命中缓存且内容与首次一致。
	again, err := svc.ListProjects("", 1, 3)
	require.NoError(t, err)
	assert.Equal(t, page1.List[0].Slug, again.List[0].Slug)
}
