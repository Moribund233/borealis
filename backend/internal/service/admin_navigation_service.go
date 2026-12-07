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

// NewAdminNavigationService 绑定依赖并返回 AdminNavigationService 实例，自身不发起 IO。
func NewAdminNavigationService(cfgRepo *repository.SiteConfigRepository, cache *SiteCache) *AdminNavigationService {
	return &AdminNavigationService{
		cfgRepo: cfgRepo,
		cache:   cache,
	}
}

// GetNavigation 返回后台编辑用的导航配置。
//
// 与公开侧的 GetNavigation 有一处关键差异：配置存在但 JSON 解析失败时这里直接
// 报错，而不是回落到默认值——后台需要让编辑者看到配置确实坏了，不能悄悄覆盖。
// 只有 key 完全不存在时才返回默认导航。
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

// defaultAdminNavigation 是后台侧栏的兜底配置，只列出真实存在的前台页面。
//
// Badge 此前写死了 "42"/"12"/"NEW" 三个假数字，会被当成真实文章/项目数量展示；
// snippets/、talks/ 没有对应的后端能力，about.md、contact.sh 指向 "#"，都是死链，
// 一并去掉。与公开侧 defaultNavigation 保持同一份入口（含中文 label），避免前台
// 后台两套导航对不上。
//
// 只在 site_config 里完全没有 navigation 这一项时使用；每次返回新分配的结构体。
func defaultAdminNavigation() *dto.AdminNavigation {
	return &dto.AdminNavigation{
		Explorer: []dto.AdminNavItem{
			{Label: "首页", Path: "/"},
			{Label: "项目", Path: "/projects"},
			{Label: "归档", Path: "/archive"},
		},
		Links: []dto.AdminNavItem{
			{Label: "关于", Path: "/about"},
			{Label: "RSS", Path: "/rss.xml"},
		},
	}
}

// UpdateNavigation 把导航配置序列化后以 key "navigation" 覆盖写入，并失效站点缓存。
//
// 只失效站点信息与导航（Invalidate），不动文章/项目列表缓存——导航变化不影响它们。
// 未传的分组会被写成空，不与旧值合并。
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
