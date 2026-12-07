package service

import (
	"errors"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// AdminCategoryService 处理管理员分类管理业务逻辑。
//
// 分类原先只有只读仓库，后台无法新建分类，新站点只能靠 seed 或直接改库。
// 这里补齐写路径，并沿用标签管理的约定：label 唯一、分页归一化一致、
// 删除前检查引用。
type AdminCategoryService struct {
	categoryRepo *repository.CategoryRepository
	cache        *SiteCache
}

// NewAdminCategoryService 绑定依赖并返回实例，自身不发起 IO。
// cache 为可选参数；未传入时使用独立的 SiteCache。
func NewAdminCategoryService(categoryRepo *repository.CategoryRepository, cache ...*SiteCache) *AdminCategoryService {
	c := NewSiteCache()
	if len(cache) > 0 && cache[0] != nil {
		c = cache[0]
	}
	return &AdminCategoryService{categoryRepo: categoryRepo, cache: c}
}

func (s *AdminCategoryService) invalidatePublicCache() {
	if s.cache != nil {
		s.cache.InvalidatePublic()
	}
}

// List 返回管理员分类列表，支持搜索与排序。
//
// 分页归一化规则与文章、项目、标签完全一致：page<=0 视为 1，page_size
// 非正数或超过 100 都回到默认 10（是重置而不是钳制）。
func (s *AdminCategoryService) List(req dto.AdminCategoryListRequest) (*dto.AdminCategoryPagination, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	categories, total, err := s.categoryRepo.FindAllAdmin(repository.CategoryAdminListQuery{
		Search:   req.Search,
		Sort:     req.Sort,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminCategoryListItem, 0, len(categories))
	for _, c := range categories {
		items = append(items, toAdminCategoryListItem(&c))
	}

	return &dto.AdminCategoryPagination{
		List:  items,
		Total: total,
		Page:  page,
		Size:  pageSize,
	}, nil
}

// GetByID 按 ID 返回分类详情，附带实时文章数。
//
// 分类不存在时返回 (nil, nil)，由 handler 翻译成 404；这样调用方能把
// "不存在"与"存在但没有文章"（PostCount 为 0）区分开。
func (s *AdminCategoryService) GetByID(id string) (*dto.AdminCategoryDetail, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	postCount, err := s.categoryRepo.CountPosts(id)
	if err != nil {
		return nil, err
	}

	return &dto.AdminCategoryDetail{
		AdminCategoryListItem: toAdminCategoryListItem(category),
		PostCount:             postCount,
	}, nil
}

// Create 新建分类，label 重复时返回业务错误。
//
// Color 与 IsNew 原样落库、不做校验：Color 是前台侧边栏的直接展示值，
// 留空会落到默认色。
func (s *AdminCategoryService) Create(req dto.CreateCategoryRequest) (*dto.AdminCategoryDetail, error) {
	exists, err := s.categoryRepo.ExistsByLabel(req.Label)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("category label already exists: %s", req.Label)
	}

	category := &model.Category{
		Label: req.Label,
		Color: req.Color,
		IsNew: req.IsNew,
	}
	created, err := s.categoryRepo.Create(category)
	if err != nil {
		return nil, err
	}
	s.invalidatePublicCache()

	return s.GetByID(created.ID)
}

// Update 全量覆盖分类的 label、color 与 is_new，分类不存在时返回 (nil, nil)。
//
// 改名时排除自身做唯一性检查；改 label 只影响前台展示文案，不影响文章关联
// （文章挂的是分类 ID）。
func (s *AdminCategoryService) Update(id string, req dto.UpdateCategoryRequest) (*dto.AdminCategoryDetail, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	if req.Label != category.Label {
		exists, err := s.categoryRepo.ExistsByLabelExceptID(req.Label, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("category label already exists: %s", req.Label)
		}
	}

	category.Label = req.Label
	category.Color = req.Color
	category.IsNew = req.IsNew

	if err := s.categoryRepo.Update(category); err != nil {
		return nil, err
	}
	s.invalidatePublicCache()

	return s.GetByID(category.ID)
}

// Delete 删除仍未被任何文章引用的分类。
//
// 先统计引用数，仍有文章挂在该分类下时返回业务错误并说明条数：SQLite 默认
// 不启用外键，直接删会让文章的 category_id 变成悬空引用，前台按分类筛选
// 就指向了一个不存在的分类。id 不存在时与标签一致，幂等成功。
func (s *AdminCategoryService) Delete(id string) error {
	postCount, err := s.categoryRepo.CountPosts(id)
	if err != nil {
		return err
	}
	if postCount > 0 {
		return fmt.Errorf("category is referenced by %d post(s)", postCount)
	}
	if err := s.categoryRepo.Delete(id); err != nil {
		return err
	}
	s.invalidatePublicCache()
	return nil
}

func toAdminCategoryListItem(category *model.Category) dto.AdminCategoryListItem {
	return dto.AdminCategoryListItem{
		ID:    category.ID,
		Label: category.Label,
		Color: category.Color,
		Count: category.Count,
		IsNew: category.IsNew,
	}
}
