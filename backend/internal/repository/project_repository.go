package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// ProjectRepository 封装项目数据访问。
type ProjectRepository struct {
	db *gorm.DB
}

// NewProjectRepository 绑定数据库连接，返回项目数据访问对象。
func NewProjectRepository(db *gorm.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

// FindAll 查询公开项目列表，可按语言或标签筛选。
//
// 两个筛选条件同时给出时取交集；language 是精确匹配，tag 按标签名（tags.label）
// 匹配。结果按 stars 倒序。
//
// 保留这个方法是因为后台列表与"特色项目"一类的场景仍需要全量；公开列表接口
// 走 FindPage，避免项目变多后一次性把整张表塞进响应。
func (r *ProjectRepository) FindAll(language, tag string) ([]model.Project, error) {
	var projects []model.Project
	query := r.db.Model(&model.Project{}).Preload("Tags")

	if language != "" {
		query = query.Where("language = ?", language)
	}
	if tag != "" {
		query = query.Joins("JOIN project_tags ON project_tags.project_id = projects.id").
			Joins("JOIN tags ON tags.id = project_tags.tag_id").
			Where("tags.label = ?", tag)
	}

	err := query.Order("stars DESC").Find(&projects).Error
	return projects, err
}

// FindPage 查询公开项目列表的一页，可按语言筛选。
//
// 返回的 total 是筛选后、分页前的总条数，用于前端算总页数。排序固定 stars
// 倒序，与不分页的 FindAll 保持一致；分页从 1 开始计数。
func (r *ProjectRepository) FindPage(language string, page, pageSize int) ([]model.Project, int64, error) {
	var projects []model.Project
	var total int64

	query := r.db.Model(&model.Project{}).Preload("Tags")
	if language != "" {
		query = query.Where("language = ?", language)
	}

	// Count 必须在 Limit/Offset 之前执行，否则算出来是本页条数。
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("stars DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&projects).Error
	return projects, total, err
}

// FindBySlug 按 slug 查项目详情并预加载标签；不存在时返回 gorm.ErrRecordNotFound。
func (r *ProjectRepository) FindBySlug(slug string) (*model.Project, error) {
	var project model.Project
	if err := r.db.Preload("Tags").Where("slug = ?", slug).First(&project).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

// FindFeatured 返回最近更新的一条特色项目（多条时取 updated_at 最新的）。
//
// 没有特色项目时返回 gorm.ErrRecordNotFound，调用方需转成业务上的"空"。
func (r *ProjectRepository) FindFeatured() (*model.Project, error) {
	var project model.Project
	if err := r.db.Preload("Tags").Where("featured = ?", true).Order("updated_at DESC").First(&project).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

// ExistsBySlug 判断 slug 是否已被占用；并发下结果可能立刻过期。
func (r *ProjectRepository) ExistsBySlug(slug string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Project{}).Where("slug = ?", slug).Count(&count).Error
	return count > 0, err
}

// Count 返回项目总数；项目没有草稿态，因此该值即公开展示数量。
func (r *ProjectRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Project{}).Count(&count).Error
	return count, err
}

// CountFeatured 返回带首页推荐标记的项目数，可能大于 1（标记之间不互斥）。
func (r *ProjectRepository) CountFeatured() (int64, error) {
	var count int64
	err := r.db.Model(&model.Project{}).Where("featured = ?", true).Count(&count).Error
	return count, err
}

// FindRecentUpdated 返回最近更新的 limit 个项目，按 updated_at 倒序。
//
// limit 为 0 时得到空结果，负数表示不限（与 FindRecentPublished 一致）。
func (r *ProjectRepository) FindRecentUpdated(limit int) ([]model.Project, error) {
	var projects []model.Project
	err := r.db.Model(&model.Project{}).
		Order("updated_at DESC").
		Limit(limit).
		Find(&projects).Error
	return projects, err
}

// ProjectAdminListQuery 封装管理员项目列表筛选参数。
type ProjectAdminListQuery struct {
	Search   string
	Language string
	Featured *bool
	Tag      string
	Sort     string
	Page     int
	PageSize int
}

// FindAllAdmin 查询后台项目列表，支持搜索、语言、Featured、标签筛选与分页。
//
// 返回的 total 是筛选后、分页前的总数。Search 只匹配项目名与描述，不含正文类字段；
// Featured 为 nil 表示不限，非 nil 时按布尔值精确过滤；Tag 按标签名（tags.label）匹配。
// sort 认 "oldest"、"stars"、"name"，其余按 updated_at 倒序。
func (r *ProjectRepository) FindAllAdmin(q ProjectAdminListQuery) ([]model.Project, int64, error) {
	var projects []model.Project
	var total int64

	query := r.db.Model(&model.Project{}).Preload("Tags")

	if q.Search != "" {
		like := "%" + q.Search + "%"
		query = query.Where("name LIKE ? OR description LIKE ?", like, like)
	}
	if q.Language != "" {
		query = query.Where("language = ?", q.Language)
	}
	if q.Featured != nil {
		query = query.Where("featured = ?", *q.Featured)
	}
	if q.Tag != "" {
		query = query.Joins("JOIN project_tags ON project_tags.project_id = projects.id").
			Joins("JOIN tags ON tags.id = project_tags.tag_id").
			Where("tags.label = ?", q.Tag)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := "updated_at DESC"
	switch q.Sort {
	case "oldest":
		order = "updated_at ASC"
	case "stars":
		order = "stars DESC"
	case "name":
		order = "name ASC"
	}

	offset := (q.Page - 1) * q.PageSize
	err := query.Order(order).Offset(offset).Limit(q.PageSize).Find(&projects).Error
	return projects, total, err
}

// FindByID 按 ID 查询项目详情，预加载标签。
func (r *ProjectRepository) FindByID(id string) (*model.Project, error) {
	var project model.Project
	if err := r.db.Preload("Tags").Where("id = ?", id).First(&project).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

// Create 在事务中创建项目并关联标签。
//
// 项目与标签关联同属一个事务，任一步失败整体回滚。tagIDs 可为空；
// 不存在的 tagID 会被静默忽略，不报错。成功后 project 的 ID 等字段被回填。
func (r *ProjectRepository) Create(project *model.Project, tagIDs []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(project).Error; err != nil {
			return err
		}
		if len(tagIDs) > 0 {
			var tags []model.Tag
			if err := tx.Where("id IN ?", tagIDs).Find(&tags).Error; err != nil {
				return err
			}
			if err := tx.Model(project).Association("Tags").Append(&tags); err != nil {
				return err
			}
		}
		return nil
	})
}

// Update 在事务中保存项目并重新关联标签。
//
// tagIDs 为 nil 表示不动标签关联；非 nil（含空切片）则先清空再重建，
// 空切片等价于解除全部标签。清空与重建同事务，任一步失败都回滚。
func (r *ProjectRepository) Update(project *model.Project, tagIDs []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(project).Error; err != nil {
			return err
		}
		if tagIDs != nil {
			if err := tx.Model(project).Association("Tags").Clear(); err != nil {
				return err
			}
			if len(tagIDs) > 0 {
				var tags []model.Tag
				if err := tx.Where("id IN ?", tagIDs).Find(&tags).Error; err != nil {
					return err
				}
				if err := tx.Model(project).Association("Tags").Append(&tags); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// Delete 在事务中软删除项目并清除其标签关联。
//
// 删除走软删除，记录仍在表里但不再被查询命中；标签关联是物理清除。
// id 不存在时不报错，返回 nil。
func (r *ProjectRepository) Delete(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		project := &model.Project{Base: model.Base{ID: id}}
		if err := tx.Model(project).Association("Tags").Clear(); err != nil {
			return err
		}
		return tx.Delete(project).Error
	})
}

// UpdateFeatured 单独切换首页推荐标记，不触碰其它列；id 不存在时不报错。
func (r *ProjectRepository) UpdateFeatured(id string, featured bool) error {
	return r.db.Model(&model.Project{}).Where("id = ?", id).Update("featured", featured).Error
}
