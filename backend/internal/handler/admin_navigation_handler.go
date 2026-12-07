package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminNavigationHandler 处理管理员导航配置 HTTP 请求。
type AdminNavigationHandler struct {
	navService *service.AdminNavigationService
}

// NewAdminNavigationHandler 绑定依赖并返回 AdminNavigationHandler 实例，自身不发起 IO。
func NewAdminNavigationHandler(navService *service.AdminNavigationService) *AdminNavigationHandler {
	return &AdminNavigationHandler{navService: navService}
}

// GetNavigation 返回后台导航配置。
//
// 与公开侧的关键差异：配置存在但 JSON 解析失败时这里直接报错，而不是静默
// 回落默认导航——让编辑者能看出配置坏了，而不是以为保存成功后又被重置。
func (h *AdminNavigationHandler) GetNavigation(c *gin.Context) {
	nav, err := h.navService.GetNavigation()
	if err != nil {
		handleInternalError(c, err, "failed to get navigation")
		return
	}
	response.OK(c, nav)
}

// UpdateNavigation 整体覆盖导航配置。
//
// 请求体按 AdminNavigation 绑定后序列化成 JSON，以 key "navigation" 覆盖写入，
// 因此未传的分组会被写成空而不是保留原值。成功后只失效站点信息与导航缓存
// （Invalidate），不影响文章/项目列表缓存。
func (h *AdminNavigationHandler) UpdateNavigation(c *gin.Context) {
	var req dto.AdminNavigation
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	if err := h.navService.UpdateNavigation(req); err != nil {
		handleInternalError(c, err, "failed to update navigation")
		return
	}
	response.OKWithMessage(c, "navigation updated", nil)
}
