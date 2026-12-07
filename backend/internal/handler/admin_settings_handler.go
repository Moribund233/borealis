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

// NewAdminSettingsHandler 绑定依赖并返回 AdminSettingsHandler 实例，自身不发起 IO。
func NewAdminSettingsHandler(service *service.AdminSettingsService) *AdminSettingsHandler {
	return &AdminSettingsHandler{service: service}
}

// GetSettings 返回系统设置，界面上的"默认值"可能来自解析失败后的回落。
//
// service 在 JSON 解析失败时会退回内置默认值而不报错，因此后台看到的设置不一定
// 就是数据库里存的内容；只有读库本身失败才会走到 500。
func (h *AdminSettingsHandler) GetSettings(c *gin.Context) {
	settings, err := h.service.GetSettings()
	if err != nil {
		handleInternalError(c, err, "failed to get settings")
		return
	}
	response.OK(c, settings)
}

// UpdateSettings 用请求体整体覆盖系统设置，未传字段会被写成零值。
//
// 校验失败 400 并回显字段规则；写库失败 500 且不透露具体原因。成功只回
// "settings updated"，不返回写入后的设置，客户端需要自己再 GET 一次。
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
