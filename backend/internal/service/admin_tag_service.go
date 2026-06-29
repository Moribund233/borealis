package service

import (
	"errors"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// AdminTagService 处理管理员标签管理业务逻辑。
type AdminTagService struct {
	tagRepo *repository.TagRepository
	cache   *SiteCache
}

// NewAdminTagService 创建 AdminTagService 实例。
// cache 为可选参数；未传入时使用独立的 SiteCache。
func NewAdminTagService(tagRepo *repository.TagRepository, cache ...*SiteCache) *AdminTagService {
	c := NewSiteCache()
	if len(cache) > 0 && cache[0] != nil {
		c = cache[0]
	}
	return &AdminTagService{tagRepo: tagRepo, cache: c}
}

func (s *AdminTagService) invalidatePublicCache() {
	if s.cache != nil {
		s.cache.InvalidatePublic()
	}
}

// List 返回管理员标签列表。
func (s *AdminTagService) List(req dto.AdminTagListRequest) (*dto.AdminTagPagination, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	tags, total, err := s.tagRepo.FindAllAdmin(repository.TagAdminListQuery{
		Search:   req.Search,
		Sort:     req.Sort,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminTagListItem, 0, len(tags))
	for _, t := range tags {
		items = append(items, toAdminTagListItem(&t))
	}

	return &dto.AdminTagPagination{
		List:  items,
		Total: total,
		Page:  page,
		Size:  pageSize,
	}, nil
}

// GetByID 按 ID 返回标签详情（含引用统计）。
func (s *AdminTagService) GetByID(id string) (*dto.AdminTagDetail, error) {
	tag, err := s.tagRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	postCount, projectCount, err := s.tagRepo.CountRefs(id)
	if err != nil {
		return nil, err
	}

	return &dto.AdminTagDetail{
		AdminTagListItem: toAdminTagListItem(tag),
		PostCount:        postCount,
		ProjectCount:     projectCount,
	}, nil
}

// Create 创建新标签。
func (s *AdminTagService) Create(req dto.CreateTagRequest) (*dto.AdminTagDetail, error) {
	exists, err := s.tagRepo.ExistsByLabel(req.Label)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("tag label already exists: %s", req.Label)
	}

	tag := &model.Tag{
		Label:     req.Label,
		ClassName: req.ClassName,
		Color:     req.Color,
	}
	if err := s.tagRepo.Create(tag); err != nil {
		return nil, err
	}
	s.invalidatePublicCache()

	return s.GetByID(tag.ID)
}

// Update 更新标签。
func (s *AdminTagService) Update(id string, req dto.UpdateTagRequest) (*dto.AdminTagDetail, error) {
	tag, err := s.tagRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	if req.Label != tag.Label {
		exists, err := s.tagRepo.ExistsByLabelExceptID(req.Label, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("tag label already exists: %s", req.Label)
		}
	}

	tag.Label = req.Label
	tag.ClassName = req.ClassName
	tag.Color = req.Color

	if err := s.tagRepo.Update(tag); err != nil {
		return nil, err
	}
	s.invalidatePublicCache()

	return s.GetByID(tag.ID)
}

// Delete 删除标签。
func (s *AdminTagService) Delete(id string) error {
	postCount, projectCount, err := s.tagRepo.CountRefs(id)
	if err != nil {
		return err
	}
	if postCount > 0 || projectCount > 0 {
		return fmt.Errorf("tag is referenced by %d post(s) and %d project(s)", postCount, projectCount)
	}
	if err := s.tagRepo.Delete(id); err != nil {
		return err
	}
	s.invalidatePublicCache()
	return nil
}

func toAdminTagListItem(tag *model.Tag) dto.AdminTagListItem {
	return dto.AdminTagListItem{
		ID:        tag.ID,
		Label:     tag.Label,
		ClassName: tag.ClassName,
		Color:     tag.Color,
	}
}
