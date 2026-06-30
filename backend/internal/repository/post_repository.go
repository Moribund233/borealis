package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// PostRepository 封装文章数据访问。
type PostRepository struct {
	db *gorm.DB
}

// NewPostRepository 创建 PostRepository 实例。
func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}

// FindAll 查询文章列表，支持按标签、状态、排序和分页。
func (r *PostRepository) FindAll(tag string, status model.PostStatus, sort string, page, pageSize int) ([]model.Post, int64, error) {
	var posts []model.Post
	var total int64

	query := r.db.Model(&model.Post{}).Preload("Tags")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if tag != "" {
		query = query.Joins("JOIN post_tags ON post_tags.post_id = posts.id").
			Joins("JOIN tags ON tags.id = post_tags.tag_id").
			Where("tags.label = ?", tag)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := "published_at DESC"
	switch sort {
	case "oldest":
		order = "published_at ASC"
	case "popular":
		order = "views DESC"
	case "title":
		order = "title ASC"
	}

	offset := (page - 1) * pageSize
	err := query.Order(order).Offset(offset).Limit(pageSize).Find(&posts).Error
	return posts, total, err
}

// FindBySlug 按 slug 查询文章详情。
func (r *PostRepository) FindBySlug(slug string) (*model.Post, error) {
	var post model.Post
	if err := r.db.Preload("Tags").Where("slug = ?", slug).First(&post).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

// FindFeatured 查询特色文章。
func (r *PostRepository) FindFeatured() (*model.Post, error) {
	var post model.Post
	if err := r.db.Preload("Tags").Where("featured = ?", true).Order("published_at DESC").First(&post).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

// FindRelated 查询与指定文章标签相似的相关文章。
func (r *PostRepository) FindRelated(postID string, limit int) ([]model.Post, error) {
	var posts []model.Post
	subQuery := r.db.Table("post_tags").
		Select("tag_id").
		Where("post_id = ?", postID)

	err := r.db.Preload("Tags").
		Joins("JOIN post_tags ON post_tags.post_id = posts.id").
		Where("post_tags.tag_id IN (?)", subQuery).
		Where("posts.id != ?", postID).
		Where("posts.status = ?", model.PostStatusPublished).
		Group("posts.id").
		Order("COUNT(post_tags.tag_id) DESC, posts.published_at DESC").
		Limit(limit).
		Find(&posts).Error
	return posts, err
}

// FindPrevNext 查询指定文章按 published_at 排序的上一篇和下一篇。
func (r *PostRepository) FindPrevNext(postID string, publishedAt interface{}) (*model.Post, *model.Post, error) {
	var prev, next model.Post

	errPrev := r.db.Preload("Tags").
		Where("status = ? AND published_at < ?", model.PostStatusPublished, publishedAt).
		Order("published_at DESC").
		First(&prev).Error
	if errPrev != nil && errPrev != gorm.ErrRecordNotFound {
		return nil, nil, errPrev
	}

	errNext := r.db.Preload("Tags").
		Where("status = ? AND published_at > ?", model.PostStatusPublished, publishedAt).
		Order("published_at ASC").
		First(&next).Error
	if errNext != nil && errNext != gorm.ErrRecordNotFound {
		return nil, nil, errNext
	}

	if errPrev == gorm.ErrRecordNotFound {
		prev = model.Post{}
	}
	if errNext == gorm.ErrRecordNotFound {
		next = model.Post{}
	}

	return &prev, &next, nil
}

// ExistsBySlug 检查 slug 是否已存在。
func (r *PostRepository) ExistsBySlug(slug string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Post{}).Where("slug = ?", slug).Count(&count).Error
	return count > 0, err
}

// Count 返回文章总数。
func (r *PostRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Post{}).Count(&count).Error
	return count, err
}

// CountByStatus 返回指定状态的文章数量。
func (r *PostRepository) CountByStatus(status model.PostStatus) (int64, error) {
	var count int64
	err := r.db.Model(&model.Post{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

// CountFeatured 返回 Featured 文章数量。
func (r *PostRepository) CountFeatured() (int64, error) {
	var count int64
	err := r.db.Model(&model.Post{}).Where("featured = ?", true).Count(&count).Error
	return count, err
}

// CountDraftsWithoutCover 返回未配置封面的草稿数量。
func (r *PostRepository) CountDraftsWithoutCover() (int64, error) {
	var count int64
	err := r.db.Model(&model.Post{}).
		Where("status = ? AND (cover_url IS NULL OR cover_url = ?)", model.PostStatusDraft, "").
		Count(&count).Error
	return count, err
}

// SumViews 返回所有文章阅读量总和。
func (r *PostRepository) SumViews() (int64, error) {
	var total int64
	err := r.db.Model(&model.Post{}).Select("COALESCE(SUM(views), 0)").Scan(&total).Error
	return total, err
}

// FindRecentPublished 返回最近发布的文章列表，按 published_at 倒序。
func (r *PostRepository) FindRecentPublished(limit int) ([]model.Post, error) {
	var posts []model.Post
	err := r.db.Model(&model.Post{}).
		Where("status = ?", model.PostStatusPublished).
		Order("published_at DESC").
		Limit(limit).
		Find(&posts).Error
	return posts, err
}

// FindPublishedForArchive 仅查询归档所需的已发布文章字段，不统计总数，不加载正文。
func (r *PostRepository) FindPublishedForArchive(status model.PostStatus) ([]model.Post, error) {
	var posts []model.Post
	err := r.db.Model(&model.Post{}).
		Select("id", "date", "title", "slug", "read_time").
		Where("status = ? AND date IS NOT NULL", status).
		Preload("Tags").
		Order("date ASC").
		Find(&posts).Error
	return posts, err
}

// AdminListQuery 封装管理员文章列表筛选参数。
type AdminListQuery struct {
	Search   string
	Status   model.PostStatus
	Tag      string
	DateFrom string
	DateTo   string
	Sort     string
	Page     int
	PageSize int
}

// FindAllAdmin 查询管理员文章列表，支持搜索、状态、标签、日期范围筛选与分页。
func (r *PostRepository) FindAllAdmin(q AdminListQuery) ([]model.Post, int64, error) {
	var posts []model.Post
	var total int64

	query := r.db.Model(&model.Post{}).Preload("Tags")

	if q.Status != "" {
		query = query.Where("status = ?", q.Status)
	}
	if q.Search != "" {
		like := "%" + q.Search + "%"
		query = query.Where("title LIKE ? OR excerpt LIKE ? OR content LIKE ?", like, like, like)
	}
	if q.Tag != "" {
		query = query.Joins("JOIN post_tags ON post_tags.post_id = posts.id").
			Joins("JOIN tags ON tags.id = post_tags.tag_id").
			Where("tags.label = ?", q.Tag)
	}
	if q.DateFrom != "" {
		query = query.Where("date >= ?", q.DateFrom)
	}
	if q.DateTo != "" {
		query = query.Where("date <= ?", q.DateTo)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := "published_at DESC"
	switch q.Sort {
	case "oldest":
		order = "published_at ASC"
	case "popular":
		order = "views DESC"
	case "title":
		order = "title ASC"
	case "updated":
		order = "updated_at DESC"
	}

	offset := (q.Page - 1) * q.PageSize
	err := query.Order(order).Offset(offset).Limit(q.PageSize).Find(&posts).Error
	return posts, total, err
}

// FindByID 按 ID 查询文章详情，预加载标签。
func (r *PostRepository) FindByID(id string) (*model.Post, error) {
	var post model.Post
	if err := r.db.Preload("Tags").Where("id = ?", id).First(&post).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

// Create 创建文章并关联标签。
func (r *PostRepository) Create(post *model.Post, tagIDs []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(post).Error; err != nil {
			return err
		}
		if len(tagIDs) > 0 {
			var tags []model.Tag
			if err := tx.Where("id IN ?", tagIDs).Find(&tags).Error; err != nil {
				return err
			}
			if err := tx.Model(post).Association("Tags").Append(&tags); err != nil {
				return err
			}
		}
		return nil
	})
}

// Update 更新文章并重新关联标签。
func (r *PostRepository) Update(post *model.Post, tagIDs []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(post).Error; err != nil {
			return err
		}
		if tagIDs != nil {
			if err := tx.Model(post).Association("Tags").Clear(); err != nil {
				return err
			}
			if len(tagIDs) > 0 {
				var tags []model.Tag
				if err := tx.Where("id IN ?", tagIDs).Find(&tags).Error; err != nil {
					return err
				}
				if err := tx.Model(post).Association("Tags").Append(&tags); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// Delete 删除文章及其标签关联。
func (r *PostRepository) Delete(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		post := &model.Post{Base: model.Base{ID: id}}
		if err := tx.Model(post).Association("Tags").Clear(); err != nil {
			return err
		}
		return tx.Delete(post).Error
	})
}

// UpdateStatus 更新文章发布状态，若发布则同步 published_at。
func (r *PostRepository) UpdateStatus(id string, status model.PostStatus) error {
	updates := map[string]interface{}{"status": status}
	if status == model.PostStatusPublished {
		updates["published_at"] = gorm.Expr("COALESCE(published_at, date)")
	}
	return r.db.Model(&model.Post{}).Where("id = ?", id).Updates(updates).Error
}

// UpdateFeatured 更新文章 Featured 状态。
func (r *PostRepository) UpdateFeatured(id string, featured bool) error {
	return r.db.Model(&model.Post{}).Where("id = ?", id).Update("featured", featured).Error
}

// UpdateTopped 更新文章置顶状态。
func (r *PostRepository) UpdateTopped(id string, topped bool) error {
	return r.db.Model(&model.Post{}).Where("id = ?", id).Update("topped", topped).Error
}

// IncrementViews 递增指定文章的阅读量。
func (r *PostRepository) IncrementViews(id string) error {
	return r.db.Model(&model.Post{}).Where("id = ?", id).
		UpdateColumn("views", gorm.Expr("views + 1")).Error
}

// SyncFTSIndex 同步指定文章的 FTS 索引。
func (r *PostRepository) SyncFTSIndex(id string) error {
	post, err := r.FindByID(id)
	if err != nil {
		return err
	}
	return r.db.Exec(
		`INSERT OR REPLACE INTO post_fts(post_id, title, excerpt, content) VALUES (?, ?, ?, ?)`,
		post.ID, post.Title, post.Excerpt, post.Content,
	).Error
}

// DeleteFTSIndex 删除指定文章的 FTS 索引条目。
func (r *PostRepository) DeleteFTSIndex(id string) error {
	return r.db.Exec(`DELETE FROM post_fts WHERE post_id = ?`, id).Error
}

// RebuildFTSIndex 重建所有已发布文章的 FTS 索引。
func (r *PostRepository) RebuildFTSIndex() error {
	return r.db.Exec(`DELETE FROM post_fts`).Error
}

// InitFTSIndex 初始化 FTS 索引，从 posts 表填充数据。
func (r *PostRepository) InitFTSIndex() error {
	var count int64
	if err := r.db.Model(&model.Post{}).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return nil
	}
	return r.db.Exec(
		`INSERT OR IGNORE INTO post_fts(post_id, title, excerpt, content) SELECT id, title, excerpt, content FROM posts`,
	).Error
}
