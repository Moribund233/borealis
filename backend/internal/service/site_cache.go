package service

import (
	"sync"
	"time"

	"github.com/molder/borealis/internal/dto"
)

// defaultCacheTTL 是公开缓存条目的默认存活时间。
//
// 后台写操作仍然会显式失效缓存，TTL 是兜底：进程内缓存看不到别的实例的改动，
// 也看不到绕过服务层直接改库的变更，没有过期时间就只能重启才恢复。
const defaultCacheTTL = 5 * time.Minute

// SiteCache 为站点信息、导航与公开查询提供进程内缓存，减少重复数据库访问。
//
// 每条记录在写入时打上时间戳，读取时超过 TTL 即视为未命中，调用方回源查库。
// 后台改动内容仍会显式失效（Invalidate 清站点信息与导航，InvalidatePublic 清
// 全部公开查询），因此正常情况下不会读到过期值；TTL 覆盖的是那两种显式失效
// 管不到的情况（多实例各有一份缓存、有人绕过服务层直接改库）。
//
// ttl <= 0 表示永不过期，用于"宁可手工失效也不要缓存抖动"的场景。
// 所有条目都存在进程内存里，多实例部署时各实例各有一份，互不感知。
// Get/Set 对结构体做浅拷贝、对切片做逐元素拷贝，但切片元素内部的指针与 map
// 仍与原值共享，调用方不应在取到后修改嵌套对象。
type SiteCache struct {
	mu           sync.RWMutex
	ttl          time.Duration
	now          func() time.Time
	siteInfo     *dto.SiteInfo
	siteInfoAt   time.Time
	navigation   map[string][]dto.NavItem
	navAt        time.Time
	postList     map[string]*dto.PostPagination
	postListAt   map[string]time.Time
	projectList  map[string]*dto.ProjectPagination
	projListAt   map[string]time.Time
	archive      []dto.ArchiveYear
	archiveValid bool
	archiveAt    time.Time
	featuredPost *dto.PostListItem
	featPostAt   time.Time
	featProj     *dto.Project
	featProjAt   time.Time
}

// NewSiteCache 返回使用默认 TTL 的缓存实例，自身不发起 IO。
func NewSiteCache() *SiteCache {
	return NewSiteCacheWithTTL(defaultCacheTTL)
}

// NewSiteCacheWithTTL 返回指定 TTL 的缓存实例；ttl <= 0 表示永不过期。
func NewSiteCacheWithTTL(ttl time.Duration) *SiteCache {
	return &SiteCache{
		ttl:         ttl,
		now:         time.Now,
		postList:    make(map[string]*dto.PostPagination),
		postListAt:  make(map[string]time.Time),
		projectList: make(map[string]*dto.ProjectPagination),
		projListAt:  make(map[string]time.Time),
	}
}

// fresh 判断写入时间为 writtenAt 的条目是否仍在 TTL 内。
//
// 调用方必须已持有 c.mu（读锁即可）。零值与过期 TTL 都返回 true。
func (c *SiteCache) fresh(writtenAt time.Time) bool {
	if c.ttl <= 0 {
		return true
	}
	return c.now().Sub(writtenAt) < c.ttl
}

// GetSiteInfo 返回站点信息缓存副本；未缓存或已过期时 ok 为 false，调用方需回源查库。
//
// 返回的是浅拷贝指针，嵌套的切片与 map 仍与缓存共享，不要就地修改。
func (c *SiteCache) GetSiteInfo() (*dto.SiteInfo, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.siteInfo == nil || !c.fresh(c.siteInfoAt) {
		return nil, false
	}
	info := *c.siteInfo
	return &info, true
}

// SetSiteInfo 写入站点信息；传 nil 相当于清除该条目。
//
// 写入的是浅拷贝，入参在调用后被修改不会影响缓存里的值（嵌套部分除外）。
func (c *SiteCache) SetSiteInfo(info *dto.SiteInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if info == nil {
		c.siteInfo = nil
		c.siteInfoAt = time.Time{}
		return
	}
	copyInfo := *info
	c.siteInfo = &copyInfo
	c.siteInfoAt = c.now()
}

// GetNavigation 从缓存读取导航分组；未写入、已清除或已过期时 ok 为 false。
//
// 返回值是深拷贝（外层 map 与每个分组内的切片都复制过），调用方可以自由修改
// 而不影响缓存。
func (c *SiteCache) GetNavigation() (map[string][]dto.NavItem, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.navigation == nil || !c.fresh(c.navAt) {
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

// SetNavigation 写入导航缓存；传 nil 表示清除该条目，下次读取返回 ok=false。
//
// 写入时会深拷贝一份，调用方之后修改自己手里的 map 不会影响缓存内容。本方法不
// 负责校验导航内容是否合法，空 map 也会被当成有效值存进去（读取侧会返回 ok=true
// 与空 map）。
func (c *SiteCache) SetNavigation(navigation map[string][]dto.NavItem) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if navigation == nil {
		c.navigation = nil
		c.navAt = time.Time{}
		return
	}
	copyNav := make(map[string][]dto.NavItem, len(navigation))
	for k, v := range navigation {
		items := make([]dto.NavItem, len(v))
		copy(items, v)
		copyNav[k] = items
	}
	c.navigation = copyNav
	c.navAt = c.now()
}

// GetPostList 按缓存键返回文章列表页；未命中或已过期时 ok 为 false。
//
// 键由 tag、sort、page、size 拼成（见 postListCacheKey），任一参数不同即为不同条目，
// 因此同一筛选条件下的翻页会各占一份内存，也各自独立计时。
func (c *SiteCache) GetPostList(key string) (*dto.PostPagination, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.postList[key]
	if !ok || val == nil {
		return nil, false
	}
	writtenAt, ok := c.postListAt[key]
	if !ok || !c.fresh(writtenAt) {
		return nil, false
	}
	copyVal := *val
	return &copyVal, true
}

// SetPostList 写入文章列表页；传 nil 表示删除该键（下一次读取返回 ok=false）。
//
// 只拷贝 dto.PostPagination 这一层结构体，里面的 List 切片仍是同一个底层数组，
// 调用方若还要改动切片内容必须自己先复制。键由调用方负责拼、本方法不校验。
func (c *SiteCache) SetPostList(key string, value *dto.PostPagination) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value == nil {
		delete(c.postList, key)
		delete(c.postListAt, key)
		return
	}
	copyVal := *value
	c.postList[key] = &copyVal
	c.postListAt[key] = c.now()
}

// GetProjectList 按缓存键返回项目列表页；未命中或已过期时 ok 为 false。
//
// 键由 language、page、size 拼成（见 projectListCacheKey），与文章列表同理：
// 任一参数不同即为不同条目。整份分页结构（含 Total）一起缓存，避免命中缓存时
// 为了拿总数再回源查一次 COUNT。
func (c *SiteCache) GetProjectList(key string) (*dto.ProjectPagination, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.projectList[key]
	if !ok || val == nil {
		return nil, false
	}
	writtenAt, ok := c.projListAt[key]
	if !ok || !c.fresh(writtenAt) {
		return nil, false
	}
	copyVal := *val
	return &copyVal, true
}

// SetProjectList 写入项目列表页；传 nil 表示删除该键。
//
// 与 SetPostList 一样只拷贝分页结构体这一层，List 切片仍与缓存共享底层数组。
func (c *SiteCache) SetProjectList(key string, value *dto.ProjectPagination) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value == nil {
		delete(c.projectList, key)
		delete(c.projListAt, key)
		return
	}
	copyVal := *value
	c.projectList[key] = &copyVal
	c.projListAt[key] = c.now()
}

// GetArchive 返回归档缓存；用 archiveValid 区分"空归档已缓存"与"从未缓存"。
//
// 因此归档结果为空时也会命中缓存（返回空切片与 true），不会每次请求都回源查库；
// 但超过 TTL 后同样视为未命中。
func (c *SiteCache) GetArchive() ([]dto.ArchiveYear, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if !c.archiveValid || !c.fresh(c.archiveAt) {
		return nil, false
	}
	copyVal := make([]dto.ArchiveYear, len(c.archive))
	copy(copyVal, c.archive)
	return copyVal, true
}

// SetArchive 写入归档缓存；传 nil 表示清除并标记为未缓存（不是"空归档"）。
func (c *SiteCache) SetArchive(value []dto.ArchiveYear) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value == nil {
		c.archive = nil
		c.archiveValid = false
		c.archiveAt = time.Time{}
		return
	}
	copyVal := make([]dto.ArchiveYear, len(value))
	copy(copyVal, value)
	c.archive = copyVal
	c.archiveValid = true
	c.archiveAt = c.now()
}

// GetFeaturedPost 返回特色文章缓存；从未写入、已清除或已过期时 ok 为 false。
//
// 返回的是缓存内部副本，调用方不得就地修改。
func (c *SiteCache) GetFeaturedPost() (*dto.PostListItem, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.featuredPost == nil || !c.fresh(c.featPostAt) {
		return nil, false
	}
	copyVal := *c.featuredPost
	return &copyVal, true
}

// SetFeaturedPost 写入特色文章；传 nil 表示清除（"没有特色文章"也会被缓存为有效空值）。
func (c *SiteCache) SetFeaturedPost(value *dto.PostListItem) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value == nil {
		c.featuredPost = nil
		c.featPostAt = time.Time{}
		return
	}
	copyVal := *value
	c.featuredPost = &copyVal
	c.featPostAt = c.now()
}

// GetFeaturedProject 从缓存读取特色项目；未命中、已清除或已过期时返回 (nil, false)。
//
// 返回的是结构体副本的指针，改它不会影响缓存。（dto.Project 内部若含切片/指针字段，
// 那部分仍是共享的。）
func (c *SiteCache) GetFeaturedProject() (*dto.Project, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.featProj == nil || !c.fresh(c.featProjAt) {
		return nil, false
	}
	copyVal := *c.featProj
	return &copyVal, true
}

// SetFeaturedProject 写入特色项目缓存；传 nil 表示清除条目。
//
// "没有特色项目"这个结果同样要写入缓存（由调用方写入一个有效空值或干脆不写），
// 本方法只管存取，不区分"还在查"与"确实没有"——这层语义由 GetFeaturedProject 的
// ok 返回值承担。
func (c *SiteCache) SetFeaturedProject(value *dto.Project) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value == nil {
		c.featProj = nil
		c.featProjAt = time.Time{}
		return
	}
	copyVal := *value
	c.featProj = &copyVal
	c.featProjAt = c.now()
}

// Invalidate 清空站点信息缓存与导航缓存。
func (c *SiteCache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.siteInfo = nil
	c.siteInfoAt = time.Time{}
	c.navigation = nil
	c.navAt = time.Time{}
}

// InvalidatePublic 清空所有公开查询缓存（文章列表、项目列表、归档、特色文章/项目）。
//
// 在管理后台修改内容后调用，确保公开接口读取到最新数据。
func (c *SiteCache) InvalidatePublic() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.postList = make(map[string]*dto.PostPagination)
	c.postListAt = make(map[string]time.Time)
	c.projectList = make(map[string]*dto.ProjectPagination)
	c.projListAt = make(map[string]time.Time)
	c.archive = nil
	c.archiveValid = false
	c.archiveAt = time.Time{}
	c.featuredPost = nil
	c.featPostAt = time.Time{}
	c.featProj = nil
	c.featProjAt = time.Time{}
}
