package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminCommentHandler 处理管理员评论管理 HTTP 请求。
type AdminCommentHandler struct {
	commentService *service.AdminCommentService
}

// NewAdminCommentHandler 创建 AdminCommentHandler 实例。
func NewAdminCommentHandler(commentService *service.AdminCommentService) *AdminCommentHandler {
	return &AdminCommentHandler{commentService: commentService}
}

// List 返回管理员评论列表。
func (h *AdminCommentHandler) List(c *gin.Context) {
	var req dto.AdminCommentListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	result, err := h.commentService.List(req)
	if err != nil {
		handleInternalError(c, err, "failed to list comments")
		return
	}
	response.OK(c, result)
}

// Approve 审核通过评论。
func (h *AdminCommentHandler) Approve(c *gin.Context) {
	id := c.Param("id")
	if err := h.commentService.Approve(id); err != nil {
		handleInternalError(c, err, "failed to approve comment")
		return
	}
	response.OKWithMessage(c, "comment approved", nil)
}

// Delete 删除评论。
func (h *AdminCommentHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.commentService.Delete(id); err != nil {
		handleInternalError(c, err, "failed to delete comment")
		return
	}
	response.OKWithMessage(c, "comment deleted", nil)
}
