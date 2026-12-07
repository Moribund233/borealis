package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AssetHandler 处理公开资源访问请求。
type AssetHandler struct {
	assetService *service.AdminAssetService
}

// NewAssetHandler 绑定依赖并返回 AssetHandler 实例，自身不发起 IO。
func NewAssetHandler(assetService *service.AdminAssetService) *AssetHandler {
	return &AssetHandler{assetService: assetService}
}

// Serve 按 file_key 返回资源文件内容（GET /api/assets/:file_key）。
//
// 所有失败情形——file_key 为空、查不到记录、URL 反推不出本地路径、磁盘文件缺失
// ——都统一返回 404，不区分原因，避免暴露存储结构。Content-Type 取自数据库里
// 记录的 MimeType 而非重新嗅探，因此上传时存错类型会原样透传给客户端。
func (h *AssetHandler) Serve(c *gin.Context) {
	fileKey := c.Param("file_key")
	if fileKey == "" {
		response.NotFound(c, "asset not found")
		return
	}

	asset, err := h.assetService.GetByFileKey(fileKey)
	if err != nil {
		response.NotFound(c, "asset not found")
		return
	}

	localPath, err := h.assetService.LocalPathFromURL(asset.URL)
	if err != nil {
		response.NotFound(c, "asset not found")
		return
	}

	c.Header("Content-Type", asset.MimeType)
	c.File(localPath)
}
