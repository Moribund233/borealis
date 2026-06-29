package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminPostHandler 处理管理员文章管理 HTTP 请求。
type AdminPostHandler struct {
	postService *service.AdminPostService
}

// NewAdminPostHandler 创建 AdminPostHandler 实例。
func NewAdminPostHandler(postService *service.AdminPostService) *AdminPostHandler {
	return &AdminPostHandler{postService: postService}
}

// List 返回管理员文章列表。
func (h *AdminPostHandler) List(c *gin.Context) {
	var req dto.AdminPostListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "invalid query: "+err.Error())
		return
	}

	result, err := h.postService.List(req)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OK(c, result)
}

// GetByID 按 ID 返回文章详情。
func (h *AdminPostHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	post, err := h.postService.GetByID(id)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	if post == nil {
		response.NotFound(c, "post not found")
		return
	}
	response.OK(c, post)
}

// Create 创建文章。
func (h *AdminPostHandler) Create(c *gin.Context) {
	var req dto.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	post, err := h.postService.Create(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, post)
}

// Update 更新文章。
func (h *AdminPostHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	post, err := h.postService.Update(id, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if post == nil {
		response.NotFound(c, "post not found")
		return
	}
	response.OK(c, post)
}

// Delete 删除文章。
func (h *AdminPostHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.postService.Delete(id); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OKWithMessage(c, "post deleted", nil)
}

// Publish 发布文章。
func (h *AdminPostHandler) Publish(c *gin.Context) {
	h.updateStatus(c, h.postService.Publish)
}

// Unpublish 下线文章。
func (h *AdminPostHandler) Unpublish(c *gin.Context) {
	h.updateStatus(c, h.postService.Unpublish)
}

// Feature 设置文章为 Featured。
func (h *AdminPostHandler) Feature(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.postService.Feature(id, true) })
}

// Unfeature 取消文章 Featured。
func (h *AdminPostHandler) Unfeature(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.postService.Feature(id, false) })
}

// Pin 置顶文章。
func (h *AdminPostHandler) Pin(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.postService.Pin(id, true) })
}

// Unpin 取消置顶。
func (h *AdminPostHandler) Unpin(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.postService.Pin(id, false) })
}

type statusAction func(string) error
type boolAction func(string) error

func (h *AdminPostHandler) updateStatus(c *gin.Context, action statusAction) {
	id := c.Param("id")
	if err := action(id); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OKWithMessage(c, "ok", nil)
}

func (h *AdminPostHandler) updateBool(c *gin.Context, action boolAction) {
	id := c.Param("id")
	if err := action(id); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OKWithMessage(c, "ok", nil)
}
