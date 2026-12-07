package service

import (
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminNavigationService_GetNavigation(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	svc := NewAdminNavigationService(cfgRepo, nil)

	nav, err := svc.GetNavigation()
	require.NoError(t, err)
	assert.Len(t, nav.Explorer, 5)
	assert.Len(t, nav.Links, 1)
}

func TestAdminNavigationService_UpdateNavigation(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	cache := NewSiteCache()
	svc := NewAdminNavigationService(cfgRepo, cache)
	publicSvc := NewSiteService(cfgRepo, nil, nil, cache)

	// 先填充缓存
	_ = publicSvc.GetNavigation()

	require.NoError(t, svc.UpdateNavigation(dto.AdminNavigation{
		Explorer: []dto.AdminNavItem{
			{Label: "home/", Path: "/", Badge: "NEW"},
		},
		Links: []dto.AdminNavItem{
			{Label: "about.md", Path: "/about"},
		},
	}))

	// 验证缓存已刷新
	_, ok := cache.GetNavigation()
	assert.False(t, ok)

	nav := publicSvc.GetNavigation()
	require.Len(t, nav["explorer"], 1)
	assert.Equal(t, "home/", nav["explorer"][0].Label)
	require.Len(t, nav["links"], 1)
	assert.Equal(t, "/about", nav["links"][0].Path)
}
