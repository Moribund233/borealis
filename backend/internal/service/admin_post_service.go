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

// NewAdminPostService 绑定依赖并返回 AdminPostService 实例，自身不发起 IO。
//
// cache 传 nil 时会自建独立 SiteCache，与后台服务持有的缓存不是同一个实例，
// 后台改动不会失效到它；常规装配应显式传入共享缓存。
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

// List 返回管理员文章列表，支持搜索、状态、标签、日期区间与排序。
//
// 分页参数在这里再归一化一次：page<=0 置 1，pageSize<=0 或 >100 置 10（与公开侧
// 一致，都是重置不是钳制）。Status 只接受 "draft"/"published"，其它值（含拼错的
// "publishd"）一律当作不过滤——返回的是全部状态，而不是空列表。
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

// GetByID 按 ID 返回后台视角的文章详情（含草稿与未审核关联数据）。
//
// 记录不存在时返回 (nil, nil)，把"没找到"与"查询出错"区分开：handler 据此
// 决定给 404 还是 500。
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

// Create 创建新文章，返回完整详情。
//
// slug 为空时按标题自动生成，并在冲突时追加数字后缀；显式传入 slug 时不做兜底，
// 已存在则直接报错。Status 为空按草稿处理；仅当状态为已发布且填了 date 时才把
// published_at 设为 date，否则 published_at 留空（之后由 UpdateStatus 补齐）。
// 写入成功后会失效公开缓存并同步 FTS 索引，索引同步失败被忽略、不影响创建结果。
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

// Update 全量覆盖一篇文章的可编辑字段，文章不存在时返回 (nil, nil)。
//
// 语义是**整体替换而非局部合并**：请求里没带的字段会被覆盖成空值。slug 留空表示
// 不改 slug（不会按标题重新生成）；显式改了 slug 且与他人冲突时返回业务错误。
// status 留空按草稿处理。只有"非发布 → 发布"且 Date 非空时才把 published_at 设为
// Date，"发布 → 草稿"不清空它，所以重新发布不会刷新首发时间。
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

// Delete 删除文章（软删除）并清理其 FTS 索引条目。
//
// 标签关联行会被物理清除；文章本身只是打上删除标记，因此直接查库仍能看到。
// 缓存失效与索引清理只在仓库层成功后才执行，id 不存在时也返回 nil。
func (s *AdminPostService) Delete(id string) error {
	err := s.postRepo.Delete(id)
	if err == nil {
		s.invalidatePublicCache()
		_ = s.postRepo.DeleteFTSIndex(id)
	}
	return err
}

// Publish 把文章置为已发布，并补同步 FTS 索引。
//
// published_at 的补齐规则见 repository.UpdateStatus：只在为空时用 date 填充。
// id 不存在时不报错（受影响的只是 0 行），调用方需自行确认文章存在。
// 索引同步失败被忽略，公开列表缓存总会失效。
func (s *AdminPostService) Publish(id string) error {
	err := s.postRepo.UpdateStatus(id, model.PostStatusPublished)
	if err == nil {
		s.invalidatePublicCache()
		_ = s.postRepo.SyncFTSIndex(id)
	}
	return err
}

// Unpublish 把文章下线为草稿。
//
// 只改状态，不清 published_at，也不删除 FTS 索引条目：索引里的残留由搜索查询
// 自己按 posts.status 过滤掉，因此不会出现在公开搜索结果里。id 不存在时不报错。
func (s *AdminPostService) Unpublish(id string) error {
	err := s.postRepo.UpdateStatus(id, model.PostStatusDraft)
	if err == nil {
		s.invalidatePublicCache()
	}
	return err
}

// Feature 设置文章的特色标记，并失效公开缓存。
//
// 置为 true 后公开侧的 GetFeaturedPost 才会返回它；若已有另一篇特色文章，
// 两篇都会保留标记，公开接口取其中一篇，这里不做互斥。
func (s *AdminPostService) Feature(id string, featured bool) error {
	err := s.postRepo.UpdateFeatured(id, featured)
	if err == nil {
		s.invalidatePublicCache()
	}
	return err
}

// Pin 设置文章的置顶标记，并失效公开缓存。
//
// 置顶只影响列表排序位置，不改变 published_at、slug 或任何访问路径；
// 多篇同时置顶时按排序规则各自排位，这里不做唯一性约束。
func (s *AdminPostService) Pin(id string, topped bool) error {
	err := s.postRepo.UpdateTopped(id, topped)
	if err == nil {
		s.invalidatePublicCache()
	}
	return err
}

// Batch 对多篇文章执行同一个动作，返回逐条结果（POST /api/admin/posts/batch）。
//
// 逐条调用已有的单条方法，因此每条的状态迁移、缓存失效、FTS 同步规则与单条接口
// 完全一致——不在批量路径里另写一套更新逻辑，避免两条路径日后行为分叉。
// 不保证原子性：某一条失败不会回滚已成功的条目，调用方按 Results 展示明细。
//
// 存在性由 exists 先行确认：单条接口对不存在的 id 也返回成功（影响 0 行），
// 批量若沿用这点会把"这条早就没了"报告成"改成功了"。
func (s *AdminPostService) Batch(action string, ids []string) (*dto.AdminBatchResult, error) {
	exists := func(id string) (bool, error) {
		_, err := s.postRepo.FindByID(id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return false, nil
			}
			return false, err
		}
		return true, nil
	}

	return runBatch(action, ids, exists, func(id string) error {
		switch action {
		case dto.BatchActionPublish:
			return s.Publish(id)
		case dto.BatchActionUnpublish:
			return s.Unpublish(id)
		case dto.BatchActionFeature:
			return s.Feature(id, true)
		case dto.BatchActionUnfeature:
			return s.Feature(id, false)
		case dto.BatchActionPin:
			return s.Pin(id, true)
		case dto.BatchActionUnpin:
			return s.Pin(id, false)
		case dto.BatchActionDelete:
			return s.Delete(id)
		default:
			return unknownBatchAction(action)
		}
	}), nil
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
