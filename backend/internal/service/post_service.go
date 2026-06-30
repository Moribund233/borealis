package service

import (
	"errors"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// PostService 文章业务逻辑。
type PostService struct {
	postRepo *repository.PostRepository
	cache    *SiteCache
}

// NewPostService 创建 PostService 实例。
func NewPostService(postRepo *repository.PostRepository, cache *SiteCache) *PostService {
	if cache == nil {
		cache = NewSiteCache()
	}
	return &PostService{postRepo: postRepo, cache: cache}
}

func postListCacheKey(tag, sort string, page, pageSize int) string {
	return fmt.Sprintf("tag=%s&sort=%s&page=%d&size=%d", tag, sort, page, pageSize)
}

// ListPosts 返回文章列表，优先从缓存读取。
func (s *PostService) ListPosts(tag, sort string, page, pageSize int) (*dto.PostPagination, error) {
	if sort == "" {
		sort = "latest"
	}
	pageQuery := dto.PaginationQuery{Page: page, PageSize: pageSize}
	pageQuery.Normalize()

	cacheKey := postListCacheKey(tag, sort, pageQuery.Page, pageQuery.PageSize)
	if cached, ok := s.cache.GetPostList(cacheKey); ok {
		return cached, nil
	}

	posts, total, err := s.postRepo.FindAll(tag, model.PostStatusPublished, sort, pageQuery.Page, pageQuery.PageSize)
	if err != nil {
		return nil, err
	}

	items := make([]dto.PostListItem, 0, len(posts))
	for _, p := range posts {
		items = append(items, toPostListItem(&p))
	}

	result := &dto.PostPagination{
		List:  items,
		Total: total,
		Page:  pageQuery.Page,
		Size:  pageQuery.PageSize,
	}
	s.cache.SetPostList(cacheKey, result)
	return result, nil
}

// GetPost 返回文章详情，并递增阅读量。
func (s *PostService) GetPost(slug string) (*dto.PostDetail, error) {
	post, err := s.postRepo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	_ = s.postRepo.IncrementViews(post.ID)
	return &dto.PostDetail{
		PostListItem: toPostListItem(post),
		Content:      post.Content,
	}, nil
}

// GetFeaturedPost 返回特色文章，优先从缓存读取。
func (s *PostService) GetFeaturedPost() (*dto.PostListItem, error) {
	if cached, ok := s.cache.GetFeaturedPost(); ok {
		return cached, nil
	}

	post, err := s.postRepo.FindFeatured()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	item := toPostListItem(post)
	s.cache.SetFeaturedPost(&item)
	return &item, nil
}

// GetRelatedPosts 返回相关文章。
func (s *PostService) GetRelatedPosts(slug string, limit int) ([]dto.PostListItem, error) {
	post, err := s.postRepo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []dto.PostListItem{}, nil
		}
		return nil, err
	}
	if limit <= 0 {
		limit = 4
	}

	related, err := s.postRepo.FindRelated(post.ID, limit)
	if err != nil {
		return nil, err
	}

	items := make([]dto.PostListItem, 0, len(related))
	for _, p := range related {
		items = append(items, toPostListItem(&p))
	}
	return items, nil
}

// GetPrevNext 返回文章的上一篇和下一篇。
func (s *PostService) GetPrevNext(slug string) (*dto.PostNavigation, error) {
	post, err := s.postRepo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &dto.PostNavigation{}, nil
		}
		return nil, err
	}

	prev, next, err := s.postRepo.FindPrevNext(post.ID, post.PublishedAt)
	if err != nil {
		return nil, err
	}

	result := &dto.PostNavigation{Prev: nil, Next: nil}
	if prev.ID != "" {
		result.Prev = &dto.PrevNextPost{Slug: prev.Slug, Title: prev.Title}
	}
	if next.ID != "" {
		result.Next = &dto.PrevNextPost{Slug: next.Slug, Title: next.Title}
	}
	return result, nil
}

func toPostListItem(post *model.Post) dto.PostListItem {
	return dto.PostListItem{
		ID:        post.ID,
		Slug:      post.Slug,
		Num:       post.Num,
		Title:     post.Title,
		Excerpt:   post.Excerpt,
		Date:      dto.FormatDate(post.Date),
		ReadTime:  post.ReadTime,
		Published: post.Status == model.PostStatusPublished,
		Views:     post.Views,
		Tags:      toTagDTOs(post.Tags),
	}
}
