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

// NewSearchService 创建搜索服务，并在构造时尝试填充一次 FTS 索引。
//
// 填充失败只写一条日志、不中断启动：索引表本来就允许为空，搜索会退化为无结果，
// 不会让整个服务起不来。重复调用安全，但不会更新已存在条目的内容。
func NewSearchService(db *gorm.DB, postRepo *repository.PostRepository) *SearchService {
	s := &SearchService{db: db, postRepo: postRepo}
	if err := s.postRepo.InitFTSIndex(); err != nil {
		db.Logger.Info(db.Statement.Context, "failed to init FTS index", "error", err.Error())
	}
	return s
}

// SearchPosts 用 SQLite FTS5 检索已发布文章，返回结果并按相关性排序。
//
// total 是匹配总数（同样只算已发布），用于分页；结果按 FTS 的 rank 升序，
// 而不是发布时间。limit 小于等于 0 时按 10 处理，offset 为负数时按 0 处理。
// query 必须是合法的 FTS5 表达式，本方法不做转义——面向用户输入时应先经过
// sanitizeFTSQuery，否则语法错误会直接作为 error 返回。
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

// SearchPostsPublic 是面向公开搜索接口的封装，负责分页归一化与输入转义。
//
// 空查询直接返回空结果而不报错。用户输入先经 sanitizeFTSQuery 包成短语查询，
// 因此搜索是"包含这段文字"的语义，不支持 AND/OR/前缀通配等 FTS 高级语法。
// 返回的 Page/Size 是归一化之后的值，可能与入参不同。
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

// RebuildFTSIndex 重建全文搜索索引：先清空 post_fts 整张表，再按当前 posts 内容
// 全量重灌。
//
// 两步必须成对执行，只调 repository 层的 RebuildFTSIndex 只会清空不会重灌，搜索
// 结果会变空。重灌会把草稿一并写进索引（InitFTSIndex 不筛状态），但查询侧
// SearchPosts 会按 posts.status 过滤，因此草稿不会出现在公开搜索里。重建期间
// 索引处于不完整状态，并发搜索可能返回部分结果；没有任何互斥保护。
func (s *SearchService) RebuildFTSIndex() error {
	if err := s.postRepo.RebuildFTSIndex(); err != nil {
		return err
	}
	return s.postRepo.InitFTSIndex()
}

// SyncFTSIndex 把单篇文章的当前内容同步进 FTS 索引，等价于删旧条目再插新条目。
//
// 文章的增删改都应在写库成功后调用一次；调用方普遍用 `_ =` 忽略它的错误，
// 因此索引与正文可能不一致。id 不存在时不会报错，只是索引里不会留下该条目。
func (s *SearchService) SyncFTSIndex(id string) error {
	return s.postRepo.SyncFTSIndex(id)
}

// DeleteFTSIndex 从 FTS 索引里删掉单篇文章的条目。
//
// 只影响检索，不影响 posts 表本身。文章被硬删后若漏调本方法，索引里会留下一条
// 指向不存在文章的记录——SearchPosts 的 join 会把它过滤掉，但索引会持续膨胀。
func (s *SearchService) DeleteFTSIndex(id string) error {
	return s.postRepo.DeleteFTSIndex(id)
}

// sanitizeFTSQuery 把用户输入转成安全的 FTS5 短语查询。
//
// 做法是丢弃所有 FTS5 元字符（双引号、星号、括号、加减号、波浪号、脱字符、
// 冒号、叹号）再整体用双引号包住。代价是高级语法全部失效：整体变成一个短语，
// 多个词必须**相邻出现**才算命中，而不是各自独立匹配。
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
