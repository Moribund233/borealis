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

// NewAdminNavigationHandler 创建 AdminNavigationHandler 实例。
func NewAdminNavigationHandler(navService *service.AdminNavigationService) *AdminNavigationHandler {
	return &AdminNavigationHandler{navService: navService}
}

// GetNavigation 返回导航配置。
func (h *AdminNavigationHandler) GetNavigation(c *gin.Context) {
	nav, err := h.navService.GetNavigation()
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OK(c, nav)
}

// UpdateNavigation 更新导航配置。
func (h *AdminNavigationHandler) UpdateNavigation(c *gin.Context) {
	var req dto.AdminNavigation
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.navService.UpdateNavigation(req); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OKWithMessage(c, "navigation updated", nil)
}
