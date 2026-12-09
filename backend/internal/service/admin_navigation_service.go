package service

import (
	"encoding/json"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
)

// AdminNavigationService 处理管理员导航配置业务逻辑。
//
// 这里管理的只是"哪些入口被隐藏"的状态：入口列表（path/文案/图标/顺序）由前端
// 路由表定义，后端不再存条目，也就不存在后端写死路由、label 与 i18n 打架、
// 条目顺序与前端不一致这类问题。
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

// GetNavigation 返回后台编辑用的导航状态。
//
// 与公开侧的差异：配置存在但 JSON 解析失败时这里直接报错，而不是回落到默认值——
// 后台需要让编辑者看到配置确实坏了，不能悄悄覆盖。只有 key 完全不存在时才返回
// 空状态（即"什么都没隐藏"）。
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
		return &dto.AdminNavigation{Hidden: []string{}}, nil
	}

	var parsed dto.AdminNavigation
	if err := json.Unmarshal([]byte(m["navigation"]), &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse navigation config: %w", err)
	}
	// 保证前端拿到的是数组而不是 null，省得每处渲染都要判空。
	if parsed.Hidden == nil {
		parsed.Hidden = []string{}
	}
	return &parsed, nil
}

// UpdateNavigation 把导航状态序列化后以 key "navigation" 覆盖写入，并失效站点缓存。
//
// 只失效站点信息与导航（Invalidate），不动文章/项目列表缓存——导航变化不影响它们。
func (s *AdminNavigationService) UpdateNavigation(req dto.AdminNavigation) error {
	if req.Hidden == nil {
		req.Hidden = []string{}
	}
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
