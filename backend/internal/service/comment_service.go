package service

import (
	"errors"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// CommentService 处理公开评论业务逻辑。
type CommentService struct {
	commentRepo *repository.CommentRepository
	postRepo    *repository.PostRepository
}

// NewCommentService 创建 CommentService 实例。
func NewCommentService(commentRepo *repository.CommentRepository, postRepo *repository.PostRepository) *CommentService {
	return &CommentService{commentRepo: commentRepo, postRepo: postRepo}
}

// ListByPost 返回指定文章的已审核评论。
func (s *CommentService) ListByPost(postID string) (*dto.CommentListResult, error) {
	comments, err := s.commentRepo.FindByPostID(postID)
	if err != nil {
		return nil, err
	}

	items := make([]dto.CommentItem, 0, len(comments))
	for _, c := range comments {
		items = append(items, toCommentItem(&c))
	}

	total := int64(len(items))
	return &dto.CommentListResult{List: items, Total: total}, nil
}

// ListByPostSlug 按 slug 查找文章并返回其已审核评论。
func (s *CommentService) ListByPostSlug(slug string) (*dto.CommentListResult, error) {
	post, err := s.postRepo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &dto.CommentListResult{List: []dto.CommentItem{}, Total: 0}, nil
		}
		return nil, err
	}
	return s.ListByPost(post.ID)
}

// Create 创建新评论（默认待审核）。
func (s *CommentService) Create(req dto.CreateCommentRequest) (*dto.CommentItem, error) {
	post, err := s.postRepo.FindByID(req.PostID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("post not found")
		}
		return nil, err
	}
	if post.Status != model.PostStatusPublished {
		return nil, fmt.Errorf("post not found")
	}

	comment := &model.Comment{
		PostID:     req.PostID,
		Author:     req.Author,
		Email:      req.Email,
		Content:    req.Content,
		IsApproved: false,
	}

	if err := s.commentRepo.Create(comment); err != nil {
		return nil, err
	}

	item := toCommentItem(comment)
	return &item, nil
}

func toCommentItem(c *model.Comment) dto.CommentItem {
	return dto.CommentItem{
		ID:        c.ID,
		PostID:    c.PostID,
		Author:    c.Author,
		Content:   c.Content,
		CreatedAt: c.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

// AdminCommentService 处理管理员评论管理业务逻辑。
type AdminCommentService struct {
	commentRepo *repository.CommentRepository
	postRepo    *repository.PostRepository
}

// NewAdminCommentService 创建 AdminCommentService 实例。
func NewAdminCommentService(commentRepo *repository.CommentRepository, postRepo *repository.PostRepository) *AdminCommentService {
	return &AdminCommentService{commentRepo: commentRepo, postRepo: postRepo}
}

// List 返回管理员评论列表。
func (s *AdminCommentService) List(req dto.AdminCommentListRequest) (*dto.AdminCommentPagination, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	comments, total, err := s.commentRepo.FindAllAdmin(repository.AdminCommentListQuery{
		PostID:   req.PostID,
		Approved: req.Approved,
		Search:   req.Search,
		Sort:     req.Sort,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminCommentItem, 0, len(comments))
	for _, c := range comments {
		postTitle := ""
		if post, err := s.postRepo.FindByID(c.PostID); err == nil {
			postTitle = post.Title
		}
		items = append(items, dto.AdminCommentItem{
			ID:         c.ID,
			PostID:     c.PostID,
			PostTitle:  postTitle,
			Author:     c.Author,
			Email:      c.Email,
			Content:    c.Content,
			IsApproved: c.IsApproved,
			CreatedAt:  c.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &dto.AdminCommentPagination{
		List:  items,
		Total: total,
		Page:  page,
		Size:  pageSize,
	}, nil
}

// Approve 审核通过评论。
func (s *AdminCommentService) Approve(id string) error {
	return s.commentRepo.Approve(id)
}

// Delete 删除评论。
func (s *AdminCommentService) Delete(id string) error {
	return s.commentRepo.Delete(id)
}

// CountPending 返回待审核评论数。
func (s *AdminCommentService) CountPending() (int64, error) {
	return s.commentRepo.CountPending()
}
