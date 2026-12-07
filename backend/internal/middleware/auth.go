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
	SessionID string    `json:"session_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

// AuthRequired 返回校验 JWT 访问令牌的 Gin 中间件。
//
// 从 Authorization 头取 Bearer Token，依次校验格式、签名、过期时间与吊销状态，
// 通过后把 AuthInfo 写入 gin.Context 供下游 handler 取用。
// 四种失败都以 401 中断并各有固定文案：缺少令牌是 "missing authorization token"，
// 解析失败（含签名错、已过期）统一为 "invalid or expired token"——刻意不区分二者，
// 避免向调用方泄漏令牌是真过期还是伪造；已注销则是 "token has been revoked"。
// 吊销判定走 IsTokenRevoked，因此单个令牌、整次登录的会话、以及改密后该管理员的
// 历史令牌都会被拦下。若令牌没有 exp 声明，写入上下文的 ExpiresAt 为零值，
// 注销时按"不过期"处理。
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

		if jwtManager.IsTokenRevoked(claims) {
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
			SessionID: claims.SessionID,
			ExpiresAt: expiresAt,
		})
		c.Next()
	}
}

// RoleRequired 返回校验管理员角色的中间件。
//
// 必须在 AuthRequired 之后使用：它只读取 gin.Context 里已有的 AuthInfo，
// 不会自行解析令牌。角色不在允许列表时返回 403（而非 401），
// 因为此时"是谁"已知，只是权限不足。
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

// GetAuthInfo 取出 AuthRequired 写入的管理员信息；未经过认证中间件时 ok 为 false。
//
// 只读不改，返回的是值拷贝，调用方修改它不会影响上下文里的内容。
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
