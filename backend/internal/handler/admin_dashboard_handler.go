package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminDashboardHandler 处理管理员仪表盘 HTTP 请求。
type AdminDashboardHandler struct {
	dashboardService *service.AdminDashboardService
}

// NewAdminDashboardHandler 创建 AdminDashboardHandler 实例。
func NewAdminDashboardHandler(dashboardService *service.AdminDashboardService) *AdminDashboardHandler {
	return &AdminDashboardHandler{dashboardService: dashboardService}
}

// GetDashboard 返回管理员仪表盘统计数据。
func (h *AdminDashboardHandler) GetDashboard(c *gin.Context) {
	data, err := h.dashboardService.GetDashboard()
	if err != nil {
		handleInternalError(c, err, "failed to get dashboard")
		return
	}
	response.OK(c, data)
}
