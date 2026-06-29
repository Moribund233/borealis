package service

import (
	"encoding/json"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
)

// AdminNavigationService 处理管理员导航配置业务逻辑。
type AdminNavigationService struct {
	cfgRepo *repository.SiteConfigRepository
	cache   *SiteCache
}

// NewAdminNavigationService 创建 AdminNavigationService 实例。
func NewAdminNavigationService(cfgRepo *repository.SiteConfigRepository, cache *SiteCache) *AdminNavigationService {
	return &AdminNavigationService{
		cfgRepo: cfgRepo,
		cache:   cache,
	}
}

// GetNavigation 返回管理员导航配置；若数据库未配置则返回默认导航。
func (s *AdminNavigationService) GetNavigation() (*dto.AdminNavigation, error) {
	configs, err := s.cfgRepo.FindAll()
	if err != nil {
		return nil, err
	}

	m := make(map[string]string, len(configs))
	for _, c := range configs {
		m[c.Key] = c.Value
	}

	if m["navigation"] == "" {
		return defaultAdminNavigation(), nil
	}

	var parsed dto.AdminNavigation
	if err := json.Unmarshal([]byte(m["navigation"]), &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse navigation config: %w", err)
	}
	return &parsed, nil
}

// defaultAdminNavigation 返回默认管理员导航配置。
func defaultAdminNavigation() *dto.AdminNavigation {
	return &dto.AdminNavigation{
		Explorer: []dto.AdminNavItem{
			{Label: "posts/", Path: "/", Badge: "42"},
			{Label: "projects/", Path: "/projects", Badge: "12"},
			{Label: "snippets/", Path: "#", Badge: "NEW"},
			{Label: "talks/", Path: "#"},
		},
		Links: []dto.AdminNavItem{
			{Label: "about.md", Path: "#"},
			{Label: "contact.sh", Path: "#"},
			{Label: "rss.xml", Path: "/rss.xml"},
		},
	}
}

// UpdateNavigation 更新导航配置并刷新缓存。
func (s *AdminNavigationService) UpdateNavigation(req dto.AdminNavigation) error {
	navJSON, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal navigation: %w", err)
	}

	configs := []model.SiteConfig{
		{Key: "navigation", Value: string(navJSON), Group: "site"},
	}

	if err := s.cfgRepo.BatchSave(configs); err != nil {
		return err
	}

	if s.cache != nil {
		s.cache.Invalidate()
	}
	return nil
}
