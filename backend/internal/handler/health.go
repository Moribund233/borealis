package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/response"
)

// HealthHandler 处理健康检查请求。
type HealthHandler struct{}

// NewHealthHandler 创建 HealthHandler 实例。
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Check 返回服务健康状态。
func (h *HealthHandler) Check(c *gin.Context) {
	response.OK(c, gin.H{
		"status": "ok",
		"name":   "borealis",
	})
}
