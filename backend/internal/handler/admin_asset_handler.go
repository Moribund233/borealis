package handler

import (
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/middleware"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminAssetHandler 处理管理员资源管理 HTTP 请求。
type AdminAssetHandler struct {
	assetService *service.AdminAssetService
}

// NewAdminAssetHandler 创建 AdminAssetHandler 实例。
func NewAdminAssetHandler(assetService *service.AdminAssetService) *AdminAssetHandler {
	return &AdminAssetHandler{assetService: assetService}
}

// Upload 处理文件上传请求，支持单文件与多文件。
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

	items, err := h.assetService.Upload(files, info.AdminID)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, items)
}

// List 返回管理员资源列表。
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

// Delete 删除资源。
func (h *AdminAssetHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.assetService.Delete(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OKWithMessage(c, "asset deleted", nil)
}
