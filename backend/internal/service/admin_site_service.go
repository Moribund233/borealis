package service

import (
	"encoding/json"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
)

// AdminSiteService 处理管理员站点配置业务逻辑。
type AdminSiteService struct {
	cfgRepo *repository.SiteConfigRepository
	cache   *SiteCache
}

// NewAdminSiteService 绑定依赖并返回 AdminSiteService 实例，自身不发起 IO。
func NewAdminSiteService(cfgRepo *repository.SiteConfigRepository, cache *SiteCache) *AdminSiteService {
	return &AdminSiteService{
		cfgRepo: cfgRepo,
		cache:   cache,
	}
}

// GetSiteConfig 读取 site_config 全表并拼装成后台站点配置视图。
//
// 纯展示字段（title/description 等）缺失即为空串；JSON 类字段（tech_stack、
// languages、top_repos）解析失败时回落内置默认值。
// 社交链接是唯一例外：key 存在但 JSON 坏了会得到 nil 而不是默认值，
// 只有 key 完全不存在时才用默认社交链接。
func (s *AdminSiteService) GetSiteConfig() (*dto.AdminSiteConfig, error) {
	configs, err := s.cfgRepo.FindAll()
	if err != nil {
		return nil, err
	}

	m := make(map[string]string, len(configs))
	for _, c := range configs {
		m[c.Key] = c.Value
	}

	config := &dto.AdminSiteConfig{
		Title:       m["title"],
		Description: m["description"],
		Version:     m["version"],
		Hero: dto.Hero{
			Line1: m["hero_line1"],
			Line2: m["hero_line2"],
			Sub:   m["hero_sub"],
		},
		Weather:     parseWeather(m["weather"]),
		DailyQuote:  parseDailyQuote(m["daily_quote"]),
		Author: dto.AdminSiteAuthor{
			Name:      m["author_name"],
			Handle:    m["author_handle"],
			Role:      m["author_role"],
			Bio:       m["author_bio"],
			Location:  m["author_location"],
			Email:     m["author_email"],
			Reading:   m["author_reading"],
			Listening: m["author_listening"],
			Status:    m["author_status"],
			Avatar:    m["author_avatar"],
		},
		Stats: dto.AdminSiteStats{
			Posts:    m["stats_posts"],
			Reads:    m["stats_reads"],
			Projects: m["stats_projects"],
			Stars:    m["stats_stars"],
		},
		TechStack:    parseJSONSlice(m["tech_stack"], defaultTechStack()),
		ProjectStats: parseProjectStats(m["project_stats"]),
		GhStats:      parseGhStats(m["gh_stats"]),
		Languages:    parseJSONSlice(m["languages"], defaultLanguages()),
		TopRepos:     parseJSONSlice(m["top_repos"], defaultTopRepos()),
	}

	if m["social"] != "" {
		var social []dto.AdminSiteSocial
		if err := json.Unmarshal([]byte(m["social"]), &social); err == nil {
			config.Social = social
		}
	} else {
		config.Social = defaultAdminSocialLinks()
	}

	return config, nil
}

// UpdateSiteConfig 把整份站点配置序列化后逐 key 覆盖写入，并失效站点缓存。
//
// 全量覆盖：下面列出的每个 key 都会被写入，请求体没传的字段会以空串落库，
// 不是字段级合并——前端提交前必须把完整配置回填，否则会把已有内容清空。
// 结构化字段先各自 marshal，任一失败整体不写；写入靠 BatchSave 的单条 SQL 保证原子性。
// 成功后只失效站点信息与导航（Invalidate），不影响文章/项目列表缓存。
func (s *AdminSiteService) UpdateSiteConfig(req dto.AdminSiteConfig) error {
	socialJSON, err := json.Marshal(req.Social)
	if err != nil {
		return fmt.Errorf("failed to marshal social links: %w", err)
	}

	techStackJSON, err := json.Marshal(req.TechStack)
	if err != nil {
		return fmt.Errorf("failed to marshal tech stack: %w", err)
	}

	weatherJSON, err := json.Marshal(req.Weather)
	if err != nil {
		return fmt.Errorf("failed to marshal weather: %w", err)
	}

	dailyQuoteJSON, err := json.Marshal(req.DailyQuote)
	if err != nil {
		return fmt.Errorf("failed to marshal daily quote: %w", err)
	}

	projectStatsJSON, err := json.Marshal(req.ProjectStats)
	if err != nil {
		return fmt.Errorf("failed to marshal project stats: %w", err)
	}

	ghStatsJSON, err := json.Marshal(req.GhStats)
	if err != nil {
		return fmt.Errorf("failed to marshal gh stats: %w", err)
	}

	languagesJSON, err := json.Marshal(req.Languages)
	if err != nil {
		return fmt.Errorf("failed to marshal languages: %w", err)
	}

	topReposJSON, err := json.Marshal(req.TopRepos)
	if err != nil {
		return fmt.Errorf("failed to marshal top repos: %w", err)
	}

	configs := []model.SiteConfig{
		{Key: "title", Value: req.Title, Group: "site"},
		{Key: "description", Value: req.Description, Group: "site"},
		{Key: "version", Value: req.Version, Group: "site"},
		{Key: "hero_line1", Value: req.Hero.Line1, Group: "site"},
		{Key: "hero_line2", Value: req.Hero.Line2, Group: "site"},
		{Key: "hero_sub", Value: req.Hero.Sub, Group: "site"},
		{Key: "weather", Value: string(weatherJSON), Group: "site"},
		{Key: "daily_quote", Value: string(dailyQuoteJSON), Group: "site"},
		{Key: "author_name", Value: req.Author.Name, Group: "author"},
		{Key: "author_handle", Value: req.Author.Handle, Group: "author"},
		{Key: "author_role", Value: req.Author.Role, Group: "author"},
		{Key: "author_bio", Value: req.Author.Bio, Group: "author"},
		{Key: "author_location", Value: req.Author.Location, Group: "author"},
		{Key: "author_email", Value: req.Author.Email, Group: "author"},
		{Key: "author_reading", Value: req.Author.Reading, Group: "author"},
		{Key: "author_listening", Value: req.Author.Listening, Group: "author"},
		{Key: "author_status", Value: req.Author.Status, Group: "author"},
		{Key: "author_avatar", Value: req.Author.Avatar, Group: "author"},
		{Key: "stats_posts", Value: req.Stats.Posts, Group: "stats"},
		{Key: "stats_reads", Value: req.Stats.Reads, Group: "stats"},
		{Key: "stats_projects", Value: req.Stats.Projects, Group: "stats"},
		{Key: "stats_stars", Value: req.Stats.Stars, Group: "stats"},
		{Key: "social", Value: string(socialJSON), Group: "site"},
		{Key: "tech_stack", Value: string(techStackJSON), Group: "site"},
		{Key: "project_stats", Value: string(projectStatsJSON), Group: "stats"},
		{Key: "gh_stats", Value: string(ghStatsJSON), Group: "stats"},
		{Key: "languages", Value: string(languagesJSON), Group: "stats"},
		{Key: "top_repos", Value: string(topReposJSON), Group: "stats"},
	}

	if err := s.cfgRepo.BatchSave(configs); err != nil {
		return err
	}

	if s.cache != nil {
		s.cache.Invalidate()
	}
	return nil
}

// defaultAdminSocialLinks 是社交链接的硬编码占位值，"hello@example.com" 这类
// 地址不是任何人的真实邮箱，需要管理员自己改成真实账号。
//
// 只在 site_config 里没有 social 时使用。
func defaultAdminSocialLinks() []dto.AdminSiteSocial {
	return []dto.AdminSiteSocial{
		{Label: "GitHub", URL: "https://github.com"},
		{Label: "Twitter", URL: "https://twitter.com"},
		{Label: "RSS", URL: "/rss.xml"},
		{Label: "Mail", URL: "mailto:hello@example.com"},
	}
}
