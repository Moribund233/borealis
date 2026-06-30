package service

import (
	"errors"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/pkg/slug"
	"gorm.io/gorm"
)

// AdminPostService 处理管理员文章管理业务逻辑。
type AdminPostService struct {
	postRepo *repository.PostRepository
	tagRepo  *repository.TagRepository
	cache    *SiteCache
}

// NewAdminPostService 创建 AdminPostService 实例。
func NewAdminPostService(postRepo *repository.PostRepository, tagRepo *repository.TagRepository, cache *SiteCache) *AdminPostService {
	if cache == nil {
		cache = NewSiteCache()
	}
	return &AdminPostService{
		postRepo: postRepo,
		tagRepo:  tagRepo,
		cache:    cache,
	}
}

// List 返回管理员文章列表。
func (s *AdminPostService) List(req dto.AdminPostListRequest) (*dto.AdminPostPagination, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	status := model.PostStatus("")
	if req.Status == string(model.PostStatusDraft) || req.Status == string(model.PostStatusPublished) {
		status = model.PostStatus(req.Status)
	}

	posts, total, err := s.postRepo.FindAllAdmin(repository.AdminListQuery{
		Search:   req.Search,
		Status:   status,
		Tag:      req.Tag,
		DateFrom: req.DateFrom,
		DateTo:   req.DateTo,
		Sort:     req.Sort,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminPostListItem, 0, len(posts))
	for _, p := range posts {
		items = append(items, toAdminPostListItem(&p))
	}

	return &dto.AdminPostPagination{
		List:  items,
		Total: total,
		Page:  page,
		Size:  pageSize,
	}, nil
}

// GetByID 按 ID 返回文章详情。
func (s *AdminPostService) GetByID(id string) (*dto.AdminPostDetail, error) {
	post, err := s.postRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return toAdminPostDetail(post), nil
}

func (s *AdminPostService) invalidatePublicCache() {
	if s.cache != nil {
		s.cache.InvalidatePublic()
	}
}

// Create 创建新文章。
func (s *AdminPostService) Create(req dto.CreatePostRequest) (*dto.AdminPostDetail, error) {
	tagIDs, err := s.validateTagIDs(req.TagIDs)
	if err != nil {
		return nil, err
	}

	postSlug := req.Slug
	if postSlug == "" {
		postSlug = slug.GenerateWithSuffix(req.Title, func(sl string) bool {
			exists, _ := s.postRepo.ExistsBySlug(sl)
			return exists
		})
	} else {
		exists, err := s.postRepo.ExistsBySlug(postSlug)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("slug already exists: %s", postSlug)
		}
	}

	post := &model.Post{
		Slug:       postSlug,
		Num:        req.Num,
		Title:      req.Title,
		Excerpt:    req.Excerpt,
		Content:    req.Content,
		Date:       dto.ToModelDate(req.Date),
		ReadTime:   req.ReadTime,
		Status:     model.PostStatus(req.Status),
		Featured:   req.Featured,
		Topped:     req.Topped,
		CoverURL:   req.CoverURL,
		CategoryID: req.CategoryID,
	}
	if post.Status == "" {
		post.Status = model.PostStatusDraft
	}
	if post.Status == model.PostStatusPublished && post.Date != nil {
		post.PublishedAt = post.Date
	}

	if err := s.postRepo.Create(post, tagIDs); err != nil {
		return nil, err
	}
	s.invalidatePublicCache()
	_ = s.postRepo.SyncFTSIndex(post.ID)

	return s.GetByID(post.ID)
}

// Update 更新文章。
func (s *AdminPostService) Update(id string, req dto.UpdatePostRequest) (*dto.AdminPostDetail, error) {
	post, err := s.postRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	if req.Slug != "" && req.Slug != post.Slug {
		exists, err := s.postRepo.ExistsBySlug(req.Slug)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("slug already exists: %s", req.Slug)
		}
		post.Slug = req.Slug
	}

	post.Num = req.Num
	post.Title = req.Title
	post.Excerpt = req.Excerpt
	post.Content = req.Content
	post.Date = dto.ToModelDate(req.Date)
	post.ReadTime = req.ReadTime
	post.Featured = req.Featured
	post.Topped = req.Topped
	post.CoverURL = req.CoverURL
	post.CategoryID = req.CategoryID

	// 若状态从非发布变为发布，同步 published_at
	oldStatus := post.Status
	post.Status = model.PostStatus(req.Status)
	if post.Status == "" {
		post.Status = model.PostStatusDraft
	}
	if oldStatus != model.PostStatusPublished && post.Status == model.PostStatusPublished {
		if post.Date != nil {
			post.PublishedAt = post.Date
		}
	}

	tagIDs, err := s.validateTagIDs(req.TagIDs)
	if err != nil {
		return nil, err
	}

	if err := s.postRepo.Update(post, tagIDs); err != nil {
		return nil, err
	}
	s.invalidatePublicCache()
	_ = s.postRepo.SyncFTSIndex(post.ID)

	return s.GetByID(post.ID)
}

// Delete 删除文章。
func (s *AdminPostService) Delete(id string) error {
	err := s.postRepo.Delete(id)
	if err == nil {
		s.invalidatePublicCache()
		_ = s.postRepo.DeleteFTSIndex(id)
	}
	return err
}

// Publish 发布文章。
func (s *AdminPostService) Publish(id string) error {
	err := s.postRepo.UpdateStatus(id, model.PostStatusPublished)
	if err == nil {
		s.invalidatePublicCache()
		_ = s.postRepo.SyncFTSIndex(id)
	}
	return err
}

// Unpublish 下线文章。
func (s *AdminPostService) Unpublish(id string) error {
	err := s.postRepo.UpdateStatus(id, model.PostStatusDraft)
	if err == nil {
		s.invalidatePublicCache()
	}
	return err
}

// Feature 设置 Featured 状态。
func (s *AdminPostService) Feature(id string, featured bool) error {
	err := s.postRepo.UpdateFeatured(id, featured)
	if err == nil {
		s.invalidatePublicCache()
	}
	return err
}

// Pin 设置置顶状态。
func (s *AdminPostService) Pin(id string, topped bool) error {
	err := s.postRepo.UpdateTopped(id, topped)
	if err == nil {
		s.invalidatePublicCache()
	}
	return err
}

func (s *AdminPostService) validateTagIDs(ids []string) ([]string, error) {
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

func toAdminPostListItem(post *model.Post) dto.AdminPostListItem {
	item := dto.AdminPostListItem{
		ID:        post.ID,
		Slug:      post.Slug,
		Num:       post.Num,
		Title:     post.Title,
		Excerpt:   post.Excerpt,
		Date:      dto.FormatDate(post.Date),
		ReadTime:  post.ReadTime,
		Status:    string(post.Status),
		Featured:  post.Featured,
		Topped:    post.Topped,
		Views:     post.Views,
		CoverURL:  post.CoverURL,
		CreatedAt: dto.FormatDate(&post.CreatedAt),
		UpdatedAt: dto.FormatDate(&post.UpdatedAt),
		Tags:      make([]dto.AdminPostTag, 0, len(post.Tags)),
	}
	for _, t := range post.Tags {
		item.Tags = append(item.Tags, dto.AdminPostTag{ID: t.ID, Label: t.Label})
	}
	return item
}

func toAdminPostDetail(post *model.Post) *dto.AdminPostDetail {
	return &dto.AdminPostDetail{
		AdminPostListItem: toAdminPostListItem(post),
		Content:           post.Content,
		CategoryID:        post.CategoryID,
	}
}
