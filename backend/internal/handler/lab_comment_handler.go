package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// LabCommentHandler 处理实验室气泡评论的公开 HTTP 请求。
type LabCommentHandler struct {
	commentService *service.LabCommentService
}

// NewLabCommentHandler 绑定依赖并返回实例，自身不发起 IO。
func NewLabCommentHandler(commentService *service.LabCommentService) *LabCommentHandler {
	return &LabCommentHandler{commentService: commentService}
}

// List 返回某应用最近的气泡评论（GET /api/lab/comments?slug=x）。
//
// 未启用或不存在的 slug 返回空列表，和公开应用列表的口径一致。
func (h *LabCommentHandler) List(c *gin.Context) {
	result, err := h.commentService.List(c.Query("slug"))
	if err != nil {
		handleInternalError(c, err, "failed to list lab comments")
		return
	}
	response.OK(c, result)
}

// Create 提交一条气泡评论（POST /api/lab/comments）。
//
// 评论立即公开，没有审核阶段；目标应用不存在或未启用时返回 404，
// 故意外界无法通过留言接口探测未上线的应用。
func (h *LabCommentHandler) Create(c *gin.Context) {
	var req dto.CreateLabCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	item, err := h.commentService.Create(req)
	if err != nil {
		if errors.Is(err, service.ErrLabCommentAppNotFound) {
			response.Error(c, http.StatusNotFound, "lab app not found")
			return
		}
		handleInternalError(c, err, "failed to create lab comment")
		return
	}
	response.OK(c, item)
}

// AdminList 返回后台气泡评论分页列表（GET /api/admin/lab/comments）。
func (h *LabCommentHandler) AdminList(c *gin.Context) {
	var req dto.AdminLabCommentListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		handleBadRequest(c, err)
		return
	}
	result, err := h.commentService.AdminList(req)
	if err != nil {
		handleInternalError(c, err, "failed to list lab comments")
		return
	}
	response.OK(c, result)
}

// AdminDelete 软删除一条气泡评论（DELETE /api/admin/lab/comments/:id）。
func (h *LabCommentHandler) AdminDelete(c *gin.Context) {
	if err := h.commentService.Delete(c.Param("id")); err != nil {
		handleInternalError(c, err, "failed to delete lab comment")
		return
	}
	response.OKWithMessage(c, "lab comment deleted", nil)
}
