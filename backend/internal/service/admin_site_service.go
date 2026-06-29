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

// NewAdminSiteService 创建 AdminSiteService 实例。
func NewAdminSiteService(cfgRepo *repository.SiteConfigRepository, cache *SiteCache) *AdminSiteService {
	return &AdminSiteService{
		cfgRepo: cfgRepo,
		cache:   cache,
	}
}

// GetSiteConfig 返回完整站点配置。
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
		Path:        parseAdminSitePath(m["path"], defaultAdminSitePath()),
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
		BootLines:    parseJSONSlice(m["boot_lines"], defaultBootLines()),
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

// UpdateSiteConfig 更新站点配置并刷新缓存。
func (s *AdminSiteService) UpdateSiteConfig(req dto.AdminSiteConfig) error {
	socialJSON, err := json.Marshal(req.Social)
	if err != nil {
		return fmt.Errorf("failed to marshal social links: %w", err)
	}

	pathJSON, err := json.Marshal(req.Path)
	if err != nil {
		return fmt.Errorf("failed to marshal path: %w", err)
	}

	techStackJSON, err := json.Marshal(req.TechStack)
	if err != nil {
		return fmt.Errorf("failed to marshal tech stack: %w", err)
	}

	bootLinesJSON, err := json.Marshal(req.BootLines)
	if err != nil {
		return fmt.Errorf("failed to marshal boot lines: %w", err)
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
		{Key: "path", Value: string(pathJSON), Group: "site"},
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
		{Key: "boot_lines", Value: string(bootLinesJSON), Group: "site"},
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

// defaultAdminSocialLinks 返回默认管理员社交链接。
func defaultAdminSocialLinks() []dto.AdminSiteSocial {
	return []dto.AdminSiteSocial{
		{Label: "GitHub", URL: "https://github.com"},
		{Label: "Twitter", URL: "https://twitter.com"},
		{Label: "RSS", URL: "/rss.xml"},
		{Label: "Mail", URL: "mailto:hello@example.com"},
	}
}
