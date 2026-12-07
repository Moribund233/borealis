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
	assert.Equal(t, "Borealis", config.Title)
	assert.Equal(t, "Nexus Chen", config.Author.Name)
	assert.Equal(t, "Designing Data-Intensive Applications", config.Author.Reading)
	assert.Equal(t, "正在做 v2.5", config.Author.Status)
	assert.Equal(t, "42", config.Stats.Posts)
	assert.Len(t, config.Social, 4)
	assert.Equal(t, "18°", config.Weather.Temperature)
	assert.Equal(t, "简单是可靠的前提。", config.DailyQuote.Text)
	assert.Len(t, config.TechStack, 7)
	assert.Equal(t, "12", config.ProjectStats.Total)
	assert.Equal(t, 24, config.GhStats.Repos)
	assert.Len(t, config.Languages, 5)
	assert.Len(t, config.TopRepos, 4)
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
		Hero: dto.Hero{
			Line1: "Custom line one",
			Line2: "Custom line two",
			Sub:   "Custom sub",
		},
		Author: dto.AdminSiteAuthor{
			Name:      "New Author",
			Handle:    "@new",
			Role:      "Dev",
			Bio:       "bio",
			Location:  "Remote",
			Email:     "new@example.com",
			Reading:   "Book",
			Listening: "Jazz",
			Status:    "Coding",
			Avatar:    "https://example.com/avatar.png",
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
		TechStack: []dto.TechStack{
			{Name: "Go", Level: 90},
		},
		ProjectStats: dto.ProjectStats{
			Total:        "5",
			Stars:        "1k",
			Forks:        "100",
			Contributors: "10",
		},
		GhStats: dto.GhStats{
			Repos:         10,
			Stars:         100,
			Forks:         20,
			Contributions: 50,
			OpenIssues:    1,
			OpenPRs:       2,
		},
		Languages: []dto.Language{
			{Name: "Go", Pct: 100, Color: "#00ADD8"},
		},
		TopRepos: []dto.TopRepo{
			{Name: "repo", Stars: "100"},
		},
	}))

	// 验证缓存已刷新
	_, ok := cache.GetSiteInfo()
	assert.False(t, ok)

	info, err := publicSvc.GetSiteInfo()
	require.NoError(t, err)
	assert.Equal(t, "New Title", info.Title)
	assert.Equal(t, "Custom line one", info.Hero.Line1)
	assert.Equal(t, "Custom line two", info.Hero.Line2)
	assert.Equal(t, "Custom sub", info.Hero.Sub)
	assert.Equal(t, "New Author", info.Author.Name)
	assert.Equal(t, "Book", info.Author.Reading)
	assert.Equal(t, "Coding", info.Author.Status)
	assert.Equal(t, "10", info.Stats.Posts)
	require.Len(t, info.Social, 1)
	assert.Equal(t, "GitLab", info.Social[0].Label)
	require.Len(t, info.TechStack, 1)
	assert.Equal(t, "Go", info.TechStack[0].Name)
	assert.Equal(t, "5", info.ProjectStats.Total)
	assert.Equal(t, 10, info.GhStats.Repos)
	require.Len(t, info.Languages, 1)
	assert.Equal(t, "Go", info.Languages[0].Name)
	require.Len(t, info.TopRepos, 1)
	assert.Equal(t, "repo", info.TopRepos[0].Name)

	// 验证管理员 GET 也返回新字段
	adminConfig, err := svc.GetSiteConfig()
	require.NoError(t, err)
	assert.Equal(t, "Book", adminConfig.Author.Reading)
	assert.Equal(t, "Custom line one", adminConfig.Hero.Line1)
	require.Len(t, adminConfig.TechStack, 1)
}
