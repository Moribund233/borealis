package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLogger 记录每个请求的方法、路径、状态码与耗时。
//
// 在 c.Next() 之后统计，因此耗时包含整个下游处理链；
// 有查询串时会把 raw query 拼回路径，便于从日志还原具体的筛选条件。
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		logAttrs := []any{
			slog.String("client_ip", clientIP),
			slog.String("method", method),
			slog.String("path", path),
			slog.Int("status", statusCode),
			slog.Duration("latency", latency),
			slog.Int("errors", len(c.Errors)),
		}
		if info, ok := GetAuthInfo(c); ok && info.AdminID != "" {
			logAttrs = append(logAttrs, slog.String("admin_id", info.AdminID))
		}

		slog.Info("request", logAttrs...)
	}
}
