package service

import (
	"errors"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// ProjectService 项目业务逻辑。
type ProjectService struct {
	projectRepo *repository.ProjectRepository
	cache       *SiteCache
}

// NewProjectService 绑定依赖并返回 ProjectService 实例，自身不发起 IO。
//
// cache 传 nil 时会自建独立 SiteCache，与后台服务持有的缓存不是同一个实例，
// 后台改动不会失效到它；常规装配应显式传入共享缓存。
func NewProjectService(projectRepo *repository.ProjectRepository, cache *SiteCache) *ProjectService {
	if cache == nil {
		cache = NewSiteCache()
	}
	return &ProjectService{projectRepo: projectRepo, cache: cache}
}

// ListProjects 返回一页项目列表，language 为空表示不筛选。
//
// 排序固定为 stars 倒序。缓存键同时包含 language、page 与 pageSize：漏掉分页
// 参数会让第 2 页拿到第 1 页的数据。分页归一化规则与其它列表一致（page<=0 视为
// 1，pageSize 非正数或超过 100 都回到 10）。
func (s *ProjectService) ListProjects(language string, page, pageSize int) (*dto.ProjectPagination, error) {
	normalized := normalizeProjectPage(page, pageSize)

	key := projectListCacheKey(language, normalized.Page, normalized.PageSize)
	if cached, ok := s.cache.GetProjectList(key); ok {
		return cached, nil
	}

	projects, total, err := s.projectRepo.FindPage(language, normalized.Page, normalized.PageSize)
	if err != nil {
		return nil, err
	}

	items := make([]dto.Project, 0, len(projects))
	for _, p := range projects {
		items = append(items, toProjectDTO(&p))
	}

	result := &dto.ProjectPagination{
		List:  items,
		Total: total,
		Page:  normalized.Page,
		Size:  normalized.PageSize,
	}
	s.cache.SetProjectList(key, result)

	return result, nil
}

// GetProject 按 slug 返回项目详情；不存在时返回 (nil, nil)。
//
// 项目没有草稿态（创建即前台可见），因此这里不需要像文章那样校验发布状态。
func (s *ProjectService) GetProject(slug string) (*dto.Project, error) {
	project, err := s.projectRepo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	result := toProjectDTO(project)
	return &result, nil
}

// GetFeaturedProject 返回当前被标记为特色的项目；没有时返回 (nil, nil)。
//
// 缓存命中时直接返回内部副本指针，调用方不要就地修改返回值。缓存无过期时间，
// 只有后台改动触发失效才会重新查库。
func (s *ProjectService) GetFeaturedProject() (*dto.Project, error) {
	if cached, ok := s.cache.GetFeaturedProject(); ok {
		return cached, nil
	}

	project, err := s.projectRepo.FindFeatured()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	result := toProjectDTO(project)
	s.cache.SetFeaturedProject(&result)
	return &result, nil
}

type normalizedPage struct {
	Page     int
	PageSize int
}

func normalizeProjectPage(page, pageSize int) normalizedPage {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}
	return normalizedPage{Page: page, PageSize: pageSize}
}

func projectListCacheKey(language string, page, pageSize int) string {
	return fmt.Sprintf("language=%s&page=%d&size=%d", language, page, pageSize)
}
