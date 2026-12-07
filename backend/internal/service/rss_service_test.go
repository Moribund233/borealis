package service

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/model"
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
	assert.Contains(t, rss, "<title>Borealis</title>")
	assert.Contains(t, rss, "<link>https://example.com</link>")
	assert.Contains(t, rss, "<description>Nexus Chen 的个人博客：架构、性能，以及偶尔的诗。</description>")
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

// RSS 的 description 是纯文本节点，encoding/xml 已经会转义一次；
// 生成前再调用 html.EscapeString 会把 < 和 & 转成 &lt; / &amp; 后又被转义第二遍，
// 订阅器里最终看到的是字面量 &lt; 与 &amp;。解析回来应与原文完全一致。
func TestRSSService_GenerateRSS_DescriptionEscapedOnce(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	excerpt := `Rust & Node <script> "quoted" 'single'`
	require.NoError(t, db.Model(&model.Post{}).
		Where("slug = ?", "distributed-scheduler").
		Update("excerpt", excerpt).Error)

	postRepo := repository.NewPostRepository(db)
	cfgRepo := repository.NewSiteConfigRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	siteSvc := NewSiteService(cfgRepo, tagRepo, categoryRepo, nil)
	svc := NewRSSService(&config.Config{BaseURL: "https://example.com"}, postRepo, siteSvc)

	rss, err := svc.GenerateRSS()
	require.NoError(t, err)

	var feed struct {
		Items []struct {
			Description string `xml:"description"`
		} `xml:"channel>item"`
	}
	require.NoError(t, xml.Unmarshal([]byte(rss), &feed))

	for _, item := range feed.Items {
		if item.Description == excerpt {
			return
		}
	}
	t.Fatalf("RSS 描述应等于原文一次转义后的内容，实际被双重转义：\n%s", rss)
}
