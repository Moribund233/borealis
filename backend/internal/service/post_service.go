package service

import (
	"errors"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// PostService 提供公开侧的文章读取业务逻辑。
//
// 列表、特色文章与归档走 SiteCache 缓存，后台改动内容后由 AdminXxxService 负责失效；
// 详情与相关文章不缓存。文章不存在时统一返回 (nil, nil) 而非 ErrRecordNotFound，
// 由 handler 层翻译成 404，因此调用方判断"没找到"要看返回值是否为 nil。
type PostService struct {
	postRepo *repository.PostRepository
	cache    *SiteCache
}

// NewPostService 绑定依赖并返回 PostService 实例，自身不发起 IO。
//
// cache 传 nil 时会自建独立 SiteCache，与后台服务持有的缓存不是同一个实例，
// 后台改动不会失效到它；常规装配应显式传入共享缓存。
func NewPostService(postRepo *repository.PostRepository, cache *SiteCache) *PostService {
	if cache == nil {
		cache = NewSiteCache()
	}
	return &PostService{postRepo: postRepo, cache: cache}
}

func postListCacheKey(category, tag, sort string, page, pageSize int) string {
	return fmt.Sprintf("category=%s&tag=%s&sort=%s&page=%d&size=%d", category, tag, sort, page, pageSize)
}

// findPublishedBySlug 按 slug 取文章，但只接受已发布状态。
//
// 公开侧的所有"按 slug 定位文章"的路径都必须走这里：repository.FindBySlug 不筛
// 状态，一旦漏了判断就会把草稿泄漏给匿名访问者。草稿与不存在的 slug 一律返回
// (nil, nil)，调用方不需要、也不应该区分这两者——区分开就等于给出了草稿存在性的
// 探测通道。数据库错误按原样返回。
func (s *PostService) findPublishedBySlug(slug string) (*model.Post, error) {
	post, err := s.postRepo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if post.Status != model.PostStatusPublished {
		return nil, nil
	}
	return post, nil
}

// ListPosts 返回已发布文章的分页列表，优先命中缓存。
//
// 只返回已发布文章，草稿不会出现。category 与 tag 都按名称精确匹配（前台拿到的
// 就是分类/标签的 label），为空表示不按该维度筛选，两者同时给出时取交集。
// sort 为空时按 "latest"，其余取值交给 repository 决定（未知值回落为
// published_at 倒序）。page/pageSize 会先经 Normalize 归一化，所以返回的
// Page/Size 可能与入参不同；缓存键由归一化后的全部筛选条件拼接而成——少拼一个
// 维度，换分类或换标签时就会拿到上一个筛选条件的结果。
// 返回的 Total 是筛选后、分页前的总条数。
func (s *PostService) ListPosts(category, tag, sort string, page, pageSize int) (*dto.PostPagination, error) {
	if sort == "" {
		sort = "latest"
	}
	pageQuery := dto.PaginationQuery{Page: page, PageSize: pageSize}
	pageQuery.Normalize()

	cacheKey := postListCacheKey(category, tag, sort, pageQuery.Page, pageQuery.PageSize)
	if cached, ok := s.cache.GetPostList(cacheKey); ok {
		return cached, nil
	}

	posts, total, err := s.postRepo.FindAll(category, tag, model.PostStatusPublished, sort, pageQuery.Page, pageQuery.PageSize)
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

// GetPost 按 slug 返回文章详情，并顺手递增阅读量。
//
// 只返回已发布文章：草稿与不存在的 slug 都返回 (nil, nil)，由 handler 统一翻译成
// 404，因此匿名访问者无法通过 slug 探测草稿是否存在。递增阅读量是尽力而为的副作用，
// 只在文章确实被返回时执行，失败被忽略，不影响详情返回。
func (s *PostService) GetPost(slug string) (*dto.PostDetail, error) {
	post, err := s.findPublishedBySlug(slug)
	if err != nil {
		return nil, err
	}
	if post == nil {
		return nil, nil
	}
	_ = s.postRepo.IncrementViews(post.ID)
	return &dto.PostDetail{
		PostListItem: toPostListItem(post),
		Content:      post.Content,
	}, nil
}

// GetFeaturedPost 返回首页展示的特色文章，优先命中缓存。
//
// 没有特色文章时返回 (nil, nil)，与"查询出错"区分开。缓存由后台的
// Feature/Unfeature 操作失效，过期机制不存在，因此缓存一旦写入就会一直用到下次失效。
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

// GetRelatedPosts 返回与指定 slug 文章共享标签最多的其他文章。
//
// limit 小于等于 0 时按 4 条处理。slug 不存在时返回空切片而非 nil，前端可直接遍历；
// 文章存在但没有可推荐内容时同样是空切片。
func (s *PostService) GetRelatedPosts(slug string, limit int) ([]dto.PostListItem, error) {
	post, err := s.findPublishedBySlug(slug)
	if err != nil {
		return nil, err
	}
	if post == nil {
		return []dto.PostListItem{}, nil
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

// GetPrevNext 返回文章的上一篇与下一篇导航。
//
// slug 不存在时返回空的 PostNavigation（Prev 与 Next 均为 nil），不报错。
// 到达时间线两端时对应字段为 nil——repository 返回的是零值 Post，这里按 ID 是否
// 为空翻译成 nil，因此前端只需判断字段是否有值。
func (s *PostService) GetPrevNext(slug string) (*dto.PostNavigation, error) {
	post, err := s.findPublishedBySlug(slug)
	if err != nil {
		return nil, err
	}
	if post == nil {
		return &dto.PostNavigation{}, nil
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
		CoverURL:  post.CoverURL,
		Published: post.Status == model.PostStatusPublished,
		Views:     post.Views,
		Tags:      toTagDTOs(post.Tags),
	}
}
