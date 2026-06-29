package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminProjectHandler 处理管理员项目管理 HTTP 请求。
type AdminProjectHandler struct {
	projectService *service.AdminProjectService
}

// NewAdminProjectHandler 创建 AdminProjectHandler 实例。
func NewAdminProjectHandler(projectService *service.AdminProjectService) *AdminProjectHandler {
	return &AdminProjectHandler{projectService: projectService}
}

// List 返回管理员项目列表。
func (h *AdminProjectHandler) List(c *gin.Context) {
	var req dto.AdminProjectListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "invalid query: "+err.Error())
		return
	}

	result, err := h.projectService.List(req)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OK(c, result)
}

// GetByID 按 ID 返回项目详情。
func (h *AdminProjectHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	project, err := h.projectService.GetByID(id)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	if project == nil {
		response.NotFound(c, "project not found")
		return
	}
	response.OK(c, project)
}

// Create 创建项目。
func (h *AdminProjectHandler) Create(c *gin.Context) {
	var req dto.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	project, err := h.projectService.Create(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, project)
}

// Update 更新项目。
func (h *AdminProjectHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	project, err := h.projectService.Update(id, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if project == nil {
		response.NotFound(c, "project not found")
		return
	}
	response.OK(c, project)
}

// Delete 删除项目。
func (h *AdminProjectHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.projectService.Delete(id); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OKWithMessage(c, "project deleted", nil)
}

// Feature 设置项目为 Featured。
func (h *AdminProjectHandler) Feature(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.projectService.Feature(id, true) })
}

// Unfeature 取消项目 Featured。
func (h *AdminProjectHandler) Unfeature(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.projectService.Feature(id, false) })
}

type projectBoolAction func(string) error

func (h *AdminProjectHandler) updateBool(c *gin.Context, action projectBoolAction) {
	id := c.Param("id")
	if err := action(id); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OKWithMessage(c, "ok", nil)
}
