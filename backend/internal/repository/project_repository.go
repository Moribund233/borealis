package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// ProjectRepository 封装项目数据访问。
type ProjectRepository struct {
	db *gorm.DB
}

// NewProjectRepository 创建 ProjectRepository 实例。
func NewProjectRepository(db *gorm.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

// FindAll 查询项目列表，支持按语言或标签筛选。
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

// FindBySlug 按 slug 查询项目详情。
func (r *ProjectRepository) FindBySlug(slug string) (*model.Project, error) {
	var project model.Project
	if err := r.db.Preload("Tags").Where("slug = ?", slug).First(&project).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

// FindFeatured 查询特色项目。
func (r *ProjectRepository) FindFeatured() (*model.Project, error) {
	var project model.Project
	if err := r.db.Preload("Tags").Where("featured = ?", true).Order("updated_at DESC").First(&project).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

// ExistsBySlug 检查 slug 是否已存在。
func (r *ProjectRepository) ExistsBySlug(slug string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Project{}).Where("slug = ?", slug).Count(&count).Error
	return count > 0, err
}

// Count 返回项目总数。
func (r *ProjectRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Project{}).Count(&count).Error
	return count, err
}

// CountFeatured 返回 Featured 项目数量。
func (r *ProjectRepository) CountFeatured() (int64, error) {
	var count int64
	err := r.db.Model(&model.Project{}).Where("featured = ?", true).Count(&count).Error
	return count, err
}

// FindRecentUpdated 返回最近更新的项目列表，按 updated_at 倒序。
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

// FindAllAdmin 查询管理员项目列表，支持搜索、语言、Featured、标签筛选与分页。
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

// Create 创建项目并关联标签。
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

// Update 更新项目并重新关联标签。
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

// Delete 删除项目及其标签关联。
func (r *ProjectRepository) Delete(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		project := &model.Project{Base: model.Base{ID: id}}
		if err := tx.Model(project).Association("Tags").Clear(); err != nil {
			return err
		}
		return tx.Delete(project).Error
	})
}

// UpdateFeatured 更新项目 Featured 状态。
func (r *ProjectRepository) UpdateFeatured(id string, featured bool) error {
	return r.db.Model(&model.Project{}).Where("id = ?", id).Update("featured", featured).Error
}
