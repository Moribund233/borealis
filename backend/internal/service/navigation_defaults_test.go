package service

import (
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 导航的职责边界：后端只存"哪些入口被隐藏"，入口列表（path/文案/图标/顺序）
// 由前端路由表定义。这些用例钉住这条边界，避免又退回"后端下发导航项"的老路。

// 没有任何配置时，应返回"什么都没隐藏"，而不是一份写死的入口列表。
func TestGetNavigation_DefaultIsEmptyHidden(t *testing.T) {
	db := testutil.NewTestDB(t)
	cfgRepo := repository.NewSiteConfigRepository(db)
	svc := NewSiteService(cfgRepo, nil, nil, NewSiteCache())

	nav := svc.GetNavigation()
	assert.Empty(t, nav.Hidden, "没有配置时不应凭空隐藏入口")
}

// 存进去的隐藏列表必须原样返回，顺序也要保留——前端按自己的路由表顺序渲染，
// 但隐藏集合本身是精确状态，不能被悄悄排序或去重掉某一项。
func TestGetNavigation_ReturnsConfiguredHidden(t *testing.T) {
	db := testutil.NewTestDB(t)
	cfgRepo := repository.NewSiteConfigRepository(db)

	adminSvc := NewAdminNavigationService(cfgRepo, nil)
	require.NoError(t, adminSvc.UpdateNavigation(dto.AdminNavigation{
		Hidden: []string{"projects", "rss"},
	}))

	publicSvc := NewSiteService(cfgRepo, nil, nil, NewSiteCache())
	nav := publicSvc.GetNavigation()

	assert.Equal(t, []string{"projects", "rss"}, nav.Hidden)
}

// 旧版本存的是导航项数组（{"explorer":[...],"links":[...]}），结构已不兼容。
// 解析失败必须静默降级成"没有隐藏项"，让升级后的站点直接回到全部可见，
// 而不是整个接口报错或返回半截数据。
func TestGetNavigation_LegacyFormatDegradesToEmpty(t *testing.T) {
	db := testutil.NewTestDB(t)
	cfgRepo := repository.NewSiteConfigRepository(db)

	legacy := `{"explorer":[{"label":"首页","path":"/"}],"links":[]}`
	require.NoError(t, cfgRepo.BatchSave([]model.SiteConfig{
		{Key: "navigation", Value: legacy, Group: "site"},
	}))

	svc := NewSiteService(cfgRepo, nil, nil, NewSiteCache())
	nav := svc.GetNavigation()

	assert.Empty(t, nav.Hidden, "旧格式应降级为没有隐藏项")
}
