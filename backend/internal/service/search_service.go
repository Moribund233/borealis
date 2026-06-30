package service

import (
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// PostSearchResult 文章搜索结果项。
type PostSearchResult struct {
	ID       string
	Slug     string
	Title    string
	Excerpt  string
	ReadTime string
}

// SearchService 处理全文搜索业务逻辑。
type SearchService struct {
	db       *gorm.DB
	postRepo *repository.PostRepository
}

// NewSearchService 创建 SearchService 实例，并初始化 FTS 索引。
func NewSearchService(db *gorm.DB, postRepo *repository.PostRepository) *SearchService {
	s := &SearchService{db: db, postRepo: postRepo}
	if err := s.postRepo.InitFTSIndex(); err != nil {
		db.Logger.Info(db.Statement.Context, "failed to init FTS index", "error", err.Error())
	}
	return s
}

// SearchPosts 使用 SQLite FTS5 搜索已发布的文章。
func (s *SearchService) SearchPosts(query string, limit, offset int) ([]PostSearchResult, int64, error) {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	var total int64
	if err := s.db.Raw(
		`SELECT COUNT(*) FROM post_fts WHERE post_fts MATCH ? AND post_id IN (SELECT id FROM posts WHERE status = ?)`,
		query, model.PostStatusPublished,
	).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	var results []PostSearchResult
	err := s.db.
		Select("posts.id, posts.slug, posts.title, posts.excerpt, posts.read_time").
		Table("posts").
		Joins("JOIN post_fts ON post_fts.post_id = posts.id").
		Where("post_fts MATCH ? AND posts.status = ?", query, model.PostStatusPublished).
		Order("rank").
		Limit(limit).
		Offset(offset).
		Scan(&results).Error
	if err != nil {
		return nil, 0, err
	}

	return results, total, nil
}

// SearchPostsPublic 返回搜索结果的 DTO 包装。
func (s *SearchService) SearchPostsPublic(query string, page, pageSize int) (*dto.SearchResult, error) {
	pq := dto.PaginationQuery{Page: page, PageSize: pageSize}
	pq.Normalize()

	if query == "" {
		return &dto.SearchResult{List: []dto.SearchItem{}, Total: 0, Page: pq.Page, Size: pq.PageSize}, nil
	}

	ftsQuery := sanitizeFTSQuery(query)
	results, total, err := s.SearchPosts(ftsQuery, pq.PageSize, (pq.Page-1)*pq.PageSize)
	if err != nil {
		return nil, err
	}

	items := make([]dto.SearchItem, 0, len(results))
	for _, r := range results {
		items = append(items, dto.SearchItem{
			ID:       r.ID,
			Slug:     r.Slug,
			Title:    r.Title,
			Excerpt:  r.Excerpt,
			ReadTime: r.ReadTime,
		})
	}

	return &dto.SearchResult{
		List:  items,
		Total: total,
		Page:  pq.Page,
		Size:  pq.PageSize,
	}, nil
}

// RebuildFTSIndex 重建 FTS 索引。
func (s *SearchService) RebuildFTSIndex() error {
	if err := s.postRepo.RebuildFTSIndex(); err != nil {
		return err
	}
	return s.postRepo.InitFTSIndex()
}

// SyncFTSIndex 同步单篇文章的 FTS 索引。
func (s *SearchService) SyncFTSIndex(id string) error {
	return s.postRepo.SyncFTSIndex(id)
}

// DeleteFTSIndex 删除单篇文章的 FTS 索引。
func (s *SearchService) DeleteFTSIndex(id string) error {
	return s.postRepo.DeleteFTSIndex(id)
}

// sanitizeFTSQuery 对用户输入进行基本的 FTS5 查询转义。
func sanitizeFTSQuery(input string) string {
	if input == "" {
		return input
	}
	result := make([]byte, 0, len(input)+2)
	result = append(result, '"')
	for _, ch := range []byte(input) {
		switch ch {
		case '"', '*', '(', ')', '+', '-', '~', '^', ':', '!':
			result = append(result, ' ')
		default:
			result = append(result, ch)
		}
	}
	result = append(result, '"')
	return string(result)
}
