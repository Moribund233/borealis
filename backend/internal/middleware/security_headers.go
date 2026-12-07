package middleware

import "github.com/gin-gonic/gin"

// SecurityHeaders 统一添加阻止浏览器 MIME 嗅探的响应头。
//
// 资源接口按数据库记录的 MimeType 直出，上传时若类型判断有偏差，浏览器不应
// 再根据内容把文件当成 HTML 执行。
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	}
}
