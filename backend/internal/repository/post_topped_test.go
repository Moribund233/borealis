package repository

import (
	"testing"
	"time"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// setTopped 直接改库设置置顶标记，绕开 service，单独验证查询层的排序行为。
func setTopped(t *testing.T, db *gorm.DB, slug string, topped bool) {
	t.Helper()
	require.NoError(t, db.Model(&model.Post{}).Where("slug = ?", slug).Update("topped", topped).Error)
}

// 置顶是"编辑想让这篇排在最前"的手工干预，默认列表必须按它优先排序。
// 否则后台点了置顶、前台毫无变化，这个功能就是假的。
func TestPostRepository_FindAll_LatestPutsToppedFirst(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)

	// 正常顺序下最新的是 distributed-scheduler（2025-01-18）。
	posts, _, err := repo.FindAll("", "", model.PostStatusPublished, "latest", 1, 10)
	require.NoError(t, err)
	require.NotEmpty(t, posts)
	require.Equal(t, "distributed-scheduler", posts[0].Slug)

	// 把最老的一篇置顶，它必须跳到第一位。
	setTopped(t, db, "k8s-antipatterns", true)

	posts, total, err := repo.FindAll("", "", model.PostStatusPublished, "latest", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Equal(t, "k8s-antipatterns", posts[0].Slug)
}

// 多篇同时置顶时它们之间仍按发布时间倒序，而不是按置顶操作的先后。
func TestPostRepository_FindAll_MultipleToppedKeepDateOrder(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	setTopped(t, db, "back-to-monolith", true) // 2024-12-28
	setTopped(t, db, "k8s-antipatterns", true) // 2024-12-02

	posts, _, err := repo.FindAll("", "", model.PostStatusPublished, "latest", 1, 10)
	require.NoError(t, err)
	require.Len(t, posts, 5)
	assert.Equal(t, "back-to-monolith", posts[0].Slug)
	assert.Equal(t, "k8s-antipatterns", posts[1].Slug)
	// 未置顶的仍按时间排在后面。
	assert.Equal(t, "distributed-scheduler", posts[2].Slug)
}

// 分页时置顶只影响它所在的那一页：第 2 页不应该因为置顶而重复或漏掉文章。
func TestPostRepository_FindAll_ToppedRespectsPagination(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	setTopped(t, db, "k8s-antipatterns", true) // 最老的一篇

	first, total, err := repo.FindAll("", "", model.PostStatusPublished, "latest", 1, 2)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	require.Len(t, first, 2)
	assert.Equal(t, "k8s-antipatterns", first[0].Slug)

	all, _, err := repo.FindAll("", "", model.PostStatusPublished, "latest", 1, 10)
	require.NoError(t, err)
	require.Len(t, all, 5)

	seen := make(map[string]bool, 5)
	for _, p := range all {
		seen[p.Slug] = true
	}
	assert.Len(t, seen, 5, "置顶不应导致重复或丢失文章")
}

// 显式的时间/热度/标题排序是用户的主动选择，置顶不该覆盖它：
// 选了"最早优先"却看到最新的一篇排第一，会让人怀疑排序坏了。
func TestPostRepository_FindAll_ExplicitSortIgnoresTopped(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	setTopped(t, db, "distributed-scheduler", true) // 最新的一篇

	posts, _, err := repo.FindAll("", "", model.PostStatusPublished, "oldest", 1, 10)
	require.NoError(t, err)
	require.NotEmpty(t, posts)
	assert.Equal(t, "k8s-antipatterns", posts[0].Slug, "最早优先不应被置顶打断")
}

// 置顶不能把草稿带上首页：置顶只是排序偏好，不是发布动作。
func TestPostRepository_FindAll_ToppedDraftStaysHidden(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	draft := model.Post{
		Slug:   "topped-draft",
		Title:  "Topped Draft",
		Status: model.PostStatusDraft,
		Topped: true,
		Date:   ptrTime(time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)),
	}
	require.NoError(t, db.Create(&draft).Error)

	posts, total, err := repo.FindAll("", "", model.PostStatusPublished, "latest", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	for _, p := range posts {
		assert.NotEqual(t, "topped-draft", p.Slug, "草稿不该出现在公开列表")
	}
}

func ptrTime(t time.Time) *time.Time {
	return &t
}
