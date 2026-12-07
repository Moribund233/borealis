package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// CategoryRepository 封装分类数据访问。
type CategoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository 只保存连接，不验证表是否存在，也不发任何 SQL。
func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// FindAll 返回全部分类，按 label 升序排列，不分页也不过滤。
//
// 结果切片由 GORM 新建，调用方可以随意修改；没有数据时是长度为 0 的非 nil 切片。
// 排序用数据库默认的字符串比较，中文 label 按字节序排，不是拼音序。
func (r *CategoryRepository) FindAll() ([]model.Category, error) {
	var categories []model.Category
	err := r.db.Order("label ASC").Find(&categories).Error
	return categories, err
}

// FindByLabel 按 label 精确查分类，label 有唯一约束所以最多命中一条。
//
// 查不到返回 gorm.ErrRecordNotFound；字符串比较沿用 SQLite 默认语义，大小写敏感。
func (r *CategoryRepository) FindByLabel(label string) (*model.Category, error) {
	var category model.Category
	if err := r.db.Where("label = ?", label).First(&category).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

// FindByID 按主键查分类，不存在时返回 gorm.ErrRecordNotFound。
func (r *CategoryRepository) FindByID(id string) (*model.Category, error) {
	var category model.Category
	if err := r.db.Where("id = ?", id).First(&category).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

// ExistsByLabel 判断 label 是否已被占用（软删除的不算）。
func (r *CategoryRepository) ExistsByLabel(label string) (bool, error) {
	return r.ExistsByLabelExceptID(label, "")
}

// ExistsByLabelExceptID 判断 label 是否被排除指定 ID 之外的分类占用。
//
// 改名时把自己的旧 label 当成"重名"会挡住保存，因此排除自身；exceptID 为空
// 表示不排除任何行（即 ExistsByLabel 的语义）。
func (r *CategoryRepository) ExistsByLabelExceptID(label, exceptID string) (bool, error) {
	var count int64
	query := r.db.Model(&model.Category{}).Where("label = ?", label)
	if exceptID != "" {
		query = query.Where("id <> ?", exceptID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// Create 新建分类，主键由 Base 的 BeforeCreate 生成；label 冲突时由数据库唯一
// 索引报错，仓库层不预检，判定交给 service。
func (r *CategoryRepository) Create(category *model.Category) (*model.Category, error) {
	if err := r.db.Create(category).Error; err != nil {
		return nil, err
	}
	return category, nil
}

// Update 全量覆盖分类的 label、color、count 与 is_new。
func (r *CategoryRepository) Update(category *model.Category) error {
	return r.db.Save(category).Error
}

// Delete 软删除分类；id 不存在时 GORM 不报错。
func (r *CategoryRepository) Delete(id string) error {
	return r.db.Delete(&model.Category{}, "id = ?", id).Error
}

// CategoryAdminListQuery 封装管理员分类列表筛选参数。
type CategoryAdminListQuery struct {
	Search   string
	Sort     string
	Page     int
	PageSize int
}

// FindAllAdmin 查询后台分类列表，支持搜索与分页。
//
// 与标签一致：Search 对 label 做 LIKE 模糊匹配，返回的 total 是筛选后、分页前的
// 总数。sort 认 "newest" 与 "oldest"（按创建时间），其余取值按 label 升序。
func (r *CategoryRepository) FindAllAdmin(q CategoryAdminListQuery) ([]model.Category, int64, error) {
	var categories []model.Category
	var total int64

	query := r.db.Model(&model.Category{})
	if q.Search != "" {
		query = query.Where("label LIKE ?", "%"+q.Search+"%")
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

	page := q.Page
	if page <= 0 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	err := query.Order(order).Offset((page - 1) * pageSize).Limit(pageSize).Find(&categories).Error
	return categories, total, err
}

// CountPosts 统计仍挂在该分类下的文章数（软删除的不计入）。
//
// 删除分类前的护栏：SQLite 默认不启用外键，分类行没了文章上的 category_id 会
// 变成悬空引用，前台按分类筛选就会指向一个不存在的分类。
func (r *CategoryRepository) CountPosts(categoryID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Post{}).Where("category_id = ?", categoryID).Count(&count).Error
	return count, err
}

// Count 返回分类总数（软删除的不计入），仪表盘直接用它展示。
//
// 这是实时 COUNT，与 model.Category 上冗余的 count 字段无关——那是"该分类下文章数"，
// 由其他流程维护。
func (r *CategoryRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Category{}).Count(&count).Error
	return count, err
}
