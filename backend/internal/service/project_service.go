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
}

// NewProjectService 创建 ProjectService 实例。
func NewProjectService(projectRepo *repository.ProjectRepository) *ProjectService {
	return &ProjectService{projectRepo: projectRepo}
}

// ListProjects 返回项目列表，支持按语言筛选。
func (s *ProjectService) ListProjects(language string) ([]dto.Project, error) {
	projects, err := s.projectRepo.FindAll(language, "")
	if err != nil {
		return nil, err
	}

	items := make([]dto.Project, 0, len(projects))
	for _, p := range projects {
		items = append(items, toProjectDTO(&p))
	}
	return items, nil
}

// GetFeaturedProject 返回特色项目。
func (s *ProjectService) GetFeaturedProject() (*dto.Project, error) {
	project, err := s.projectRepo.FindFeatured()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	result := toProjectDTO(project)
	return &result, nil
}
