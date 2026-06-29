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

// NewHealthHandler 创建 HealthHandler 实例。
//
// checkDB 用于检查数据库连通性；为 nil 时只返回静态 ok。
func NewHealthHandler(checkDB func() error) *HealthHandler {
	return &HealthHandler{checkDB: checkDB}
}

// Check 返回服务健康状态，包含数据库连通性检查。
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
