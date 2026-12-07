package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// TagRepository 封装标签数据访问。
type TagRepository struct {
	db *gorm.DB
}

// NewTagRepository 只保存连接，不验证表是否存在，也不发任何 SQL。
func NewTagRepository(db *gorm.DB) *TagRepository {
	return &TagRepository{db: db}
}

// FindAll 返回全部标签（软删除的除外），按 label 升序，不分页。
//
// 公开侧的分类色点由 ClassName 决定颜色，因此这里连 class_name 一起取出来给
// 上层映射；空 ClassName 是合法值，展示时会落默认色。没有标签时返回空切片。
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

// FindAllAdmin 查询后台标签列表，支持搜索与分页。
//
// Search 同时对标签名（label）与样式类名（class_name）做 LIKE 模糊匹配。
// 返回的 total 是筛选后、分页前的总数。sort 认 "newest" 与 "oldest"（按创建时间），
// 其余取值按标签名字母序升序。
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

// FindByLabel 按 label 精确匹配，label 有唯一索引所以最多一条。
//
// 查不到返回 gorm.ErrRecordNotFound；调用方通常只在创建/更新前的查重路径上用。
func (r *TagRepository) FindByLabel(label string) (*model.Tag, error) {
	var tag model.Tag
	if err := r.db.Where("label = ?", label).First(&tag).Error; err != nil {
		return nil, err
	}
	return &tag, nil
}

// Count 返回标签总数，按软删除过滤，与 FindAll 的口径一致。
func (r *TagRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Tag{}).Count(&count).Error
	return count, err
}

// FindByID 按主键查标签，查不到返回 gorm.ErrRecordNotFound。
//
// 已软删除的标签同样查不到；后台详情接口把这种情况翻译成 404。
func (r *TagRepository) FindByID(id string) (*model.Tag, error) {
	var tag model.Tag
	if err := r.db.Where("id = ?", id).First(&tag).Error; err != nil {
		return nil, err
	}
	return &tag, nil
}

// Create 插入一条标签，label 与 class_name 由调用方保证已就绪。
//
// label 有唯一索引，重复时返回 SQLite 的约束错误而非友好的业务错误；
// class_name 为空不会被拦截，展示层会落到默认颜色。
func (r *TagRepository) Create(tag *model.Tag) error {
	return r.db.Create(tag).Error
}

// Update 用传入实体整体覆盖已有标签（Save 语义：按主键全字段更新）。
// 只填要改的字段会把其余列写成零值，调用前需先读出完整记录。
func (r *TagRepository) Update(tag *model.Tag) error {
	return r.db.Save(tag).Error
}

// Delete 删除标签记录（软删除）。
//
// 只删标签本身，不动 post_tags / project_tags 中的关联行：连接未开启
// PRAGMA foreign_keys，建表语句里的 ON DELETE CASCADE 实际不生效，
// 因此删除后这些关联行会成为指向不存在标签的孤儿行——JOIN 查询时自然匹配不到，
// 展示不受影响，但会逐步累积，需要时得另行清理。
func (r *TagRepository) Delete(id string) error {
	return r.db.Delete(&model.Tag{}, "id = ?", id).Error
}

// ExistsByLabel 判断 label 是否已被占用，用于新建前的查重。
//
// 查重与插入之间没有事务，并发创建同名标签时仍可能撞唯一索引，最终由数据库约束
// 兜底。查库出错时返回 (false, err)，调用方要检查 err 而不是只看 bool。
func (r *TagRepository) ExistsByLabel(label string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Tag{}).Where("label = ?", label).Count(&count).Error
	return count > 0, err
}

// ExistsByLabelExceptID 是更新场景的查重：排除 id 自身后看 label 是否被别人占用。
//
// 不加这条排除，同一条记录保存时会把自己算成冲突。
func (r *TagRepository) ExistsByLabelExceptID(label, id string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Tag{}).Where("label = ? AND id != ?", label, id).Count(&count).Error
	return count > 0, err
}

// CountRefs 分别返回该标签被文章、项目引用的行数，供删除前判断能否安全移除。
//
// 两次 COUNT 不在同一事务里，极端并发下两数可能对应不同时刻。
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
