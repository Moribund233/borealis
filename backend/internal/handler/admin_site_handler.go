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

// NewAdminSiteHandler 创建 AdminSiteHandler 实例。
func NewAdminSiteHandler(siteService *service.AdminSiteService) *AdminSiteHandler {
	return &AdminSiteHandler{siteService: siteService}
}

// GetSiteConfig 返回完整站点配置。
func (h *AdminSiteHandler) GetSiteConfig(c *gin.Context) {
	config, err := h.siteService.GetSiteConfig()
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OK(c, config)
}

// UpdateSiteConfig 更新站点配置。
func (h *AdminSiteHandler) UpdateSiteConfig(c *gin.Context) {
	var req dto.AdminSiteConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.siteService.UpdateSiteConfig(req); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.OKWithMessage(c, "site config updated", nil)
}
