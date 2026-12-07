package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/response"
)

// HealthHandler 处理健康检查请求。
type HealthHandler struct {
	checkDB func() error
}

// NewHealthHandler 绑定依赖并返回 HealthHandler 实例，自身不发起 IO。
//
// checkDB 用于检查数据库连通性；为 nil 时只返回静态 ok。
func NewHealthHandler(checkDB func() error) *HealthHandler {
	return &HealthHandler{checkDB: checkDB}
}

// Check 返回服务健康状态，可选用 checkDB 验证数据库连通性。
//
// 成功是 200 + code 0；数据库检查失败时返回 503，且 body 里仍然带 data（含
// "database":"unhealthy"），方便探针区分"进程活着但依赖挂了"和"进程根本没起来"。
// checkDB 为 nil 时不做数据库检查，永远返回 200 "ok"。
func (h *HealthHandler) Check(c *gin.Context) {
	status := gin.H{
		"status": "ok",
		"name":   "borealis",
	}

	if h.checkDB != nil {
		if err := h.checkDB(); err != nil {
			status["database"] = "unhealthy"
			status["error"] = "database connection failed"
			c.JSON(http.StatusServiceUnavailable, response.Response{
				Code:    http.StatusServiceUnavailable,
				Message: "database connection failed",
				Data:    status,
			})
			return
		}
		status["database"] = "ok"
	}

	response.OK(c, status)
}
