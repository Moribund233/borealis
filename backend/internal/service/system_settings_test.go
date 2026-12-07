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

func newSystemSettingsService(t *testing.T) (*SystemSettingsService, *repository.SiteConfigRepository) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)
	cfgRepo := repository.NewSiteConfigRepository(db)
	return NewSystemSettingsService(cfgRepo), cfgRepo
}

// 从未配置过时，取到的是内置默认值：RSS 与评论开启、备份关闭。
func TestSystemSettingsService_DefaultsWhenUnconfigured(t *testing.T) {
	svc, _ := newSystemSettingsService(t)

	settings, err := svc.Get()
	require.NoError(t, err)
	assert.True(t, settings.RSS)
	assert.True(t, settings.Comments)
	assert.False(t, settings.Backup)
}

// 关掉之后必须立刻读到关闭状态，否则"改了设置但行为不变"会让后台显得在骗人。
func TestSystemSettingsService_ReadsUpdatedValues(t *testing.T) {
	svc, cfgRepo := newSystemSettingsService(t)

	settings := defaultSystemSettings()
	settings.RSS = false
	settings.Comments = false
	settings.Backup = true
	require.NoError(t, saveSystemSettings(cfgRepo, settings))

	got, err := svc.Get()
	require.NoError(t, err)
	assert.False(t, got.RSS)
	assert.False(t, got.Comments)
	assert.True(t, got.Backup)
}

// 缓存命中期间直接改库不会反映出来（避免每个 RSS 请求都打一次库），
// 但 Invalidate 之后必须重新读。
func TestSystemSettingsService_CacheAndInvalidate(t *testing.T) {
	svc, cfgRepo := newSystemSettingsService(t)

	first, err := svc.Get()
	require.NoError(t, err)
	require.True(t, first.RSS)

	settings := defaultSystemSettings()
	settings.RSS = false
	require.NoError(t, saveSystemSettings(cfgRepo, settings))

	cached, err := svc.Get()
	require.NoError(t, err)
	assert.True(t, cached.RSS, "缓存有效期内应仍读到旧值")

	svc.Invalidate()

	fresh, err := svc.Get()
	require.NoError(t, err)
	assert.False(t, fresh.RSS, "Invalidate 之后应读到新值")
}

// 三个便捷判断是业务侧真正的入口，单独覆盖，避免只在 Get 上测。
func TestSystemSettingsService_FeatureHelpers(t *testing.T) {
	svc, cfgRepo := newSystemSettingsService(t)

	settings := defaultSystemSettings()
	settings.RSS = false
	settings.Comments = false
	settings.Backup = true
	require.NoError(t, saveSystemSettings(cfgRepo, settings))
	svc.Invalidate()

	rss, err := svc.RSSEnabled()
	require.NoError(t, err)
	assert.False(t, rss)

	comments, err := svc.CommentsEnabled()
	require.NoError(t, err)
	assert.False(t, comments)

	backup, err := svc.BackupEnabled()
	require.NoError(t, err)
	assert.True(t, backup)
}

// 后台保存设置之后，缓存必须失效，否则管理员会看到"保存成功但没生效"。
func TestAdminSettingsService_UpdateInvalidatesProviderCache(t *testing.T) {
	svc, cfgRepo := newSystemSettingsService(t)

	adminSvc := NewAdminSettingsService(cfgRepo, svc)

	before, err := svc.Get()
	require.NoError(t, err)
	require.True(t, before.RSS)

	req := dto.AdminSystemSettings{
		SEO:      dto.AdminSEOSettings{Title: "t", Description: "d", Keywords: "k"},
		RSS:      false,
		Comments: true,
		Backup:   false,
	}
	require.NoError(t, adminSvc.UpdateSettings(req))

	after, err := svc.Get()
	require.NoError(t, err)
	assert.False(t, after.RSS, "后台保存后缓存应失效")
}

// saveSystemSettings 直接把设置写进 site_configs，模拟"设置已经存在"的状态。
func saveSystemSettings(cfgRepo *repository.SiteConfigRepository, settings *dto.AdminSystemSettings) error {
	raw, err := marshalSettings(settings)
	if err != nil {
		return err
	}
	return cfgRepo.BatchSave([]model.SiteConfig{
		{Key: "system_settings", Value: raw, Group: "system"},
	})
}
