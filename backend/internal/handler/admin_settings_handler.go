package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminSettingsHandler 处理系统设置相关请求。
type AdminSettingsHandler struct {
	service *service.AdminSettingsService
}

// NewAdminSettingsHandler 创建 AdminSettingsHandler 实例。
func NewAdminSettingsHandler(service *service.AdminSettingsService) *AdminSettingsHandler {
	return &AdminSettingsHandler{service: service}
}

// GetSettings 返回系统设置。
func (h *AdminSettingsHandler) GetSettings(c *gin.Context) {
	settings, err := h.service.GetSettings()
	if err != nil {
		handleInternalError(c, err, "failed to get settings")
		return
	}
	response.OK(c, settings)
}

// UpdateSettings 更新系统设置。
func (h *AdminSettingsHandler) UpdateSettings(c *gin.Context) {
	var req dto.AdminSystemSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	if err := h.service.UpdateSettings(req); err != nil {
		handleInternalError(c, err, "failed to update settings")
		return
	}
	response.OKWithMessage(c, "settings updated", nil)
}
