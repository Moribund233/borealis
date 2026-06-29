package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/pkg/slug"
	"gorm.io/gorm"
)

// AdminProjectService 处理管理员项目管理业务逻辑。
type AdminProjectService struct {
	projectRepo *repository.ProjectRepository
	tagRepo     *repository.TagRepository
	cache       *SiteCache
}

// NewAdminProjectService 创建 AdminProjectService 实例。
// cache 为可选参数；未传入时使用独立的 SiteCache。
func NewAdminProjectService(projectRepo *repository.ProjectRepository, tagRepo *repository.TagRepository, cache ...*SiteCache) *AdminProjectService {
	c := NewSiteCache()
	if len(cache) > 0 && cache[0] != nil {
		c = cache[0]
	}
	return &AdminProjectService{
		projectRepo: projectRepo,
		tagRepo:     tagRepo,
		cache:       c,
	}
}

func (s *AdminProjectService) invalidatePublicCache() {
	if s.cache != nil {
		s.cache.InvalidatePublic()
	}
}

// List 返回管理员项目列表。
func (s *AdminProjectService) List(req dto.AdminProjectListRequest) (*dto.AdminProjectPagination, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	var featured *bool
	switch req.Featured {
	case "true":
		v := true
		featured = &v
	case "false":
		v := false
		featured = &v
	}

	projects, total, err := s.projectRepo.FindAllAdmin(repository.ProjectAdminListQuery{
		Search:   req.Search,
		Language: req.Language,
		Featured: featured,
		Tag:      req.Tag,
		Sort:     req.Sort,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminProjectListItem, 0, len(projects))
	for _, p := range projects {
		items = append(items, toAdminProjectListItem(&p))
	}

	return &dto.AdminProjectPagination{
		List:  items,
		Total: total,
		Page:  page,
		Size:  pageSize,
	}, nil
}

// GetByID 按 ID 返回项目详情。
func (s *AdminProjectService) GetByID(id string) (*dto.AdminProjectDetail, error) {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return toAdminProjectDetail(project), nil
}

// Create 创建新项目。
func (s *AdminProjectService) Create(req dto.CreateProjectRequest) (*dto.AdminProjectDetail, error) {
	tagIDs, err := s.validateTagIDs(req.TagIDs)
	if err != nil {
		return nil, err
	}

	projectSlug := req.Slug
	if projectSlug == "" {
		projectSlug = slug.GenerateWithSuffix(req.Name, func(sl string) bool {
			exists, _ := s.projectRepo.ExistsBySlug(sl)
			return exists
		})
	} else {
		exists, err := s.projectRepo.ExistsBySlug(projectSlug)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("slug already exists: %s", projectSlug)
		}
	}

	linksJSON, err := marshalProjectLinks(req.Links)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	project := &model.Project{
		Slug:         projectSlug,
		Name:         req.Name,
		Description:  req.Description,
		Stars:        req.Stars,
		Language:     req.Language,
		LangColor:    req.LangColor,
		Icon:         req.Icon,
		IconGradient: req.IconGradient,
		Featured:     req.Featured,
		UpdatedAt:    &now,
		Links:        linksJSON,
		CategoryID:   req.CategoryID,
	}

	if err := s.projectRepo.Create(project, tagIDs); err != nil {
		return nil, err
	}
	s.invalidatePublicCache()

	return s.GetByID(project.ID)
}

// Update 更新项目。
func (s *AdminProjectService) Update(id string, req dto.UpdateProjectRequest) (*dto.AdminProjectDetail, error) {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	if req.Slug != "" && req.Slug != project.Slug {
		exists, err := s.projectRepo.ExistsBySlug(req.Slug)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("slug already exists: %s", req.Slug)
		}
		project.Slug = req.Slug
	}

	linksJSON, err := marshalProjectLinks(req.Links)
	if err != nil {
		return nil, err
	}

	project.Name = req.Name
	project.Description = req.Description
	project.Stars = req.Stars
	project.Language = req.Language
	project.LangColor = req.LangColor
	project.Icon = req.Icon
	project.IconGradient = req.IconGradient
	project.Featured = req.Featured
	project.Links = linksJSON
	project.CategoryID = req.CategoryID

	now := time.Now()
	project.UpdatedAt = &now

	tagIDs, err := s.validateTagIDs(req.TagIDs)
	if err != nil {
		return nil, err
	}

	if err := s.projectRepo.Update(project, tagIDs); err != nil {
		return nil, err
	}
	s.invalidatePublicCache()

	return s.GetByID(project.ID)
}

// Delete 删除项目。
func (s *AdminProjectService) Delete(id string) error {
	err := s.projectRepo.Delete(id)
	if err == nil {
		s.invalidatePublicCache()
	}
	return err
}

// Feature 设置项目 Featured 状态。
func (s *AdminProjectService) Feature(id string, featured bool) error {
	err := s.projectRepo.UpdateFeatured(id, featured)
	if err == nil {
		s.invalidatePublicCache()
	}
	return err
}

func (s *AdminProjectService) validateTagIDs(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	allTags, err := s.tagRepo.FindAll()
	if err != nil {
		return nil, err
	}
	valid := make(map[string]bool)
	for _, t := range allTags {
		valid[t.ID] = true
	}
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		if valid[id] {
			result = append(result, id)
		}
	}
	return result, nil
}

func marshalProjectLinks(links []dto.AdminProjectLink) (string, error) {
	if len(links) == 0 {
		return "", nil
	}
	b, err := json.Marshal(links)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func toAdminProjectListItem(project *model.Project) dto.AdminProjectListItem {
	item := dto.AdminProjectListItem{
		ID:           project.ID,
		Slug:         project.Slug,
		Name:         project.Name,
		Description:  project.Description,
		Stars:        project.Stars,
		Language:     project.Language,
		LangColor:    project.LangColor,
		Icon:         project.Icon,
		IconGradient: project.IconGradient,
		Featured:     project.Featured,
		UpdatedAt:    dto.FormatDate(project.UpdatedAt),
		Tags:         make([]dto.AdminProjectTag, 0, len(project.Tags)),
		Links:        unmarshalProjectLinks(project.Links),
	}
	for _, t := range project.Tags {
		item.Tags = append(item.Tags, dto.AdminProjectTag{ID: t.ID, Label: t.Label})
	}
	return item
}

func toAdminProjectDetail(project *model.Project) *dto.AdminProjectDetail {
	return &dto.AdminProjectDetail{
		AdminProjectListItem: toAdminProjectListItem(project),
		CategoryID:           project.CategoryID,
	}
}

func unmarshalProjectLinks(linksJSON string) []dto.AdminProjectLink {
	if linksJSON == "" {
		return []dto.AdminProjectLink{}
	}
	var links []dto.AdminProjectLink
	_ = json.Unmarshal([]byte(linksJSON), &links)
	return links
}
