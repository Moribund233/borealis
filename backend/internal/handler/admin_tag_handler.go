package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminTagHandler 处理管理员标签管理 HTTP 请求。
type AdminTagHandler struct {
	tagService *service.AdminTagService
}

// NewAdminTagHandler 创建 AdminTagHandler 实例。
func NewAdminTagHandler(tagService *service.AdminTagService) *AdminTagHandler {
	return &AdminTagHandler{tagService: tagService}
}

// List 返回管理员标签列表。
func (h *AdminTagHandler) List(c *gin.Context) {
	var req dto.AdminTagListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "invalid query: "+err.Error())
		return
	}

	result, err := h.tagService.List(req)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OK(c, result)
}

// GetByID 按 ID 返回标签详情。
func (h *AdminTagHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	tag, err := h.tagService.GetByID(id)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	if tag == nil {
		response.NotFound(c, "tag not found")
		return
	}
	response.OK(c, tag)
}

// Create 创建标签。
func (h *AdminTagHandler) Create(c *gin.Context) {
	var req dto.CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	tag, err := h.tagService.Create(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, tag)
}

// Update 更新标签。
func (h *AdminTagHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	tag, err := h.tagService.Update(id, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if tag == nil {
		response.NotFound(c, "tag not found")
		return
	}
	response.OK(c, tag)
}

// Delete 删除标签。
func (h *AdminTagHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.tagService.Delete(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OKWithMessage(c, "tag deleted", nil)
}
