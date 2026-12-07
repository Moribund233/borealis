package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// ContributionHandler 提供 GitHub 贡献日历的读取与刷新接口。
//
// 公开端只读缓存，后台端可强制刷新。上游不可用时 service 层会降级返回旧数据，
// 因此这两个读接口几乎不会返回 5xx，200 不代表数据是刚抓的。
type ContributionHandler struct {
	svc *service.ContributionService
}

// NewContributionHandler 注入贡献日历服务。
func NewContributionHandler(svc *service.ContributionService) *ContributionHandler {
	return &ContributionHandler{svc: svc}
}

// GetCalendar 返回贡献日历，缓存未过期时直接命中缓存。
//
// 响应始终为 200 + 日历数据（上游故障时是旧缓存或空日历），
// 只有底层不可恢复的错误才会走到 500。
func (h *ContributionHandler) GetCalendar(c *gin.Context) {
	cal, err := h.svc.Get()
	if err != nil {
		handleInternalError(c, err, "failed to get contribution calendar")
		return
	}
	response.OK(c, cal)
}

// Refresh 强制回源抓取一次贡献日历，忽略缓存是否过期。
//
// 抓取失败时仍返回 200，body 是旧缓存或空日历，调用方不能据此判断刷新是否成功。
func (h *ContributionHandler) Refresh(c *gin.Context) {
	cal, err := h.svc.Refresh()
	if err != nil {
		handleInternalError(c, err, "failed to refresh contribution calendar")
		return
	}
	response.OK(c, cal)
}

// Status 返回后台展示用的贡献日历状态（用户名、总数、缓存时间、下次刷新时间）。
//
// 只读，不触发抓取；从未成功抓取过时各字段为初始值。
func (h *ContributionHandler) Status(c *gin.Context) {
	response.OK(c, h.svc.Status())
}
