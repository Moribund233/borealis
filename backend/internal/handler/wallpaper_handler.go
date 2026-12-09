package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// WallpaperHandler 暴露公开的壁纸候选列表。
//
// 为什么需要这个端点：访客在前台换壁纸时没有 admin token，不能调后台的资源接口；
// 但壁纸本身就是站点对外提供的素材，公开它是合理的。
//
// 只返回渲染所必需的字段（id / url / name），不返回 uploaded_by、file_key、
// storage_type 这些后台信息——公开接口的响应面越小越好。
type WallpaperHandler struct {
	assetService *service.AdminAssetService
	source       *service.WallpaperSourceService
}

// NewWallpaperHandler 绑定依赖并返回 WallpaperHandler 实例，自身不发起 IO。
func NewWallpaperHandler(assetService *service.AdminAssetService, source ...*service.WallpaperSourceService) *WallpaperHandler {
	h := &WallpaperHandler{assetService: assetService}
	if len(source) > 0 {
		h.source = source[0]
	}
	return h
}

// List 返回全部壁纸候选（GET /api/wallpapers）。
//
// 不分页：壁纸是人工挑选的少量素材，几十张以内，一次返回完更简单，
// 前端也不必处理翻页。查询失败返回 500，不做空列表降级——前端已经把
// 失败当成"没有候选"处理，但服务端不该假装成功。
func (h *WallpaperHandler) List(c *gin.Context) {
	result, err := h.assetService.List(dto.AdminAssetListRequest{
		Kind:     "wallpaper",
		Page:     1,
		PageSize: 100,
	})
	if err != nil {
		handleInternalError(c, err, "failed to list wallpapers")
		return
	}

	items := make([]dto.WallpaperItem, 0, len(result.List))
	for _, asset := range result.List {
		items = append(items, dto.WallpaperItem{
			ID:   asset.ID,
			URL:  asset.URL,
			Name: asset.FileName,
		})
	}

	// 外部图源作为补充：拉取失败只记录日志、降级为"仅本地壁纸"，不让整个列表 500。
	if h.source != nil {
		external, err := h.source.List()
		if err != nil {
			c.Error(err)
		} else {
			items = append(items, external...)
		}
	}

	response.OK(c, items)
}
