package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/middleware"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminCommentHandler 处理管理员评论管理 HTTP 请求。
type AdminCommentHandler struct {
	commentService *service.AdminCommentService
}

// NewAdminCommentHandler 绑定依赖并返回 AdminCommentHandler 实例，自身不发起 IO。
func NewAdminCommentHandler(commentService *service.AdminCommentService) *AdminCommentHandler {
	return &AdminCommentHandler{commentService: commentService}
}

// List 返回后台评论分页列表；post_id、approved、search、sort 都是可选筛选条件。
//
// approved 只认 "true"/"false"，其它值（含空串）表示不限。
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

// Approve 把评论标记为审核通过，之后它才会出现在公开文章页。
//
// 幂等：重复审核同一条评论不会报错；id 不存在也返回成功。
func (h *AdminCommentHandler) Approve(c *gin.Context) {
	id := c.Param("id")
	if err := h.commentService.Approve(id); err != nil {
		handleInternalError(c, err, "failed to approve comment")
		return
	}
	response.OKWithMessage(c, "comment approved", nil)
}

// Reject 把评论退回未审核状态，使其从公开评论区消失（POST /api/admin/comments/:id/reject）。
//
// 与 Approve 互逆，用于纠正误审，或让一条评论保持不公开但保留记录。
// 幂等：重复退回不报错，id 不存在也返回成功。
func (h *AdminCommentHandler) Reject(c *gin.Context) {
	id := c.Param("id")
	if err := h.commentService.Reject(id); err != nil {
		handleInternalError(c, err, "failed to reject comment")
		return
	}
	response.OKWithMessage(c, "comment rejected", nil)
}

// Delete 软删除评论；已删除的评论不再出现在任何列表里，但记录仍在表中。
//
// id 不存在时同样返回成功，客户端不能靠它判断评论是否真实存在。
func (h *AdminCommentHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.commentService.Delete(id); err != nil {
		handleInternalError(c, err, "failed to delete comment")
		return
	}
	response.OKWithMessage(c, "comment deleted", nil)
}

// Reply 以站长身份回复评论（POST /api/admin/comments/:id/reply）。
//
// 作者名取自认证上下文而不是请求体，因此访客无法通过公开接口伪造站长标识。
func (h *AdminCommentHandler) Reply(c *gin.Context) {
	info, ok := middleware.GetAuthInfo(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.CreateAdminCommentReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	item, err := h.commentService.Reply(c.Param("id"), info.Username, req.Content)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, item)
}
