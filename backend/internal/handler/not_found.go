package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/response"
)

// NotFound 是 NoRoute 的统一兜底，所有未匹配的路径都落到这里。
//
// 无论请求的路径长什么样都只返回 404 与固定文案 "resource not found"，不回显
// 请求路径，避免把内部路由结构透露给扫描者。
func NotFound(c *gin.Context) {
	response.NotFound(c, "resource not found")
}
