package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminSiteHandler 处理管理员站点配置 HTTP 请求。
type AdminSiteHandler struct {
	siteService *service.AdminSiteService
}

// NewAdminSiteHandler 绑定依赖并返回 AdminSiteHandler 实例，自身不发起 IO。
func NewAdminSiteHandler(siteService *service.AdminSiteService) *AdminSiteHandler {
	return &AdminSiteHandler{siteService: siteService}
}

// GetSiteConfig 返回后台站点配置，字段语义见 service.GetSiteConfig。
func (h *AdminSiteHandler) GetSiteConfig(c *gin.Context) {
	config, err := h.siteService.GetSiteConfig()
	if err != nil {
		handleInternalError(c, err, "failed to get site config")
		return
	}
	response.OK(c, config)
}

// UpdateSiteConfig 整体覆盖站点配置，不做字段级合并。
//
// 请求体是完整的 AdminSiteConfig：没传的字段会被写成空串而不是保留原值，
// 因此前端必须先拉一次 GetSiteConfig 再在完整对象上改。
func (h *AdminSiteHandler) UpdateSiteConfig(c *gin.Context) {
	var req dto.AdminSiteConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	if err := h.siteService.UpdateSiteConfig(req); err != nil {
		handleInternalError(c, err, "failed to update site config")
		return
	}
	response.OKWithMessage(c, "site config updated", nil)
}
