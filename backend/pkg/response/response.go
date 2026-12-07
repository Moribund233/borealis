package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 是统一的 API 响应结构。
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// OK 返回 200 与 code 0 的成功响应；data 为 nil 时 data 字段整体不出现在 JSON 里。
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "ok",
		Data:    data,
	})
}

// OKWithMessage 与 OK 相同，但用调用方给定的 message 替代默认的 "ok"。
func OKWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: message,
		Data:    data,
	})
}

// Error 写出统一错误响应：HTTP 状态码与响应体 code 取同一个值，data 恒为 null。
//
// message 会原样回传给客户端，因此不得包含内部错误细节（SQL、路径、堆栈）；
// 这类细节应由 handler 记日志、对客户端只给通用提示。
func Error(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, Response{
		Code:    statusCode,
		Message: message,
		Data:    nil,
	})
}

// BadRequest 是 Error 的 400 快捷方式，用于请求参数不合法这类客户端错误。
func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, message)
}

// NotFound 是 Error 的 404 快捷方式，用于资源不存在。
func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, message)
}

// InternalServerError 是 Error 的 500 快捷方式；message 应是面向用户的通用措辞。
func InternalServerError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, message)
}
