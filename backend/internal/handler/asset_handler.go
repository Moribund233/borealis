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

// NewAssetHandler 创建 AssetHandler 实例。
func NewAssetHandler(assetService *service.AdminAssetService) *AssetHandler {
	return &AssetHandler{assetService: assetService}
}

// Serve 按 file_key 返回资源文件内容。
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
