package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// CommentHandler 处理公开评论 HTTP 请求。
type CommentHandler struct {
	commentService *service.CommentService
	settings       *service.SystemSettingsService
}

// NewCommentHandler 绑定依赖并返回 CommentHandler 实例，自身不发起 IO。
//
// settings 用于读取系统设置里的评论开关；传 nil 时视为开启。
func NewCommentHandler(commentService *service.CommentService, settings *service.SystemSettingsService) *CommentHandler {
	return &CommentHandler{commentService: commentService, settings: settings}
}

// commentsEnabled 读取评论开关；读不到配置时按开启处理，避免读库抖动关掉整个评论区。
func (h *CommentHandler) commentsEnabled() (bool, error) {
	if h.settings == nil {
		return true, nil
	}
	return h.settings.CommentsEnabled()
}

// ListByPost 按文章 slug 返回该文的已审核评论。
//
// 只返回 is_approved 为 true 的条目，因此条数通常少于后台列表；slug 不存在时
// 返回空列表与 200，而不是 404——公开评论区不需要区分"文章没有评论"和"文章不存在"。
// Total 是本次返回的条数，不是数据库里的评论总数。
//
// 后台关掉评论后同样返回空列表而不是报错：前端不必为"功能已关闭"单独写一套
// 渲染分支，评论区自然消失。
func (h *CommentHandler) ListByPost(c *gin.Context) {
	enabled, err := h.commentsEnabled()
	if err != nil {
		handleInternalError(c, err, "failed to read comments setting")
		return
	}
	if !enabled {
		response.OK(c, &dto.CommentListResult{List: []dto.CommentItem{}, Total: 0})
		return
	}

	slug := c.Param("slug")
	result, err := h.commentService.ListByPostSlug(slug)
	if err != nil {
		handleInternalError(c, err, "failed to list comments")
		return
	}
	response.OK(c, result)
}

// Create 提交一条新评论（POST /api/posts/:slug/comments 之外的公开入口）。
//
// 请求体字段由 dto.CreateCommentRequest 校验，校验失败返回 400 且错误信息直接
// 回传给客户端；业务错误（文章不存在或未发布）同样按 400 返回其文本。
// 创建成功后评论立即出现在公开评论区；后台可随后按文章退审或删除。
//
// 评论被后台关闭时返回 403 而不是静默丢弃：提交者需要知道这条评论不会被看到，
// 否则会以为提交成功、只是在等审核。
func (h *CommentHandler) Create(c *gin.Context) {
	enabled, err := h.commentsEnabled()
	if err != nil {
		handleInternalError(c, err, "failed to read comments setting")
		return
	}
	if !enabled {
		response.Error(c, http.StatusForbidden, "comments are disabled")
		return
	}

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
