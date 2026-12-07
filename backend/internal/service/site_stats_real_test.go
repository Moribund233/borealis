package service

import (
	"testing"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 公开接口里的统计数字长期是 site_config 里的展示文案（stats_posts="42" 这类），
// 与库里真实数据毫无关系：seed 只有 5 篇文章，页面却显示 42。分类的 count 同理，
// 是写入时固定的展示值。
//
// 直接改掉旧语义会让现有前端显示变差（展示值本来就是为了好看），因此修复方向是
// 把两种数字分开：/api/stats 继续返回展示值，新增 /api/stats/realtime 返回真实
// 计数；分类条目在 count 之外补一个 realCount。

func newRealStatsService(t *testing.T) (*SiteService, *repository.PostRepository, *repository.CategoryRepository) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	postRepo := repository.NewPostRepository(db)
	projectRepo := repository.NewProjectRepository(db)

	svc := NewSiteService(cfgRepo, tagRepo, categoryRepo, NewSiteCache())
	svc.SetStatsSources(postRepo, projectRepo)
	return svc, postRepo, categoryRepo
}

func TestSiteService_GetStats_KeepsConfiguredDisplayValues(t *testing.T) {
	svc, _, _ := newRealStatsService(t)

	stats, err := svc.GetStats()
	require.NoError(t, err)
	// 展示值语义不变：42 是配置里的文案，不是库里 5 篇。
	assert.Equal(t, "42", stats.Posts)
	assert.Equal(t, "128k", stats.Reads)
	assert.Equal(t, "12", stats.Projects)
	assert.Equal(t, "2.4k", stats.Stars)
}

func TestSiteService_GetRealStats_CountsActualRows(t *testing.T) {
	svc, _, _ := newRealStatsService(t)

	stats, err := svc.GetRealStats()
	require.NoError(t, err)

	assert.Equal(t, int64(5), stats.Posts, "seed 有 5 篇已发布文章")
	assert.Equal(t, int64(7), stats.Projects, "seed 有 7 个项目")
	assert.Equal(t, int64(34), stats.Tags, "seed 有 34 个标签")
	assert.Equal(t, int64(6), stats.Categories, "seed 有 6 个分类")
	assert.Equal(t, int64(43400), stats.Views, "seed 各篇 views 之和")
}

// 草稿不能计入公开的真实统计，否则前台数字会泄漏"后台还有多少未发布内容"。
func TestSiteService_GetRealStats_ExcludesDrafts(t *testing.T) {
	svc, postRepo, _ := newRealStatsService(t)

	before, err := svc.GetRealStats()
	require.NoError(t, err)

	draft := &model.Post{
		Slug:    "secret-draft",
		Title:   "Secret Draft",
		Content: "not published",
		Status:  model.PostStatusDraft,
		Views:   1000,
	}
	require.NoError(t, postRepo.Create(draft, nil))

	after, err := svc.GetRealStats()
	require.NoError(t, err)

	assert.Equal(t, before.Posts, after.Posts, "草稿不计入文章数")
}

// 读取实时统计失败时要报错，而不是静默回落到配置值——否则前端无从区分
// "数字是真的" 和 "查库失败了，给你的是文案"。
func TestSiteService_GetRealStats_ReportsError(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	svc := NewSiteService(cfgRepo, repository.NewTagRepository(db), repository.NewCategoryRepository(db), NewSiteCache())
	// 不调用 SetStatsSources：统计源未装配时应明确报错，而不是返回全零。
	_, err := svc.GetRealStats()
	require.Error(t, err)
}

func TestSiteService_ListCategories_IncludesRealCount(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	postRepo := repository.NewPostRepository(db)

	svc := NewSiteService(cfgRepo, repository.NewTagRepository(db), categoryRepo, NewSiteCache())
	svc.SetStatsSources(postRepo, repository.NewProjectRepository(db))
	categories, err := svc.ListCategories()
	require.NoError(t, err)
	require.NotEmpty(t, categories)

	// 找 Frontend 分类：先取基线真实计数，再挂两篇（一草稿一发布）。
	// 基线不能写死 0——seed 里 Frontend 下本来就有一篇已发布文章。
	var frontendID string
	var frontendBefore int64
	for _, c := range categories {
		if c.Label == "Frontend" {
			all, err := categoryRepo.FindByLabel("Frontend")
			require.NoError(t, err)
			frontendID = all.ID
			frontendBefore = c.RealCount
		}
	}
	require.NotEmpty(t, frontendID)

	for i, slug := range []string{"cat-post-1", "cat-post-2"} {
		p := &model.Post{
			Slug:       slug,
			Title:      slug,
			Status:     model.PostStatusPublished,
			CategoryID: frontendID,
		}
		if i == 0 {
			p.Status = model.PostStatusDraft // 只发一篇，另一篇是草稿
		}
		require.NoError(t, postRepo.Create(p, nil))
	}

	categories, err = svc.ListCategories()
	require.NoError(t, err)

	for _, c := range categories {
		if c.Label == "Frontend" {
			// count 是配置里的展示值，realCount 才是真实已发布篇数。
			assert.Equal(t, int64(18), c.Count, "展示值保持配置里的 18")
			assert.Equal(t, frontendBefore+1, c.RealCount, "只多了那一篇已发布的，草稿不算")
			return
		}
	}
	t.Fatal("未找到 Frontend 分类")
}
