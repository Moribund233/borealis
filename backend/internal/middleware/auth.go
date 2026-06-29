package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/jwt"
	"github.com/molder/borealis/pkg/response"
)

// AuthContextKey 用于在 gin.Context 中存储认证信息的键。
const AuthContextKey = "auth"

// AuthInfo 保存从 JWT 中解析出的管理员信息，便于后续 handler 使用。
type AuthInfo struct {
	AdminID   string    `json:"admin_id"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	TokenID   string    `json:"token_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

// AuthRequired 返回一个 Gin 中间件，用于校验请求中的 JWT 访问令牌。
//
// 该中间件会从 Authorization 头中提取 Bearer Token，解析并校验其有效性，
// 随后将管理员信息写入 gin.Context，供后续业务 handler 使用。
func AuthRequired(jwtManager *jwt.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := extractBearerToken(c)
		if tokenString == "" {
			response.Error(c, http.StatusUnauthorized, "missing authorization token")
			c.Abort()
			return
		}

		claims, err := jwtManager.ParseAccessToken(tokenString)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid or expired token")
			c.Abort()
			return
		}

		if jwtManager.IsBlacklisted(claims.TokenID) {
			response.Error(c, http.StatusUnauthorized, "token has been revoked")
			c.Abort()
			return
		}

		var expiresAt time.Time
		if claims.ExpiresAt != nil {
			expiresAt = claims.ExpiresAt.Time
		}

		c.Set(AuthContextKey, AuthInfo{
			AdminID:   claims.AdminID,
			Username:  claims.Username,
			Role:      claims.Role,
			TokenID:   claims.TokenID,
			ExpiresAt: expiresAt,
		})
		c.Next()
	}
}

// RoleRequired 返回一个 Gin 中间件，用于限制只有指定角色的管理员才能访问。
//
// 必须在 AuthRequired 之后使用。
func RoleRequired(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(c *gin.Context) {
		info, ok := GetAuthInfo(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "unauthorized")
			c.Abort()
			return
		}

		if _, exists := allowed[info.Role]; !exists {
			response.Error(c, http.StatusForbidden, "insufficient permissions")
			c.Abort()
			return
		}
		c.Next()
	}
}

// GetAuthInfo 从 gin.Context 中获取当前认证的管理员信息。
func GetAuthInfo(c *gin.Context) (AuthInfo, bool) {
	value, exists := c.Get(AuthContextKey)
	if !exists {
		return AuthInfo{}, false
	}
	info, ok := value.(AuthInfo)
	return info, ok
}

func extractBearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
