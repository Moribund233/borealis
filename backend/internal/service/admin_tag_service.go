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

// NewAdminTagService 绑定依赖并返回 AdminTagService 实例，自身不发起 IO。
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

// List 返回管理员标签列表，支持搜索与排序。
//
// 搜索同时匹配 label 与 class_name；分页归一化规则与文章、项目列表一致。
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

// GetByID 按 ID 返回标签详情，附带引用它的文章数与项目数。
//
// 标签不存在时返回 (nil, nil)，由 handler 翻译成 404；两个计数各查一次
// CountRefs，明细字段与列表项共用同一套映射。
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

// Create 新建标签，label 重复时返回业务错误。
//
// ClassName 与 Color 原样落库、不做校验：ClassName 决定公开侧归档圆点的颜色映射
// （见 archive_service 的 pickDotColor），留空会落到默认色。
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

// Update 全量覆盖标签的 label、class_name 与 color，标签不存在时返回 (nil, nil)。
//
// 改名时排除自身做唯一性检查；改 label 会让已发布文章上的标签显示跟着变，
// 因为文章关联的是标签 ID 而非文本。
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

// Delete 删除未被任何文章或项目引用的标签。
//
// 先统计引用数，仍有引用时返回业务错误并说明条数，不会级联清理关联行——
// 这正是规避外键未启用、关联行会变成孤儿的手段。id 不存在时仓库层返回 nil，
// 这里同样返回成功。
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
