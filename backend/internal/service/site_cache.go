package service

import (
	"sync"

	"github.com/molder/borealis/internal/dto"
)

// SiteCache 为站点信息、导航与公开查询提供进程内缓存，减少重复数据库访问。
type SiteCache struct {
	mu              sync.RWMutex
	siteInfo        *dto.SiteInfo
	navigation      map[string][]dto.NavItem
	postList        map[string]*dto.PostPagination
	projectList     map[string][]dto.Project
	archive         []dto.ArchiveYear
	archiveValid    bool
	featuredPost    *dto.PostListItem
	featuredProject *dto.Project
}

// NewSiteCache 创建 SiteCache 实例。
func NewSiteCache() *SiteCache {
	return &SiteCache{
		postList:    make(map[string]*dto.PostPagination),
		projectList: make(map[string][]dto.Project),
	}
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

// GetPostList 从缓存读取文章列表。
func (c *SiteCache) GetPostList(key string) (*dto.PostPagination, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.postList[key]
	if !ok || val == nil {
		return nil, false
	}
	copyVal := *val
	return &copyVal, true
}

// SetPostList 写入文章列表缓存。
func (c *SiteCache) SetPostList(key string, value *dto.PostPagination) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value == nil {
		delete(c.postList, key)
		return
	}
	copyVal := *value
	c.postList[key] = &copyVal
}

// GetProjectList 从缓存读取项目列表。
func (c *SiteCache) GetProjectList(key string) ([]dto.Project, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.projectList[key]
	if !ok || val == nil {
		return nil, false
	}
	copyVal := make([]dto.Project, len(val))
	copy(copyVal, val)
	return copyVal, true
}

// SetProjectList 写入项目列表缓存。
func (c *SiteCache) SetProjectList(key string, value []dto.Project) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value == nil {
		delete(c.projectList, key)
		return
	}
	copyVal := make([]dto.Project, len(value))
	copy(copyVal, value)
	c.projectList[key] = copyVal
}

// GetArchive 从缓存读取归档数据。
func (c *SiteCache) GetArchive() ([]dto.ArchiveYear, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if !c.archiveValid {
		return nil, false
	}
	copyVal := make([]dto.ArchiveYear, len(c.archive))
	copy(copyVal, c.archive)
	return copyVal, true
}

// SetArchive 写入归档缓存。
func (c *SiteCache) SetArchive(value []dto.ArchiveYear) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value == nil {
		c.archive = nil
		c.archiveValid = false
		return
	}
	copyVal := make([]dto.ArchiveYear, len(value))
	copy(copyVal, value)
	c.archive = copyVal
	c.archiveValid = true
}

// GetFeaturedPost 从缓存读取特色文章。
func (c *SiteCache) GetFeaturedPost() (*dto.PostListItem, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.featuredPost == nil {
		return nil, false
	}
	copyVal := *c.featuredPost
	return &copyVal, true
}

// SetFeaturedPost 写入特色文章缓存。
func (c *SiteCache) SetFeaturedPost(value *dto.PostListItem) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value == nil {
		c.featuredPost = nil
		return
	}
	copyVal := *value
	c.featuredPost = &copyVal
}

// GetFeaturedProject 从缓存读取特色项目。
func (c *SiteCache) GetFeaturedProject() (*dto.Project, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.featuredProject == nil {
		return nil, false
	}
	copyVal := *c.featuredProject
	return &copyVal, true
}

// SetFeaturedProject 写入特色项目缓存。
func (c *SiteCache) SetFeaturedProject(value *dto.Project) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value == nil {
		c.featuredProject = nil
		return
	}
	copyVal := *value
	c.featuredProject = &copyVal
}

// Invalidate 清空站点信息缓存与导航缓存。
func (c *SiteCache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.siteInfo = nil
	c.navigation = nil
}

// InvalidatePublic 清空所有公开查询缓存（文章列表、项目列表、归档、特色文章/项目）。
//
// 在管理后台修改内容后调用，确保公开接口读取到最新数据。
func (c *SiteCache) InvalidatePublic() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.postList = make(map[string]*dto.PostPagination)
	c.projectList = make(map[string][]dto.Project)
	c.archive = nil
	c.archiveValid = false
	c.featuredPost = nil
	c.featuredProject = nil
}
