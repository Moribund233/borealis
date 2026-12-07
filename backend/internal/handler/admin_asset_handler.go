package handler

import (
	"errors"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/middleware"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
	"gorm.io/gorm"
)

// AdminAssetHandler 处理管理员资源管理 HTTP 请求。
type AdminAssetHandler struct {
	assetService *service.AdminAssetService
}

// NewAdminAssetHandler 绑定依赖并返回 AdminAssetHandler 实例，自身不发起 IO。
func NewAdminAssetHandler(assetService *service.AdminAssetService) *AdminAssetHandler {
	return &AdminAssetHandler{assetService: assetService}
}

// Upload 接收 multipart 表单上传，支持多文件与单文件两种字段写法。
//
// 优先取 `files` 与 `file` 两个字段里的全部文件；两者都为空时再退回单文件读取，
// 因此一次请求可以混合提交。部分文件失败时整体返回 400，但**已成功写入磁盘的
// 文件不会回滚**。返回的 DTO 列表只包含本次成功的资源。
//
// 可选的表单字段 kind 指定用途（general / wallpaper），留空按 general 处理。
// 用途放在表单里而不是 query 里，是为了让一次上传的文件与用途在同一个请求体内，
// 不必担心 multipart 与 query 拼接时的转义问题。
func (h *AdminAssetHandler) Upload(c *gin.Context) {
	info, ok := middleware.GetAuthInfo(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		response.BadRequest(c, "invalid multipart form: "+err.Error())
		return
	}

	var files []*multipart.FileHeader
	if form.File != nil {
		files = append(files, form.File["files"]...)
		if len(form.File["file"]) > 0 {
			files = append(files, form.File["file"]...)
		}
	}
	if len(files) == 0 {
		// 也兼容单个文件字段
		single, err := c.FormFile("file")
		if err != nil {
			response.BadRequest(c, "no file uploaded")
			return
		}
		files = append(files, single)
	}

	items, err := h.assetService.Upload(files, info.AdminID, model.AssetKind(c.PostForm("kind")))
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, items)
}

// List 返回后台资源分页列表；search 与 mime_type 为可选筛选条件。
//
// mime_type 是精确匹配，需传完整类型串（含 charset 等参数），前缀不会命中。
func (h *AdminAssetHandler) List(c *gin.Context) {
	var req dto.AdminAssetListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "invalid query: "+err.Error())
		return
	}

	result, err := h.assetService.List(req)
	if err != nil {
		handleInternalError(c, err, "failed to list assets")
		return
	}
	response.OK(c, result)
}

// Delete 删除资源记录与磁盘文件。
//
// service 层会先删文件再删记录，删文件失败被忽略；查不到记录时按 400 返回。
func (h *AdminAssetHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.assetService.Delete(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OKWithMessage(c, "asset deleted", nil)
}

// Update 修改资源用途（PUT /api/admin/assets/:id）。
//
// 只允许改 kind：文件名与 URL 由上传流程决定，改它们会让磁盘文件与记录脱节。
// 非法 kind 按 400 返回；资源不存在按 404 返回，两者语义不同不能混。
func (h *AdminAssetHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.AdminAssetUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	item, err := h.assetService.UpdateKind(id, model.AssetKind(req.Kind))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "asset not found")
			return
		}
		// 非法 kind 属于客户端参数问题
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, item)
}

// Refs 反查某个资源被哪些文章、项目或站点配置引用（GET /api/admin/assets/:id/refs）。
//
// 供删除前的二次确认使用：结果非空时前端应当提示"这张图仍被 N 处使用"，
// 而不是删完让历史文章的封面静默失效。资源不存在返回 404，与"存在但没人用"
// （200 + 空列表）区分开。
func (h *AdminAssetHandler) Refs(c *gin.Context) {
	id := c.Param("id")
	refs, err := h.assetService.GetRefs(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "asset not found")
			return
		}
		handleInternalError(c, err, "failed to query asset references")
		return
	}
	response.OK(c, refs)
}
