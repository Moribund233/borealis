package service

import (
	"testing"

	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostService_ListPosts(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewPostService(repository.NewPostRepository(db), NewSiteCache())
	result, err := svc.ListPosts("", "", "latest", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(5), result.Total)
	assert.Equal(t, "distributed-scheduler", result.List[0].Slug)
}

// 分类与标签走不同的缓存键：先后查两个分类必须拿到各自的结果，不能命中同一份
// 缓存。缓存键漏掉 category 时这条测试会红。
func TestPostService_ListPosts_CategoryIsolation(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewPostService(repository.NewPostRepository(db), NewSiteCache())

	frontend, err := svc.ListPosts("Frontend", "", "latest", 1, 10)
	require.NoError(t, err)
	require.Equal(t, int64(1), frontend.Total)
	assert.Equal(t, "rsc-truth", frontend.List[0].Slug)

	backend, err := svc.ListPosts("Backend", "", "latest", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), backend.Total)
	assert.Equal(t, "distributed-scheduler", backend.List[0].Slug)

	// 再查一次 Frontend：这次应命中缓存，且仍是 Frontend 的结果
	again, err := svc.ListPosts("Frontend", "", "latest", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, "rsc-truth", again.List[0].Slug)
}

func TestPostService_GetPost(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewPostService(repository.NewPostRepository(db), NewSiteCache())
	post, err := svc.GetPost("rsc-truth")
	require.NoError(t, err)
	require.NotNil(t, post)
	assert.Equal(t, "React Server Components 的真相：它到底解决了什么问题？", post.Title)
	assert.True(t, post.Published)
}

func TestPostService_GetRelatedPosts(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewPostService(repository.NewPostRepository(db), NewSiteCache())
	posts, err := svc.GetRelatedPosts("k8s-antipatterns", 4)
	require.NoError(t, err)
	assert.NotEmpty(t, posts)
}

func TestPostService_GetPrevNext(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewPostService(repository.NewPostRepository(db), NewSiteCache())
	nav, err := svc.GetPrevNext("back-to-monolith")
	require.NoError(t, err)
	require.NotNil(t, nav)
	// 2024-12-28 的前一篇是 2024-12-15，下一篇不存在（最新）
	assert.NotNil(t, nav.Prev)
	assert.Equal(t, "llm-code-review-agent", nav.Prev.Slug)
}
