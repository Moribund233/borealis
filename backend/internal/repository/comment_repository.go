package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// CommentRepository 封装评论数据访问。
type CommentRepository struct {
	db *gorm.DB
}

// NewCommentRepository 创建 CommentRepository 实例。
func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

// FindByPostID 查询指定文章的已审核评论，按创建时间升序。
func (r *CommentRepository) FindByPostID(postID string) ([]model.Comment, error) {
	var comments []model.Comment
	err := r.db.Where("post_id = ? AND is_approved = ?", postID, true).
		Order("created_at ASC").
		Find(&comments).Error
	return comments, err
}

// CountByPostID 返回指定文章的已审核评论数。
func (r *CommentRepository) CountByPostID(postID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Comment{}).
		Where("post_id = ? AND is_approved = ?", postID, true).
		Count(&count).Error
	return count, err
}

// Create 创建评论。
func (r *CommentRepository) Create(comment *model.Comment) error {
	return r.db.Create(comment).Error
}

// AdminListQuery 封装管理员评论列表筛选参数。
type AdminCommentListQuery struct {
	PostID   string
	Approved string // "true", "false", "" (all)
	Search   string
	Sort     string
	Page     int
	PageSize int
}

// FindAllAdmin 查询管理员评论列表。
func (r *CommentRepository) FindAllAdmin(q AdminCommentListQuery) ([]model.Comment, int64, error) {
	var comments []model.Comment
	var total int64

	query := r.db.Model(&model.Comment{})

	if q.PostID != "" {
		query = query.Where("post_id = ?", q.PostID)
	}
	switch q.Approved {
	case "true":
		query = query.Where("is_approved = ?", true)
	case "false":
		query = query.Where("is_approved = ?", false)
	}
	if q.Search != "" {
		like := "%" + q.Search + "%"
		query = query.Where("author LIKE ? OR content LIKE ?", like, like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := "created_at DESC"
	switch q.Sort {
	case "oldest":
		order = "created_at ASC"
	}

	offset := (q.Page - 1) * q.PageSize
	err := query.Order(order).Offset(offset).Limit(q.PageSize).Find(&comments).Error
	return comments, total, err
}

// FindByID 按 ID 查询评论。
func (r *CommentRepository) FindByID(id string) (*model.Comment, error) {
	var comment model.Comment
	if err := r.db.Where("id = ?", id).First(&comment).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}

// Approve 审核通过评论。
func (r *CommentRepository) Approve(id string) error {
	return r.db.Model(&model.Comment{}).Where("id = ?", id).Update("is_approved", true).Error
}

// Delete 删除评论。
func (r *CommentRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.Comment{}).Error
}

// CountPending 返回待审核评论数。
func (r *CommentRepository) CountPending() (int64, error) {
	var count int64
	err := r.db.Model(&model.Comment{}).Where("is_approved = ?", false).Count(&count).Error
	return count, err
}
