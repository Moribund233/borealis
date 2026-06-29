package service

import (
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/stretchr/testify/assert"
)

func TestSiteCache_GetSetSiteInfo(t *testing.T) {
	cache := NewSiteCache()
	_, ok := cache.GetSiteInfo()
	assert.False(t, ok)

	info := &dto.SiteInfo{Title: "Test", Version: "v1"}
	cache.SetSiteInfo(info)

	got, ok := cache.GetSiteInfo()
	assert.True(t, ok)
	assert.Equal(t, "Test", got.Title)

	// 修改原对象不应影响缓存
	info.Title = "Changed"
	got, _ = cache.GetSiteInfo()
	assert.Equal(t, "Test", got.Title)
}

func TestSiteCache_GetSetNavigation(t *testing.T) {
	cache := NewSiteCache()
	_, ok := cache.GetNavigation()
	assert.False(t, ok)

	nav := map[string][]dto.NavItem{
		"explorer": {{Label: "posts/", Path: "/"}},
	}
	cache.SetNavigation(nav)

	got, ok := cache.GetNavigation()
	assert.True(t, ok)
	assert.Len(t, got["explorer"], 1)

	// 修改原对象不应影响缓存
	nav["explorer"][0].Label = "changed"
	got, _ = cache.GetNavigation()
	assert.Equal(t, "posts/", got["explorer"][0].Label)
}

func TestSiteCache_Invalidate(t *testing.T) {
	cache := NewSiteCache()
	cache.SetSiteInfo(&dto.SiteInfo{Title: "Test"})
	cache.SetNavigation(map[string][]dto.NavItem{"links": {{Label: "x", Path: "#"}}})

	cache.Invalidate()

	_, ok := cache.GetSiteInfo()
	assert.False(t, ok)
	_, ok = cache.GetNavigation()
	assert.False(t, ok)
}
