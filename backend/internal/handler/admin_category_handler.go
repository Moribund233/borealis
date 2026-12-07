package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminCategoryHandler 处理管理员分类管理 HTTP 请求。
type AdminCategoryHandler struct {
	categoryService *service.AdminCategoryService
}

// NewAdminCategoryHandler 绑定依赖并返回 AdminCategoryHandler 实例，自身不发起 IO。
func NewAdminCategoryHandler(categoryService *service.AdminCategoryService) *AdminCategoryHandler {
	return &AdminCategoryHandler{categoryService: categoryService}
}

// List 返回后台分类分页列表；search 匹配 label，分页参数非法时按默认值处理。
func (h *AdminCategoryHandler) List(c *gin.Context) {
	var req dto.AdminCategoryListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	result, err := h.categoryService.List(req)
	if err != nil {
		handleInternalError(c, err, "failed to list categories")
		return
	}
	response.OK(c, result)
}

// GetByID 按主键返回分类详情；不存在时返回 404 而非空对象。
func (h *AdminCategoryHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	category, err := h.categoryService.GetByID(id)
	if err != nil {
		handleInternalError(c, err, "failed to get category")
		return
	}
	if category == nil {
		response.NotFound(c, "category not found")
		return
	}
	response.OK(c, category)
}

// Create 新建分类，label 重复时按 400 返回业务错误。
func (h *AdminCategoryHandler) Create(c *gin.Context) {
	var req dto.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	category, err := h.categoryService.Create(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, category)
}

// Update 全量覆盖分类的 label、color 与 is_new。
//
// 未传字段会按零值落库（可能把颜色清空）；分类名与其它分类重名时按 400 返回；
// id 不存在时返回 404。
func (h *AdminCategoryHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	category, err := h.categoryService.Update(id, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if category == nil {
		response.NotFound(c, "category not found")
		return
	}
	response.OK(c, category)
}

// Delete 删除分类；仍有文章挂在该分类下时 service 会拒绝并返回条数，按 400 返回。
func (h *AdminCategoryHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.categoryService.Delete(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OKWithMessage(c, "category deleted", nil)
}
