package service

import (
	"sync"

	"github.com/molder/borealis/internal/dto"
)

// SiteCache 为站点信息与导航提供进程内缓存，减少重复查询。
type SiteCache struct {
	mu         sync.RWMutex
	siteInfo   *dto.SiteInfo
	navigation map[string][]dto.NavItem
}

// NewSiteCache 创建 SiteCache 实例。
func NewSiteCache() *SiteCache {
	return &SiteCache{}
}

// GetSiteInfo 从缓存读取站点信息。
func (c *SiteCache) GetSiteInfo() (*dto.SiteInfo, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.siteInfo == nil {
		return nil, false
	}
	info := *c.siteInfo
	return &info, true
}

// SetSiteInfo 写入站点信息缓存。
func (c *SiteCache) SetSiteInfo(info *dto.SiteInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if info == nil {
		c.siteInfo = nil
		return
	}
	copyInfo := *info
	c.siteInfo = &copyInfo
}

// GetNavigation 从缓存读取导航数据。
func (c *SiteCache) GetNavigation() (map[string][]dto.NavItem, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.navigation == nil {
		return nil, false
	}
	copyNav := make(map[string][]dto.NavItem, len(c.navigation))
	for k, v := range c.navigation {
		items := make([]dto.NavItem, len(v))
		copy(items, v)
		copyNav[k] = items
	}
	return copyNav, true
}

// SetNavigation 写入导航缓存。
func (c *SiteCache) SetNavigation(navigation map[string][]dto.NavItem) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if navigation == nil {
		c.navigation = nil
		return
	}
	copyNav := make(map[string][]dto.NavItem, len(navigation))
	for k, v := range navigation {
		items := make([]dto.NavItem, len(v))
		copy(items, v)
		copyNav[k] = items
	}
	c.navigation = copyNav
}

// Invalidate 清空站点信息缓存。
func (c *SiteCache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.siteInfo = nil
	c.navigation = nil
}
