package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/response"
)

// NotFound 处理所有未匹配路由，返回统一 404 响应。
func NotFound(c *gin.Context) {
	response.NotFound(c, "resource not found")
}
