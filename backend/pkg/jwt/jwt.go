// Package jwt 封装管理员后台使用的 JWT 令牌生成、解析与刷新能力。
package jwt

import (
	"errors"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	// TokenTypeAccess 表示访问令牌。
	TokenTypeAccess = "access"
	// TokenTypeRefresh 表示刷新令牌。
	TokenTypeRefresh = "refresh"
)

// tokenBlacklist 保存已被吊销的访问令牌 ID 及其过期时间。
//
// 登出时把当前 access token 加入黑名单，并在过期后自动清理，避免内存无限增长。
type tokenBlacklist struct {
	mu      sync.RWMutex
	entries map[string]time.Time
}

func newTokenBlacklist() *tokenBlacklist {
	return &tokenBlacklist{entries: make(map[string]time.Time)}
}

// add 将指定 token ID 加入黑名单，并注册到期自动清理。
func (b *tokenBlacklist) add(tokenID string, expiry time.Time) {
	b.mu.Lock()
	b.entries[tokenID] = expiry
	b.mu.Unlock()

	ttl := time.Until(expiry)
	if ttl <= 0 {
		return
	}
	time.AfterFunc(ttl, func() {
		b.mu.Lock()
		delete(b.entries, tokenID)
		b.mu.Unlock()
	})
}

// contains 判断指定 token ID 是否在黑名单中。
func (b *tokenBlacklist) contains(tokenID string) bool {
	b.mu.RLock()
	expiry, ok := b.entries[tokenID]
	b.mu.RUnlock()
	return ok && time.Now().Before(expiry)
}

// AdminClaims 是 JWT 中保存的管理员声明信息。
type AdminClaims struct {
	AdminID  string `json:"admin_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	TokenID  string `json:"jti"`
	Type     string `json:"type"`
	jwt.RegisteredClaims
}

// Manager 提供 JWT 相关操作，线程安全。
type Manager struct {
	secret        []byte
	accessExpiry  time.Duration
	refreshExpiry time.Duration
	blacklist     *tokenBlacklist
}

// NewManager 创建 JWT 管理器。
//
// secret 用于签名与验签，必须保证生产环境足够随机且保密。
// accessExpiry 为访问令牌有效期，refreshExpiry 为刷新令牌有效期。
func NewManager(secret string, accessExpiry, refreshExpiry time.Duration) *Manager {
	return &Manager{
		secret:        []byte(secret),
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
		blacklist:     newTokenBlacklist(),
	}
}

// Blacklist 将指定 token ID 加入黑名单，使其在过期前无法继续使用。
func (m *Manager) Blacklist(tokenID string, expiry time.Time) {
	if m.blacklist == nil {
		return
	}
	m.blacklist.add(tokenID, expiry)
}

// IsBlacklisted 判断指定 token ID 是否已被吊销。
func (m *Manager) IsBlacklisted(tokenID string) bool {
	if m.blacklist == nil {
		return false
	}
	return m.blacklist.contains(tokenID)
}

// GeneratePair 为指定管理员生成一对访问令牌和刷新令牌。
func (m *Manager) GeneratePair(adminID, username, role string) (accessToken, refreshToken string, err error) {
	accessToken, err = m.generate(adminID, username, role, TokenTypeAccess, m.accessExpiry)
	if err != nil {
		return "", "", err
	}
	refreshToken, err = m.generate(adminID, username, role, TokenTypeRefresh, m.refreshExpiry)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

// GenerateAccessToken 单独生成访问令牌。
func (m *Manager) GenerateAccessToken(adminID, username, role string) (string, error) {
	return m.generate(adminID, username, role, TokenTypeAccess, m.accessExpiry)
}

func (m *Manager) generate(adminID, username, role, tokenType string, expiry time.Duration) (string, error) {
	tokenID, err := uuid.NewV7()
	if err != nil {
		return "", err
	}

	now := time.Now()
	claims := AdminClaims{
		AdminID:  adminID,
		Username: username,
		Role:     role,
		TokenID:  tokenID.String(),
		Type:     tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID.String(),
			Subject:   adminID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// Parse 解析并校验 JWT 字符串，返回自定义声明。
//
// 如果令牌过期、签名无效或类型不匹配，将返回相应错误。
func (m *Manager) Parse(tokenString string) (*AdminClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AdminClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*AdminClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}
	return claims, nil
}

// ParseAccessToken 解析访问令牌并校验其类型。
func (m *Manager) ParseAccessToken(tokenString string) (*AdminClaims, error) {
	claims, err := m.Parse(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.Type != TokenTypeAccess {
		return nil, errors.New("invalid token type")
	}
	return claims, nil
}

// ParseRefreshToken 解析刷新令牌并校验其类型。
func (m *Manager) ParseRefreshToken(tokenString string) (*AdminClaims, error) {
	claims, err := m.Parse(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.Type != TokenTypeRefresh {
		return nil, errors.New("invalid token type")
	}
	return claims, nil
}

// Refresh 使用有效的刷新令牌重新签发一对新的访问令牌和刷新令牌。
func (m *Manager) Refresh(refreshToken string) (accessToken, newRefreshToken string, err error) {
	claims, err := m.ParseRefreshToken(refreshToken)
	if err != nil {
		return "", "", err
	}
	return m.GeneratePair(claims.AdminID, claims.Username, claims.Role)
}

// AccessExpiry 返回访问令牌有效期。
func (m *Manager) AccessExpiry() time.Duration {
	return m.accessExpiry
}

// RefreshExpiry 返回刷新令牌有效期。
func (m *Manager) RefreshExpiry() time.Duration {
	return m.refreshExpiry
}
