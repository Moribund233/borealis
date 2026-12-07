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

// NewAdminTagHandler 绑定依赖并返回 AdminTagHandler 实例，自身不发起 IO。
func NewAdminTagHandler(tagService *service.AdminTagService) *AdminTagHandler {
	return &AdminTagHandler{tagService: tagService}
}

// List 返回后台标签分页列表；search 同时匹配 label 与 class_name，分页参数非法时按默认值处理。
func (h *AdminTagHandler) List(c *gin.Context) {
	var req dto.AdminTagListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	result, err := h.tagService.List(req)
	if err != nil {
		handleInternalError(c, err, "failed to list tags")
		return
	}
	response.OK(c, result)
}

// GetByID 按主键返回标签详情；不存在时返回 404 而非空对象。
func (h *AdminTagHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	tag, err := h.tagService.GetByID(id)
	if err != nil {
		handleInternalError(c, err, "failed to get tag")
		return
	}
	if tag == nil {
		response.NotFound(c, "tag not found")
		return
	}
	response.OK(c, tag)
}

// Create 新建标签，ClassName 为空时由 service 层生成默认样式类。
//
// 标签名（label）唯一，重复会作为业务错误按 400 返回。
func (h *AdminTagHandler) Create(c *gin.Context) {
	var req dto.CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	tag, err := h.tagService.Create(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, tag)
}

// Update 全量覆盖标签的 label、class_name 与 color。
//
// 未传字段会按零值落库（可能把颜色清空）；标签名与自己之外的标签重名时按 400 返回；
// id 不存在时返回 404。
func (h *AdminTagHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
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

// Delete 删除标签；被文章或项目引用时 service 会拒绝并返回引用条数，按 400 返回。
//
// 删除本身是软删除，但即使删成功，post_tags / project_tags 里的关联行仍会残留
// （SQLite 外键未启用，级联不生效），后续统计与列表可能出现指向已删标签的脏数据。
//
// 是软删除，文章上已挂的标签关联行不会被清掉（SQLite 外键未启用，级联不生效），
// 之后按该标签筛选文章时结果会与预期不符。
func (h *AdminTagHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.tagService.Delete(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OKWithMessage(c, "tag deleted", nil)
}
