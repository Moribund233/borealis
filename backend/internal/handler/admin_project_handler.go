package handler

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminProjectHandler 处理管理员项目管理 HTTP 请求。
type AdminProjectHandler struct {
	projectService *service.AdminProjectService
}

// NewAdminProjectHandler 绑定依赖并返回 AdminProjectHandler 实例，自身不发起 IO。
func NewAdminProjectHandler(projectService *service.AdminProjectService) *AdminProjectHandler {
	return &AdminProjectHandler{projectService: projectService}
}

// List 返回管理员项目分页列表，筛选与排序参数都在 query 里。
//
// 分页参数非法时由 service 归一化成默认值（第 1 页、每页 10 条），不会因为
// page=0 就报错；只有查询参数类型错误（如 page=abc）才走 400。
func (h *AdminProjectHandler) List(c *gin.Context) {
	var req dto.AdminProjectListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	result, err := h.projectService.List(req)
	if err != nil {
		handleInternalError(c, err, "failed to list projects")
		return
	}
	response.OK(c, result)
}

// GetByID 按主键返回后台项目详情；不存在时返回 404 而非空对象。
func (h *AdminProjectHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	project, err := h.projectService.GetByID(id)
	if err != nil {
		handleInternalError(c, err, "failed to get project")
		return
	}
	if project == nil {
		response.NotFound(c, "project not found")
		return
	}
	response.OK(c, project)
}

// Create 创建项目；请求体校验失败 400，业务错误（如 slug 冲突）也按 400 返回并透传文案，成功返回 200 与项目实体。
func (h *AdminProjectHandler) Create(c *gin.Context) {
	var req dto.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	project, err := h.projectService.Create(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, project)
}

// Update 整体覆盖式更新项目：请求体里的字段会替换原值，未传的字段按零值处理。
//
// id 不存在时返回 404（service 给出 nil），slug 冲突等业务错误按 400 返回。
func (h *AdminProjectHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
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

// Delete 软删除项目并清除其标签关联；id 不存在也返回成功，客户端不能靠它判断存在性。
func (h *AdminProjectHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.projectService.Delete(id); err != nil {
		handleInternalError(c, err, "failed to delete project")
		return
	}
	response.OKWithMessage(c, "project deleted", nil)
}

// Feature 把项目标为首页推荐；项目没有草稿态，标记后立即在前台可见。
func (h *AdminProjectHandler) Feature(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.projectService.Feature(id, true) })
}

// Unfeature 取消推荐标记；与 Feature 一样，id 不存在也算成功。
func (h *AdminProjectHandler) Unfeature(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.projectService.Feature(id, false) })
}

// Batch 对多个项目执行同一个动作（POST /api/admin/projects/batch）。
//
// 与文章批量接口同构：逐条执行、不保证原子性，200 + 明细返回。项目可选动作为
// feature/unfeature/delete（项目没有发布状态，传 publish 会被 400 拒绝）。
func (h *AdminProjectHandler) Batch(c *gin.Context) {
	var req dto.AdminBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}
	if len(req.IDs) > dto.BatchMaxIDs {
		response.BadRequest(c, fmt.Sprintf("too many ids: at most %d per request", dto.BatchMaxIDs))
		return
	}

	result, err := h.projectService.Batch(req.Action, req.IDs)
	if err != nil {
		handleInternalError(c, err, "failed to batch update projects")
		return
	}
	response.OK(c, result)
}

type projectBoolAction func(string) error

func (h *AdminProjectHandler) updateBool(c *gin.Context, action projectBoolAction) {
	id := c.Param("id")
	if err := action(id); err != nil {
		handleInternalError(c, err, "failed to update project")
		return
	}
	response.OKWithMessage(c, "ok", nil)
}
