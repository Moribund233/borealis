package service

import (
	"errors"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// ProjectService 项目业务逻辑。
type ProjectService struct {
	projectRepo *repository.ProjectRepository
	cache       *SiteCache
}

// NewProjectService 创建 ProjectService 实例。
func NewProjectService(projectRepo *repository.ProjectRepository, cache *SiteCache) *ProjectService {
	if cache == nil {
		cache = NewSiteCache()
	}
	return &ProjectService{projectRepo: projectRepo, cache: cache}
}

// ListProjects 返回项目列表，支持按语言筛选，优先从缓存读取。
func (s *ProjectService) ListProjects(language string) ([]dto.Project, error) {
	if cached, ok := s.cache.GetProjectList(language); ok {
		return cached, nil
	}

	projects, err := s.projectRepo.FindAll(language, "")
	if err != nil {
		return nil, err
	}

	items := make([]dto.Project, 0, len(projects))
	for _, p := range projects {
		items = append(items, toProjectDTO(&p))
	}
	s.cache.SetProjectList(language, items)
	return items, nil
}

// GetFeaturedProject 返回特色项目，优先从缓存读取。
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
