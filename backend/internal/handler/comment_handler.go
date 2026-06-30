package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// CommentHandler 处理公开评论 HTTP 请求。
type CommentHandler struct {
	commentService *service.CommentService
}

// NewCommentHandler 创建 CommentHandler 实例。
func NewCommentHandler(commentService *service.CommentService) *CommentHandler {
	return &CommentHandler{commentService: commentService}
}

// ListByPost 返回指定文章的评论（按 slug 查找）。
func (h *CommentHandler) ListByPost(c *gin.Context) {
	slug := c.Param("slug")
	result, err := h.commentService.ListByPostSlug(slug)
	if err != nil {
		handleInternalError(c, err, "failed to list comments")
		return
	}
	response.OK(c, result)
}

// Create 创建评论。
func (h *CommentHandler) Create(c *gin.Context) {
	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	item, err := h.commentService.Create(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, item)
}
