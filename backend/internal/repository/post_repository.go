package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// PostRepository 封装文章数据访问，同时负责维护 post_fts 全文索引表。
//
// 文章与标签的关联写入一律走事务方法（Create/Update/Delete），不要绕过它们直接
// 操作 posts 表，否则 post_tags 会留下悬空关联。FTS 表与 posts 表没有触发器联动，
// 索引新鲜度完全靠调用方显式调用 SyncFTSIndex / DeleteFTSIndex 维持。
type PostRepository struct {
	db *gorm.DB
}

// NewPostRepository 只保存连接，不验证表是否存在，也不发任何 SQL。
func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}

// FindAll 查询公开文章列表，支持按分类、标签、状态、排序和分页。
//
// 返回的 total 是筛选后、分页前的总条数，用于计算总页数，不是本页条数。
// category 与 tag 都按**名称**精确匹配（categories.label / tags.label），不是
// slug 也不是 ID：前台的筛选条与菜单卡片拿到的就是 label，用它做筛选条件可以
// 省掉一层"label → id"的查询。两者可以同时给，取交集。
//
// status 为空表示不按状态过滤（会带出草稿）。sort 只认 "oldest"、"popular"、
// "title"，其余任何取值（含空串与 "latest"）走默认排序：先置顶、再按发布时间
// 倒序。分页从 1 开始计数。
func (r *PostRepository) FindAll(category, tag string, status model.PostStatus, sort string, page, pageSize int) ([]model.Post, int64, error) {
	var posts []model.Post
	var total int64

	query := r.db.Model(&model.Post{}).Preload("Tags")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if category != "" {
		// 手写 JOIN 不走 GORM 的软删除默认作用域，分类被软删除后必须自己排除，
		// 否则一篇挂在已删分类下的文章仍会通过该分类的筛选被查出来。
		query = query.Joins("JOIN categories ON categories.id = posts.category_id").
			Where("categories.label = ? AND categories.deleted_at IS NULL", category)
	}
	if tag != "" {
		query = query.Joins("JOIN post_tags ON post_tags.post_id = posts.id").
			Joins("JOIN tags ON tags.id = post_tags.tag_id").
			Where("tags.label = ?", tag)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 默认排序（空串或 "latest"）先按置顶，再按发布时间倒序：置顶是编辑手工干预
	// 的"我要这篇在最前面"，不生效的话后台的置顶按钮就是个装饰。
	// 显式排序（oldest/popular/title）不掺入置顶：用户主动选了"最早优先"却看到
	// 最新的一篇排第一，会让人以为排序坏了。
	order := "topped DESC, published_at DESC"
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

// FindBySlug 按 slug 查文章详情并预加载标签，管理后台用它取正文。
//
// 不筛发布状态：传入草稿的 slug 同样能查到，因为后台编辑草稿也需要它。公开侧
// 不能直接用本方法，必须走 service 层会校验发布状态的入口（PostService.GetPost
// 等），否则会把草稿泄漏给匿名访问者。查不到返回 gorm.ErrRecordNotFound；
// slug 有唯一索引，不会命中多条。
func (r *PostRepository) FindBySlug(slug string) (*model.Post, error) {
	var post model.Post
	if err := r.db.Preload("Tags").Where("slug = ?", slug).First(&post).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

// FindFeatured 查询用于首页展示的特色文章，多条满足时取发布时间最新的一条。
//
// 同时要求 featured 为 true 且状态为已发布：给草稿打上推荐标记不会被首页读走，
// 后台可以在草稿阶段先勾上推荐、等发布后自然生效。没有符合条件的文章时返回
// gorm.ErrRecordNotFound，由 service 层翻译成"无特色文章"而非错误。
func (r *PostRepository) FindFeatured() (*model.Post, error) {
	var post model.Post
	if err := r.db.Preload("Tags").
		Where("featured = ? AND status = ?", true, model.PostStatusPublished).
		Order("published_at DESC").
		First(&post).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

// FindRelated 查询与指定文章共享标签最多的其他已发布文章。
//
// 只考虑已发布状态，结果按共同标签数降序、再按发布时间倒序，并排除文章自身。
// 文章没有标签时返回空列表。每条结果都预加载了 Tags，可直接用于列表展示。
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
//
// 只考虑已发布文章：prev 是发布时间更早的最近一篇，next 是更晚的最近一篇。
// 到达边界时不会返回 gorm.ErrRecordNotFound，而是返回指向零值 Post 的非 nil 指针，
// 调用方需按 ID 为空来判断"没有上一篇/下一篇"。publishedAt 以 interface{} 接收
// 是为了兼容调用方传入的 time.Time 与 NULL，实际必须能参与 SQL 比较。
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

// Count 返回文章总数，包含草稿与已发布（后台仪表盘用）。
func (r *PostRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Post{}).Count(&count).Error
	return count, err
}

// CountByStatus 返回指定状态的文章数量；传空串会得到 0（状态列有值，不会匹配空）。
func (r *PostRepository) CountByStatus(status model.PostStatus) (int64, error) {
	var count int64
	err := r.db.Model(&model.Post{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

// CountFeatured 返回带首页推荐标记的文章数，不区分发布状态。
func (r *PostRepository) CountFeatured() (int64, error) {
	var count int64
	err := r.db.Model(&model.Post{}).Where("featured = ?", true).Count(&count).Error
	return count, err
}

// CountDraftsWithoutCover 返回既没有封面（NULL）也没填封面（空串）的草稿数，供后台待办提示。
func (r *PostRepository) CountDraftsWithoutCover() (int64, error) {
	var count int64
	err := r.db.Model(&model.Post{}).
		Where("status = ? AND (cover_url IS NULL OR cover_url = ?)", model.PostStatusDraft, "").
		Count(&count).Error
	return count, err
}

// SumViews 返回全站阅读量合计，无文章时返回 0 而非 NULL（内部用 COALESCE 兜底）。
//
// 不区分发布状态：草稿的浏览数也计入，因为草稿只可能被 admin 预览打开过，
// 这与后台仪表盘的口径一致。
func (r *PostRepository) SumViews() (int64, error) {
	var total int64
	err := r.db.Model(&model.Post{}).Select("COALESCE(SUM(views), 0)").Scan(&total).Error
	return total, err
}

// CountPublishedByCategory 返回每个分类下已发布文章的篇数，key 是分类 ID。
//
// 一次分组查询取全部，避免前台渲染分类列表时按分类逐个 COUNT（6 个分类就是 6 次
// 查询）。没有文章的分类不会出现在结果里，调用方按零值处理。
func (r *PostRepository) CountPublishedByCategory() (map[string]int64, error) {
	type row struct {
		CategoryID string
		Total      int64
	}

	var rows []row
	err := r.db.Model(&model.Post{}).
		Select("category_id, COUNT(*) AS total").
		Where("status = ? AND category_id IS NOT NULL AND category_id <> ?", model.PostStatusPublished, "").
		Group("category_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64, len(rows))
	for _, v := range rows {
		counts[v.CategoryID] = v.Total
	}
	return counts, nil
}

// FindRecentPublished 返回最近 limit 篇已发布文章，按 published_at 倒序。
//
// limit 为 0 时生成 LIMIT 0，得到空结果；负数表示不限条数（GORM 会省略 LIMIT），
// 两者语义不同，调用方需要"全部"时应显式传负数而非 0。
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

// FindAllAdmin 查询后台文章列表，支持搜索、状态、标签、日期范围筛选与分页。
//
// 与公开列表的区别是多了关键词与日期区间筛选：Search 对标题、摘要、正文做
// LIKE 模糊匹配（不区分大小写，也不走 FTS 索引，数据量大时会全表扫描）；
// DateFrom/DateTo 按 date 列比较，两端都为闭区间，空串表示不限。
// 返回的 total 同样是筛选后、分页前的总数。sort 额外支持 "updated"，其余取值
// 静默回落到 published_at 倒序。本方法不过滤状态，草稿与已发布文章混排。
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

// Create 在事务中创建文章并关联标签。
//
// 标签关联与文章写入同属一个事务，任一步失败都整体回滚。tagIDs 可以为空，
// 此时只写文章；不存在的 tagID 会被静默忽略（IN 查询查不到即不关联），
// 不会报错。成功后 post 上的 ID 等字段会被回填。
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

// Update 在事务中保存文章并重新关联标签。
//
// tagIDs 为 nil 时表示"不动标签"，保留原有全部关联；传入非 nil 切片（包括空切片）
// 则先清空再重建，因此空切片等价于"解除所有标签"。清空与重建在同一事务内，
// 任一步失败都回滚。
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

// Delete 在事务中软删除文章并清除其标签关联。
//
// 删除走 gorm.DeletedAt 软删除，记录仍留在表里但不再被查询命中；标签关联是物理
// 清除。id 不存在时清关联与删除都不报错，返回 nil。
func (r *PostRepository) Delete(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		post := &model.Post{Base: model.Base{ID: id}}
		if err := tx.Model(post).Association("Tags").Clear(); err != nil {
			return err
		}
		return tx.Delete(post).Error
	})
}

// UpdateStatus 更新文章发布状态。
//
// 转为已发布时仅在 published_at 为空的情况下用 date 补齐，已有关联发布时间不会被覆盖；
// 转回草稿不清空 published_at，保留原发布时间以便再次发布时沿用。id 不存在时
// 影响 0 行且不报错，调用方需自行确认文章是否存在。
func (r *PostRepository) UpdateStatus(id string, status model.PostStatus) error {
	updates := map[string]interface{}{"status": status}
	if status == model.PostStatusPublished {
		updates["published_at"] = gorm.Expr("COALESCE(published_at, date)")
	}
	return r.db.Model(&model.Post{}).Where("id = ?", id).Updates(updates).Error
}

// UpdateFeatured 单独切换首页推荐标记，不触碰其它列与更新时间；id 不存在时不报错。
func (r *PostRepository) UpdateFeatured(id string, featured bool) error {
	return r.db.Model(&model.Post{}).Where("id = ?", id).Update("featured", featured).Error
}

// UpdateTopped 单独切换置顶标记；只影响公开列表的排序位置，不改变发布状态。
func (r *PostRepository) UpdateTopped(id string, topped bool) error {
	return r.db.Model(&model.Post{}).Where("id = ?", id).Update("topped", topped).Error
}

// IncrementViews 在数据库侧做 views + 1，用 UpdateColumn 跳过钩子与 updated_at。
//
// 读改写交给 SQLite 完成，避免并发下互相覆盖；id 不存在时不报错。
func (r *PostRepository) IncrementViews(id string) error {
	return r.db.Model(&model.Post{}).Where("id = ?", id).
		UpdateColumn("views", gorm.Expr("views + 1")).Error
}

// SyncFTSIndex 用文章当前内容覆盖其 FTS 条目。
//
// 必须"先删后插"：post_fts 是 FTS5 虚表，post_id 是 UNINDEXED 列、没有唯一约束，
// 因此 `INSERT OR REPLACE` 对它**不起去重作用**——每次同步都会追加一行。文章每保存
// 一次索引就多一份，JOIN 之后搜索结果成倍重复（实测一篇文章积累到 13 行）。
//
// 先按主键取文章，因此 id 不存在时返回 gorm.ErrRecordNotFound 而不是"无操作"。
// 不筛发布状态：草稿同样会被写入索引，公开搜索是否命中由查询侧的 status 条件决定。
func (r *PostRepository) SyncFTSIndex(id string) error {
	post, err := r.FindByID(id)
	if err != nil {
		return err
	}

	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM post_fts WHERE post_id = ?`, post.ID).Error; err != nil {
			return err
		}
		return tx.Exec(
			`INSERT INTO post_fts(post_id, title, excerpt, content) VALUES (?, ?, ?, ?)`,
			post.ID, post.Title, post.Excerpt, post.Content,
		).Error
	})
}

// DeleteFTSIndex 删除指定文章的索引条目。
//
// 与软删除配合使用：文章行还在、但不应再被搜到时就调这里；条目不存在也算成功。
func (r *PostRepository) DeleteFTSIndex(id string) error {
	return r.db.Exec(`DELETE FROM post_fts WHERE post_id = ?`, id).Error
}

// RebuildFTSIndex 清空整张 FTS 索引表。
//
// 只做删除，不负责重新填充：要得到可用的索引，调用方必须在清空后接一次
// InitFTSIndex。清空不区分文章状态，草稿的索引条目同样会被清掉。
func (r *PostRepository) RebuildFTSIndex() error {
	return r.db.Exec(`DELETE FROM post_fts`).Error
}

// InitFTSIndex 重建 FTS 索引：先清空，再从 posts 全量重灌。
//
// 这里必须整表重建而不能用 `INSERT OR IGNORE` 增量填充：post_fts 是 FTS5 虚表，
// post_id 没有唯一约束，`OR IGNORE` / `OR REPLACE` 都不会去重。早期实现用
// INSERT OR IGNORE 增量插入，每次进程启动都会把全部文章再插一遍，索引里积累了
// 大量重复行（实测 5 篇文章膨胀到 41 行），JOIN 后搜索结果是成倍的重复卡片。
//
// 全表扫描、不筛选 status，草稿也会进入索引；公开搜索是否命中由查询侧按
// posts.status 过滤。重建期间索引不完整，并发搜索可能返回部分结果。
func (r *PostRepository) InitFTSIndex() error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM post_fts`).Error; err != nil {
			return err
		}
		return tx.Exec(
			`INSERT INTO post_fts(post_id, title, excerpt, content) SELECT id, title, excerpt, content FROM posts`,
		).Error
	})
}
