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

	nav := &dto.NavigationState{Hidden: []string{"projects"}}
	cache.SetNavigation(nav)

	got, ok := cache.GetNavigation()
	assert.True(t, ok)
	assert.Equal(t, []string{"projects"}, got.Hidden)

	// 修改原对象不应影响缓存
	nav.Hidden[0] = "changed"
	got, _ = cache.GetNavigation()
	assert.Equal(t, "projects", got.Hidden[0])
}

func TestSiteCache_Invalidate(t *testing.T) {
	cache := NewSiteCache()
	cache.SetSiteInfo(&dto.SiteInfo{Title: "Test"})
	cache.SetNavigation(&dto.NavigationState{Hidden: []string{"links"}})

	cache.Invalidate()

	_, ok := cache.GetSiteInfo()
	assert.False(t, ok)
	_, ok = cache.GetNavigation()
	assert.False(t, ok)
}
