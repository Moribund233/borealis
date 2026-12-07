package service

import (
	"encoding/xml"
	"fmt"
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

// NewRSSService 绑定依赖并返回 RSSService 实例，自身不发起 IO。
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

// GenerateRSS 生成站点 RSS 2.0 XML，返回完整的 XML 文本（含 xml.Header 声明）。
//
// 条目固定取按发布时间倒序的最近 20 篇已发布文章，这个数量写死在
// FindRecentPublished(20)，没有参数可调。Description 用文章的 Excerpt，转义交给
// encoding/xml 做一次（不要再手工 html.EscapeString，否则会双重转义），正文不会出现
// 在订阅源里；PubDate 取 PublishedAt 的 RFC1123 格式，
// 时间为空时该字段留空串（不省略元素）。站点信息读取失败、文章查询失败与
// 序列化失败都返回 error，由 handler 转成 500。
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
			Description: p.Excerpt,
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

// baseURL 返回用于拼接订阅条目链接的站点基础 URL。
//
// 优先用配置里的 BASE_URL；未配置时硬编码回落到 http://localhost:8080，
// 这意味着生产环境忘记配置时，RSS 里的链接会指向 localhost。
// 返回值不带结尾斜杠，调用方需自行拼接路径。
func (s *RSSService) baseURL() string {
	if s.cfg != nil && s.cfg.BaseURL != "" {
		return s.cfg.BaseURL
	}
	return "http://localhost:8080"
}
