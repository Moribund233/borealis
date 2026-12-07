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

// NewAdminDashboardHandler 绑定依赖并返回 AdminDashboardHandler 实例，自身不发起 IO。
func NewAdminDashboardHandler(dashboardService *service.AdminDashboardService) *AdminDashboardHandler {
	return &AdminDashboardHandler{dashboardService: dashboardService}
}

// GetDashboard 返回后台仪表盘统计：文章/项目/评论计数、阅读量合计与最近内容。
//
// 数据由十余次独立 COUNT 拼成，不在事务里，因此高峰期的数字可能互相对不上；
// 任一次查询失败整体返回 500，不做降级。
func (h *AdminDashboardHandler) GetDashboard(c *gin.Context) {
	data, err := h.dashboardService.GetDashboard()
	if err != nil {
		handleInternalError(c, err, "failed to get dashboard")
		return
	}
	response.OK(c, data)
}
