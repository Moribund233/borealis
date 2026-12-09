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
	// 后台读到的也是"隐藏状态"，不是入口列表；没有配置时为空列表而非 nil。
	assert.NotNil(t, nav.Hidden, "应返回空切片而不是 nil，省得前端判空")
	assert.Empty(t, nav.Hidden)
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
		Hidden: []string{"archive"},
	}))

	// 验证缓存已失效
	_, ok := cache.GetNavigation()
	assert.False(t, ok)

	nav := publicSvc.GetNavigation()
	require.Len(t, nav.Hidden, 1)
	assert.Equal(t, "archive", nav.Hidden[0])
}
