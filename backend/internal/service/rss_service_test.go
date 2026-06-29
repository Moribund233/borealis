package service

import (
	"strings"
	"testing"

	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRSSService_GenerateRSS(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfg := &config.Config{BaseURL: "https://example.com"}
	postRepo := repository.NewPostRepository(db)
	cfgRepo := repository.NewSiteConfigRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	siteSvc := NewSiteService(cfgRepo, tagRepo, categoryRepo, nil)
	svc := NewRSSService(cfg, postRepo, siteSvc)

	rss, err := svc.GenerateRSS()
	require.NoError(t, err)
	assert.Contains(t, rss, `<?xml version="1.0" encoding="UTF-8"?>`)
	assert.Contains(t, rss, `<rss version="2.0">`)
	assert.Contains(t, rss, "<title>~/dev/blog</title>")
	assert.Contains(t, rss, "<link>https://example.com</link>")
	assert.Contains(t, rss, "<description>Full-Stack Engineer</description>")
	assert.Contains(t, rss, "<item>")
	assert.Contains(t, rss, "<title>我如何用 Rust 重写 Node.js 服务，性能提升 40 倍</title>")
	assert.Contains(t, rss, "<link>https://example.com/posts/distributed-scheduler</link>")
}

func TestRSSService_GenerateRSS_DefaultBaseURL(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	cfgRepo := repository.NewSiteConfigRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	siteSvc := NewSiteService(cfgRepo, tagRepo, categoryRepo, nil)
	svc := NewRSSService(nil, postRepo, siteSvc)

	rss, err := svc.GenerateRSS()
	require.NoError(t, err)
	assert.True(t, strings.Contains(rss, "http://localhost:8080"))
}
