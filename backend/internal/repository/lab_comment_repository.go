package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// LabCommentRepository 封装实验室气泡评论的数据访问。
type LabCommentRepository struct {
	db *gorm.DB
}

// NewLabCommentRepository 只保存连接，不验证表是否存在，也不发任何 SQL。
func NewLabCommentRepository(db *gorm.DB) *LabCommentRepository {
	return &LabCommentRepository{db: db}
}

// Create 插入一条气泡评论。软删除字段由模型基类负责，调用方不需要填。
func (r *LabCommentRepository) Create(comment *model.LabComment) error {
	return r.db.Create(comment).Error
}

// FindRecentBySlug 按 slug 取最近 limit 条评论，按时间倒序。
//
// 数据库侧倒序 + LIMIT 才能用上 (slug, created_at DESC) 索引；展示顺序由
// service 反转成时间正序，气泡层就不需要再排一次。
func (r *LabCommentRepository) FindRecentBySlug(slug string, limit int) ([]model.LabComment, error) {
	var comments []model.LabComment
	err := r.db.Where("slug = ?", slug).
		Order("created_at DESC").
		Limit(limit).
		Find(&comments).Error
	return comments, err
}

// AdminLabCommentListQuery 封装后台气泡评论的筛选参数。
type AdminLabCommentListQuery struct {
	Slug     string
	Search   string
	Page     int
	PageSize int
}

// FindAllAdmin 查询后台气泡评论列表，支持按 slug 与关键词筛选、分页，按时间倒序。
func (r *LabCommentRepository) FindAllAdmin(q AdminLabCommentListQuery) ([]model.LabComment, int64, error) {
	var comments []model.LabComment
	var total int64
	query := r.db.Model(&model.LabComment{})
	if q.Slug != "" {
		query = query.Where("slug = ?", q.Slug)
	}
	if q.Search != "" {
		like := "%" + q.Search + "%"
		query = query.Where("author LIKE ? OR content LIKE ?", like, like)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := query.Order("created_at DESC").
		Offset((q.Page - 1) * q.PageSize).
		Limit(q.PageSize).
		Find(&comments).Error
	return comments, total, err
}

// Delete 软删除一条气泡评论。id 不存在时返回 nil，调用方无法据此判断存在性。
func (r *LabCommentRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.LabComment{}).Error
}
