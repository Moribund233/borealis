package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// CommentRepository 封装评论数据访问。
type CommentRepository struct {
	db *gorm.DB
}

// NewCommentRepository 只保存连接，不验证表是否存在，也不发任何 SQL。
func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

// FindByPostID 返回指定文章已审核的评论，按创建时间升序，不分页。
//
// 未审核与软删除的评论都不会出现；文章不存在时返回空切片而非错误。
func (r *CommentRepository) FindByPostID(postID string) ([]model.Comment, error) {
	var comments []model.Comment
	err := r.db.Where("post_id = ? AND is_approved = ?", postID, true).
		Order("created_at ASC").
		Find(&comments).Error
	return comments, err
}

// CountByPostID 统计某篇文章下已审核评论数，未审核与已软删除的都不计入。
//
// 与 FindByPostID 用同一组条件，两者数字应当保持一致。
func (r *CommentRepository) CountByPostID(postID string) (int64, error) {
	var count int64
	err := r.db.Model(&model.Comment{}).
		Where("post_id = ? AND is_approved = ?", postID, true).
		Count(&count).Error
	return count, err
}

// Create 插入一条评论记录，新评论的审核状态由调用方写入（service 层固定为待审核）。
//
// post_id 指向不存在的文章不会被数据库拦住——外键约束未启用，这里也不做存在性校验。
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

// FindAllAdmin 查询后台评论列表，支持按文章、审核状态、关键词筛选与分页。
//
// 返回的 total 是筛选后、分页前的总数。Approved 取 "true"/"false" 时按 is_approved
// 过滤，空串表示两种状态都返回——因此后台列表默认会带出未审核评论。
// Search 同时匹配昵称（author）与正文。sort 只认 "oldest"，其余按创建时间倒序。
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

// FindByID 按主键查评论，含未审核的；已软删除的查不到并返回 gorm.ErrRecordNotFound。
//
// 后台审核流程靠它拿到当前状态再决定是否变更。
func (r *CommentRepository) FindByID(id string) (*model.Comment, error) {
	var comment model.Comment
	if err := r.db.Where("id = ?", id).First(&comment).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}

// Approve 把评论标记为审核通过，使其出现在公开评论区。
//
// 幂等：对已通过的评论重复调用不报错。id 不存在时影响 0 行、返回 nil，
// 调用方不能靠 error 判断评论是否存在。
func (r *CommentRepository) Approve(id string) error {
	return r.db.Model(&model.Comment{}).Where("id = ?", id).Update("is_approved", true).Error
}

// Reject 把评论退回未通过状态，使其不再出现在公开评论区。
//
// 与 Approve 对称：幂等，id 不存在时影响 0 行、返回 nil。软删除的评论不在
// 更新范围内——已删除的记录不该被"撤销"复活。
func (r *CommentRepository) Reject(id string) error {
	return r.db.Model(&model.Comment{}).Where("id = ?", id).Update("is_approved", false).Error
}

// Delete 软删除评论。
//
// 记录仍留在表里但不再被后续查询命中，统计数据（如 CountPending）也随之不再计入。
// id 不存在时返回 nil。
func (r *CommentRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.Comment{}).Error
}

// CountPending 统计待审核评论数，即 is_approved 仍为 false 且未软删除的行。
//
// 后台待办角标和仪表盘都用它，所以这里只计数不加载内容；没有待审核评论时返回 0。
func (r *CommentRepository) CountPending() (int64, error) {
	var count int64
	err := r.db.Model(&model.Comment{}).Where("is_approved = ?", false).Count(&count).Error
	return count, err
}
