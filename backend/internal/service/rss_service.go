package service

import (
	"encoding/xml"
	"fmt"
	"html"
	"time"

	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/repository"
)

// RSSService 负责生成 RSS 2.0 订阅源。
type RSSService struct {
	cfg      *config.Config
	postRepo *repository.PostRepository
	siteSvc  *SiteService
}

// NewRSSService 创建 RSSService 实例。
func NewRSSService(cfg *config.Config, postRepo *repository.PostRepository, siteSvc *SiteService) *RSSService {
	return &RSSService{
		cfg:      cfg,
		postRepo: postRepo,
		siteSvc:  siteSvc,
	}
}

// rssEnvelope 是 RSS 2.0 根结构。
type rssEnvelope struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

// rssChannel 是 RSS 频道信息。
type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	LastBuild   string    `xml:"lastBuildDate"`
	Items       []rssItem `xml:"item"`
}

// rssItem 是 RSS 单篇文章条目。
type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	Guid        string `xml:"guid"`
}

// GenerateRSS 生成站点 RSS 2.0 XML。
//
// 返回按发布时间倒序的最近 20 篇已发布文章。
func (s *RSSService) GenerateRSS() (string, error) {
	baseURL := s.baseURL()

	siteInfo, err := s.siteSvc.GetSiteInfo()
	if err != nil {
		return "", fmt.Errorf("failed to get site info: %w", err)
	}

	posts, err := s.postRepo.FindRecentPublished(20)
	if err != nil {
		return "", fmt.Errorf("failed to fetch posts: %w", err)
	}

	items := make([]rssItem, 0, len(posts))
	for _, p := range posts {
		link := fmt.Sprintf("%s/posts/%s", baseURL, p.Slug)
		pubDate := ""
		if p.PublishedAt != nil {
			pubDate = p.PublishedAt.Format(time.RFC1123)
		}
		items = append(items, rssItem{
			Title:       p.Title,
			Link:        link,
			Description: html.EscapeString(p.Excerpt),
			PubDate:     pubDate,
			Guid:        link,
		})
	}

	env := rssEnvelope{
		Version: "2.0",
		Channel: rssChannel{
			Title:       siteInfo.Title,
			Link:        baseURL,
			Description: siteInfo.Description,
			LastBuild:   time.Now().UTC().Format(time.RFC1123),
			Items:       items,
		},
	}

	out, err := xml.MarshalIndent(env, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal rss: %w", err)
	}

	return xml.Header + string(out), nil
}

// baseURL 返回站点基础 URL，未配置时使用默认值。
func (s *RSSService) baseURL() string {
	if s.cfg != nil && s.cfg.BaseURL != "" {
		return s.cfg.BaseURL
	}
	return "http://localhost:8080"
}
