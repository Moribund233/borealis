package service

import (
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminSiteService_GetSiteConfig(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	svc := NewAdminSiteService(cfgRepo, nil)

	config, err := svc.GetSiteConfig()
	require.NoError(t, err)
	assert.Equal(t, "~/dev/blog", config.Title)
	assert.Equal(t, "Nexus Chen", config.Author.Name)
	assert.Equal(t, "42", config.Stats.Posts)
	assert.Len(t, config.Social, 4)
}

func TestAdminSiteService_UpdateSiteConfig(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	cache := NewSiteCache()
	svc := NewAdminSiteService(cfgRepo, cache)
	publicSvc := NewSiteService(cfgRepo, nil, nil, cache)

	// 先读取一次填充缓存
	_, err := publicSvc.GetSiteInfo()
	require.NoError(t, err)

	require.NoError(t, svc.UpdateSiteConfig(dto.AdminSiteConfig{
		Title:       "New Title",
		Description: "New Desc",
		Version:     "v3",
		Author: dto.AdminSiteAuthor{
			Name:     "New Author",
			Handle:   "@new",
			Role:     "Dev",
			Bio:      "bio",
			Location: "Remote",
			Email:    "new@example.com",
		},
		Stats: dto.AdminSiteStats{
			Posts:    "10",
			Reads:    "1k",
			Projects: "2",
			Stars:    "100",
		},
		Social: []dto.AdminSiteSocial{
			{Label: "GitLab", URL: "https://gitlab.com"},
		},
	}))

	// 验证缓存已刷新
	_, ok := cache.GetSiteInfo()
	assert.False(t, ok)

	info, err := publicSvc.GetSiteInfo()
	require.NoError(t, err)
	assert.Equal(t, "New Title", info.Title)
	assert.Equal(t, "New Author", info.Author.Name)
	assert.Equal(t, "10", info.Stats.Posts)
	require.Len(t, info.Social, 1)
	assert.Equal(t, "GitLab", info.Social[0].Label)
}
