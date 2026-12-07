package service

import (
	"testing"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// SiteCache 此前没有任何过期机制：一旦写入，只有后台写操作显式 Invalidate 才会
// 变化。单实例下尚可，但进程内缓存遇到"另一个实例改了数据"或"某次写入写坏了"
// 就永远返回旧值，重启才能恢复。这组测试锁住 TTL：过期即视为未命中，回源查库。

// fakeClock 让测试可以推进时间，不依赖真实等待。
type fakeClock struct {
	now time.Time
}

func (f *fakeClock) Now() time.Time          { return f.now }
func (f *fakeClock) Advance(d time.Duration) { f.now = f.now.Add(d) }

func newCacheWithClock(ttl time.Duration) (*SiteCache, *fakeClock) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	cache := NewSiteCacheWithTTL(ttl)
	cache.now = clock.Now
	return cache, clock
}

func TestSiteCache_SiteInfoExpiresAfterTTL(t *testing.T) {
	cache, clock := newCacheWithClock(time.Minute)

	cache.SetSiteInfo(&dto.SiteInfo{Title: "v1"})
	_, ok := cache.GetSiteInfo()
	require.True(t, ok)

	clock.Advance(59 * time.Second)
	info, ok := cache.GetSiteInfo()
	require.True(t, ok, "TTL 未到不应过期")
	assert.Equal(t, "v1", info.Title)

	clock.Advance(2 * time.Second)
	_, ok = cache.GetSiteInfo()
	assert.False(t, ok, "超过 TTL 后必须视为未命中，让调用方回源")
}

func TestSiteCache_NavigationExpiresAfterTTL(t *testing.T) {
	cache, clock := newCacheWithClock(time.Minute)

	cache.SetNavigation(map[string][]dto.NavItem{"explorer": {{Label: "posts/", Path: "/"}}})
	_, ok := cache.GetNavigation()
	require.True(t, ok)

	clock.Advance(2 * time.Minute)
	_, ok = cache.GetNavigation()
	assert.False(t, ok)
}

func TestSiteCache_PostListExpiresAfterTTL(t *testing.T) {
	cache, clock := newCacheWithClock(time.Minute)

	page := &dto.PostPagination{List: []dto.PostListItem{{Slug: "a"}}, Total: 1, Page: 1, Size: 10}
	cache.SetPostList("key", page)
	_, ok := cache.GetPostList("key")
	require.True(t, ok)

	clock.Advance(2 * time.Minute)
	_, ok = cache.GetPostList("key")
	assert.False(t, ok)
}

// 不同缓存键各自独立计时：写第二页不应刷新第一页的时间戳。
func TestSiteCache_PostListKeysExpireIndependently(t *testing.T) {
	cache, clock := newCacheWithClock(time.Minute)

	cache.SetPostList("page1", &dto.PostPagination{Page: 1})
	clock.Advance(50 * time.Second)
	cache.SetPostList("page2", &dto.PostPagination{Page: 2})

	clock.Advance(20 * time.Second) // page1 已 70s，page2 才 20s

	_, ok := cache.GetPostList("page1")
	assert.False(t, ok, "page1 已过期")
	got, ok := cache.GetPostList("page2")
	require.True(t, ok, "page2 仍未过期")
	assert.Equal(t, 2, got.Page)
}

func TestSiteCache_ProjectListExpiresAfterTTL(t *testing.T) {
	cache, clock := newCacheWithClock(time.Minute)

	cache.SetProjectList("key", &dto.ProjectPagination{List: []dto.Project{{Slug: "a"}}, Total: 1})
	_, ok := cache.GetProjectList("key")
	require.True(t, ok)

	clock.Advance(2 * time.Minute)
	_, ok = cache.GetProjectList("key")
	assert.False(t, ok)
}

func TestSiteCache_ArchiveExpiresAfterTTL(t *testing.T) {
	cache, clock := newCacheWithClock(time.Minute)

	cache.SetArchive([]dto.ArchiveYear{{Year: 2025}})
	_, ok := cache.GetArchive()
	require.True(t, ok, "空归档也应命中")

	clock.Advance(2 * time.Minute)
	_, ok = cache.GetArchive()
	assert.False(t, ok)
}

// 空归档是一个有效结果，必须真的缓存起来（内部用 archiveValid 区分
// "已缓存但为空" 与 "从未缓存"）；TTL 到期后两者都回到未命中。
func TestSiteCache_EmptyArchiveExpiresToo(t *testing.T) {
	cache, clock := newCacheWithClock(time.Minute)

	cache.SetArchive([]dto.ArchiveYear{})
	years, ok := cache.GetArchive()
	require.True(t, ok)
	assert.Empty(t, years)

	clock.Advance(2 * time.Minute)
	_, ok = cache.GetArchive()
	assert.False(t, ok)
}

func TestSiteCache_FeaturedExpiresAfterTTL(t *testing.T) {
	cache, clock := newCacheWithClock(time.Minute)

	cache.SetFeaturedPost(&dto.PostListItem{Slug: "a"})
	cache.SetFeaturedProject(&dto.Project{Slug: "b"})
	_, okPost := cache.GetFeaturedPost()
	_, okProj := cache.GetFeaturedProject()
	require.True(t, okPost)
	require.True(t, okProj)

	clock.Advance(2 * time.Minute)
	_, okPost = cache.GetFeaturedPost()
	_, okProj = cache.GetFeaturedProject()
	assert.False(t, okPost)
	assert.False(t, okProj)
}

// 显式失效仍然立即生效，不必等 TTL；失效后重新写入应重新开始计时。
func TestSiteCache_InvalidateBeatsTTL(t *testing.T) {
	cache, clock := newCacheWithClock(time.Hour)

	cache.SetSiteInfo(&dto.SiteInfo{Title: "v1"})
	cache.Invalidate()
	_, ok := cache.GetSiteInfo()
	assert.False(t, ok, "Invalidate 应立即清除，不等 TTL")

	cache.SetSiteInfo(&dto.SiteInfo{Title: "v2"})
	clock.Advance(59 * time.Minute)
	info, ok := cache.GetSiteInfo()
	require.True(t, ok, "重新写入后应重新计时")
	assert.Equal(t, "v2", info.Title)
}

func TestSiteCache_InvalidatePublicClearsProjectAndArchive(t *testing.T) {
	cache, _ := newCacheWithClock(time.Hour)

	cache.SetProjectList("k", &dto.ProjectPagination{Total: 1})
	cache.SetArchive([]dto.ArchiveYear{{Year: 2025}})
	cache.InvalidatePublic()

	_, okProj := cache.GetProjectList("k")
	_, okArchive := cache.GetArchive()
	assert.False(t, okProj)
	assert.False(t, okArchive)
}

// ttl <= 0 表示永不过期，保持老行为：这是给"宁愿手工失效也不想让缓存抖动"的
// 部署留的开关，默认应当开启 TTL。
func TestSiteCache_ZeroTTLNeverExpires(t *testing.T) {
	cache, clock := newCacheWithClock(0)

	cache.SetSiteInfo(&dto.SiteInfo{Title: "v1"})
	clock.Advance(24 * time.Hour)

	info, ok := cache.GetSiteInfo()
	require.True(t, ok)
	assert.Equal(t, "v1", info.Title)
}

// 默认构造出来的缓存必须带 TTL —— 否则这个"加 TTL"的修复对生产装配毫无作用。
func TestNewSiteCache_HasDefaultTTL(t *testing.T) {
	cache := NewSiteCache()
	require.NotNil(t, cache)
	assert.Greater(t, cache.ttl, time.Duration(0), "NewSiteCache 必须给出非零默认 TTL")
}
