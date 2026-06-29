package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// TagRepository 封装标签数据访问。
type TagRepository struct {
	db *gorm.DB
}

// NewTagRepository 创建 TagRepository 实例。
func NewTagRepository(db *gorm.DB) *TagRepository {
	return &TagRepository{db: db}
}

// FindAll 查询所有标签。
func (r *TagRepository) FindAll() ([]model.Tag, error) {
	var tags []model.Tag
	err := r.db.Order("label ASC").Find(&tags).Error
	return tags, err
}

// TagAdminListQuery 封装管理员标签列表筛选参数。
type TagAdminListQuery struct {
	Search   string
	Sort     string
	Page     int
	PageSize int
}

// FindAllAdmin 查询管理员标签列表，支持搜索与分页。
func (r *TagRepository) FindAllAdmin(q TagAdminListQuery) ([]model.Tag, int64, error) {
	var tags []model.Tag
	var total int64

	query := r.db.Model(&model.Tag{})
	if q.Search != "" {
		like := "%" + q.Search + "%"
		query = query.Where("label LIKE ? OR class_name LIKE ?", like, like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := "label ASC"
	switch q.Sort {
	case "newest":
		order = "created_at DESC"
	case "oldest":
		order = "created_at ASC"
	}

	offset := (q.Page - 1) * q.PageSize
	err := query.Order(order).Offset(offset).Limit(q.PageSize).Find(&tags).Error
	return tags, total, err
}

// FindByLabel 按名称查询标签。
func (r *TagRepository) FindByLabel(label string) (*model.Tag, error) {
	var tag model.Tag
	if err := r.db.Where("label = ?", label).First(&tag).Error; err != nil {
		return nil, err
	}
	return &tag, nil
}

// Count 返回标签总数。
func (r *TagRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Tag{}).Count(&count).Error
	return count, err
}

// FindByID 按 ID 查询标签。
func (r *TagRepository) FindByID(id string) (*model.Tag, error) {
	var tag model.Tag
	if err := r.db.Where("id = ?", id).First(&tag).Error; err != nil {
		return nil, err
	}
	return &tag, nil
}

// Create 创建标签。
func (r *TagRepository) Create(tag *model.Tag) error {
	return r.db.Create(tag).Error
}

// Update 更新标签。
func (r *TagRepository) Update(tag *model.Tag) error {
	return r.db.Save(tag).Error
}

// Delete 删除标签。
func (r *TagRepository) Delete(id string) error {
	return r.db.Delete(&model.Tag{}, "id = ?", id).Error
}

// ExistsByLabel 检查指定标签名是否已存在（用于创建/更新时唯一性校验）。
func (r *TagRepository) ExistsByLabel(label string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Tag{}).Where("label = ?", label).Count(&count).Error
	return count > 0, err
}

// ExistsByLabelExceptID 检查除指定 ID 外是否已存在相同标签名。
func (r *TagRepository) ExistsByLabelExceptID(label, id string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Tag{}).Where("label = ? AND id != ?", label, id).Count(&count).Error
	return count > 0, err
}

// CountRefs 返回标签被文章和项目引用的数量。
func (r *TagRepository) CountRefs(id string) (int64, int64, error) {
	var postCount int64
	var projectCount int64

	if err := r.db.Table("post_tags").Where("tag_id = ?", id).Count(&postCount).Error; err != nil {
		return 0, 0, err
	}
	if err := r.db.Table("project_tags").Where("tag_id = ?", id).Count(&projectCount).Error; err != nil {
		return 0, 0, err
	}

	return postCount, projectCount, nil
}
