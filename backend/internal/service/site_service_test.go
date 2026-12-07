package service

import (
	"testing"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSiteService_GetSiteInfo(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	cache := NewSiteCache()
	svc := NewSiteService(cfgRepo, tagRepo, categoryRepo, cache)

	info, err := svc.GetSiteInfo()
	require.NoError(t, err)
	assert.Equal(t, "Borealis", info.Title)
	assert.Equal(t, "Nexus Chen", info.Author.Name)
	assert.Equal(t, "Designing Data-Intensive Applications", info.Author.Reading)
	assert.Equal(t, "正在做 v2.5", info.Author.Status)
	assert.Equal(t, "42", info.Stats.Posts)
	assert.Len(t, info.Social, 4)
	assert.Equal(t, "18°", info.Weather.Temperature)
	assert.Equal(t, "上海", info.Weather.City)
	assert.Equal(t, "晴", info.Weather.Condition)
	assert.Equal(t, "简单是可靠的前提。", info.DailyQuote.Text)
	assert.Equal(t, "Edsger W. Dijkstra", info.DailyQuote.Author)
	assert.Len(t, info.TechStack, 7)
	assert.Equal(t, "12", info.ProjectStats.Total)
	assert.Equal(t, 24, info.GhStats.Repos)
	assert.Len(t, info.Languages, 5)
	assert.Len(t, info.TopRepos, 4)

	// 第二次应从缓存读取
	cached, ok := cache.GetSiteInfo()
	require.True(t, ok)
	assert.Equal(t, info.Title, cached.Title)
}

func TestSiteService_GetSiteInfo_CustomSocial(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	svc := NewSiteService(cfgRepo, tagRepo, categoryRepo, nil)

	// 更新 social 配置
	require.NoError(t, cfgRepo.BatchSave([]model.SiteConfig{
		{Key: "social", Value: `[{"label":"LinkedIn","url":"https://linkedin.com"}]`, Group: "site"},
	}))

	info, err := svc.GetSiteInfo()
	require.NoError(t, err)
	require.Len(t, info.Social, 1)
	assert.Equal(t, "LinkedIn", info.Social[0].Label)
}

func TestSiteService_ListCategories(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	svc := NewSiteService(cfgRepo, tagRepo, categoryRepo, nil)

	categories, err := svc.ListCategories()
	require.NoError(t, err)
	assert.Len(t, categories, 6)
}

func TestSiteService_GetNavigation(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	cache := NewSiteCache()
	svc := NewSiteService(cfgRepo, tagRepo, categoryRepo, cache)

	nav := svc.GetNavigation()
	require.NotNil(t, nav)
	assert.Len(t, nav["explorer"], 5)
	assert.Len(t, nav["links"], 1)

	// 验证缓存
	cached, ok := cache.GetNavigation()
	require.True(t, ok)
	assert.Len(t, cached["explorer"], 5)
}

func TestSiteService_GetNavigation_Custom(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	svc := NewSiteService(cfgRepo, tagRepo, categoryRepo, nil)

	require.NoError(t, cfgRepo.BatchSave([]model.SiteConfig{
		{Key: "navigation", Value: `{"explorer":[{"label":"home","path":"/"}],"links":[]}`, Group: "site"},
	}))

	nav := svc.GetNavigation()
	require.Len(t, nav["explorer"], 1)
	assert.Equal(t, "home", nav["explorer"][0].Label)
}
