package service

import (
	"encoding/json"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
)

// SiteService 站点信息与配置业务逻辑。
type SiteService struct {
	cfgRepo      *repository.SiteConfigRepository
	tagRepo      *repository.TagRepository
	categoryRepo *repository.CategoryRepository
	cache        *SiteCache
}

// NewSiteService 创建 SiteService 实例。
func NewSiteService(cfgRepo *repository.SiteConfigRepository, tagRepo *repository.TagRepository, categoryRepo *repository.CategoryRepository, cache *SiteCache) *SiteService {
	if cache == nil {
		cache = NewSiteCache()
	}
	return &SiteService{
		cfgRepo:      cfgRepo,
		tagRepo:      tagRepo,
		categoryRepo: categoryRepo,
		cache:        cache,
	}
}

// GetSiteInfo 返回站点基本信息，优先从缓存读取。
func (s *SiteService) GetSiteInfo() (*dto.SiteInfo, error) {
	if info, ok := s.cache.GetSiteInfo(); ok {
		return info, nil
	}

	configs, err := s.cfgRepo.FindAll()
	if err != nil {
		return nil, err
	}

	m := make(map[string]string, len(configs))
	for _, c := range configs {
		m[c.Key] = c.Value
	}

	social := defaultSocialLinks(m["author_email"])
	if m["social"] != "" {
		var parsed []dto.Social
		if err := json.Unmarshal([]byte(m["social"]), &parsed); err == nil {
			social = parsed
		}
	}

	info := &dto.SiteInfo{
		Title:       m["title"],
		Description: m["description"],
		Version:     m["version"],
		Path:        parseSitePath(m["path"], defaultSitePath()),
		Author: dto.Author{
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
		Stats: dto.Stats{
			Posts:    m["stats_posts"],
			Reads:    m["stats_reads"],
			Projects: m["stats_projects"],
			Stars:    m["stats_stars"],
		},
		Social:       social,
		TechStack:    parseJSONSlice(m["tech_stack"], defaultTechStack()),
		BootLines:    parseJSONSlice(m["boot_lines"], defaultBootLines()),
		ProjectStats: parseProjectStats(m["project_stats"]),
		GhStats:      parseGhStats(m["gh_stats"]),
		Languages:    parseJSONSlice(m["languages"], defaultLanguages()),
		TopRepos:     parseJSONSlice(m["top_repos"], defaultTopRepos()),
	}
	s.cache.SetSiteInfo(info)
	return info, nil
}

// GetStats 返回站点统计数据。
func (s *SiteService) GetStats() (*dto.Stats, error) {
	info, err := s.GetSiteInfo()
	if err != nil {
		return nil, err
	}
	return &info.Stats, nil
}

// ListTags 返回所有标签。
func (s *SiteService) ListTags() ([]dto.Tag, error) {
	tags, err := s.tagRepo.FindAll()
	if err != nil {
		return nil, err
	}
	return toTagDTOs(tags), nil
}

// ListCategories 返回所有分类。
func (s *SiteService) ListCategories() ([]dto.Category, error) {
	categories, err := s.categoryRepo.FindAll()
	if err != nil {
		return nil, err
	}

	items := make([]dto.Category, 0, len(categories))
	for _, c := range categories {
		items = append(items, dto.Category{
			Label: c.Label,
			Color: c.Color,
			Count: c.Count,
			IsNew: c.IsNew,
		})
	}
	return items, nil
}

// GetNavigation 返回导航数据，优先从缓存读取。
func (s *SiteService) GetNavigation() map[string][]dto.NavItem {
	if nav, ok := s.cache.GetNavigation(); ok {
		return nav
	}

	configs, err := s.cfgRepo.FindAll()
	if err != nil {
		return defaultNavigation()
	}

	m := make(map[string]string, len(configs))
	for _, c := range configs {
		m[c.Key] = c.Value
	}

	nav := defaultNavigation()
	if m["navigation"] != "" {
		var parsed map[string][]dto.NavItem
		if err := json.Unmarshal([]byte(m["navigation"]), &parsed); err == nil {
			if len(parsed) > 0 {
				nav = parsed
			}
		}
	}

	s.cache.SetNavigation(nav)
	return nav
}

// defaultNavigation 返回默认导航数据。
func defaultNavigation() map[string][]dto.NavItem {
	return map[string][]dto.NavItem{
		"explorer": {
			{Label: "posts/", Path: "/", Badge: "42"},
			{Label: "projects/", Path: "/projects", Badge: "12"},
			{Label: "snippets/", Path: "#", Badge: "NEW"},
			{Label: "talks/", Path: "#"},
		},
		"links": {
			{Label: "about.md", Path: "#"},
			{Label: "contact.sh", Path: "#"},
			{Label: "rss.xml", Path: "/rss.xml"},
		},
	}
}

// defaultSocialLinks 返回默认社交链接。
func defaultSocialLinks(email string) []dto.Social {
	return []dto.Social{
		{Label: "GitHub", URL: "https://github.com"},
		{Label: "Twitter", URL: "https://twitter.com"},
		{Label: "RSS", URL: "/rss.xml"},
		{Label: "Mail", URL: "mailto:" + email},
	}
}
