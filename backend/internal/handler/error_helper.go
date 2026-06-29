package handler

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/response"
)

// handleInternalError 统一处理服务端内部错误。
//
// 内部错误详情会被记录到日志，但返回给客户端的是通用提示，避免泄露实现细节。
func handleInternalError(c *gin.Context, err error, msg string) {
	slog.Error(msg, slog.String("error", err.Error()), slog.String("path", c.Request.URL.Path))
	response.InternalServerError(c, "internal server error")
}

// handleBadRequest 统一处理请求参数错误。
//
// 对于绑定/校验错误，错误信息本身只涉及字段规则，可直接返回给客户端。
func handleBadRequest(c *gin.Context, err error) {
	response.BadRequest(c, err.Error())
}
