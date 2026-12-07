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

// tokenBlacklist 保存三类吊销记录，全部只活在进程内存里。
//
//   - entries：单个令牌 ID → 过期时刻，登出单个令牌时使用。
//   - sessions：会话 ID → 过期时刻。一次登录签发的访问/刷新令牌共享同一个会话 ID，
//     吊销会话等于把这次登录的整对令牌一起作废，这是登出与刷新轮换的落点。
//   - admins：管理员 ID → 吊销时刻。改密后把该管理员在此时刻之前签发的所有令牌
//     一并作废，这样老设备上的会话不会在改密后继续存活。
//
// 所有条目都在自身过期后自动清理，避免内存无限增长。
type tokenBlacklist struct {
	mu       sync.RWMutex
	entries  map[string]time.Time
	sessions map[string]time.Time
	admins   map[string]time.Time
}

func newTokenBlacklist() *tokenBlacklist {
	return &tokenBlacklist{
		entries:  make(map[string]time.Time),
		sessions: make(map[string]time.Time),
		admins:   make(map[string]time.Time),
	}
}

// addSession 登记一个被吊销的会话，与 add 一样在到点后自动清理。
func (b *tokenBlacklist) addSession(sessionID string, expiry time.Time) {
	b.mu.Lock()
	b.sessions[sessionID] = expiry
	b.mu.Unlock()

	ttl := time.Until(expiry)
	if ttl <= 0 {
		return
	}
	time.AfterFunc(ttl, func() {
		b.mu.Lock()
		delete(b.sessions, sessionID)
		b.mu.Unlock()
	})
}

// containsSession 判断会话是否仍处于吊销状态；已过期条目按未吊销处理。
func (b *tokenBlacklist) containsSession(sessionID string) bool {
	b.mu.RLock()
	expiry, ok := b.sessions[sessionID]
	b.mu.RUnlock()
	return ok && time.Now().Before(expiry)
}

// revokeAdmin 记录"该管理员在 at 之前签发的令牌全部作废"。
//
// 这里保留时间点而非删除令牌，是因为令牌本身无状态、服务端并不知道发出过哪些；
// 判定时比较令牌的 iat 即可。同一管理员被反复吊销时取较晚的时刻，语义单调。
func (b *tokenBlacklist) revokeAdmin(adminID string, at time.Time) {
	if adminID == "" {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if prev, ok := b.admins[adminID]; ok && !at.After(prev) {
		return
	}
	b.admins[adminID] = at
}

// adminRevokedAt 返回该管理员的吊销时刻；从未被吊销过时 ok 为 false。
func (b *tokenBlacklist) adminRevokedAt(adminID string) (time.Time, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	at, ok := b.admins[adminID]
	return at, ok
}

// add 把 token ID 及其过期时刻记进内存黑名单，并挂一个到点自动删除的定时器。
//
// 黑名单只活在进程内存里，重启即清空；多实例部署时各实例互不可见，被吊销的令牌
// 在另一个实例上仍然有效。expiry 已过去则只登记不设定时器，等下一次 contains 时
// 自然判定为已过期。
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

// contains 判断 token ID 是否仍在黑名单有效期内；条目过期后即便还没被定时器清掉
// 也按"未吊销"处理。
func (b *tokenBlacklist) contains(tokenID string) bool {
	b.mu.RLock()
	expiry, ok := b.entries[tokenID]
	b.mu.RUnlock()
	return ok && time.Now().Before(expiry)
}

// AdminClaims 是 JWT 中保存的管理员声明信息。
//
// SessionID 在一次登录签发的访问令牌与刷新令牌之间共享，是"整对令牌一起作废"的
// 抓手：登出与刷新轮换都按它吊销，而不是只吊销单个 jti。
type AdminClaims struct {
	AdminID   string `json:"admin_id"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	TokenID   string `json:"jti"`
	SessionID string `json:"sid"`
	Type      string `json:"type"`
	// IssuedAtMilli 是签发时刻的毫秒时间戳。
	//
	// 标准 iat 只有秒精度，而"改密后踢下线"需要在同一秒内区分改密前与改密后签发
	// 的令牌；只用秒会误伤刚登录的新会话，因此额外记一份毫秒值。
	IssuedAtMilli int64 `json:"iat_ms"`
	jwt.RegisteredClaims
}

// Manager 提供 JWT 相关操作，线程安全。
type Manager struct {
	secret        []byte
	accessExpiry  time.Duration
	refreshExpiry time.Duration
	blacklist     *tokenBlacklist
}

// NewManager 构造 JWT 管理器并初始化空的黑名单。
//
// secret 仅做一次字节化拷贝，调用后再改传入的字符串不会影响已签发/已解析的令牌。
// 两个有效期都必须为正，否则签出的令牌立即过期（这里不做校验）。
func NewManager(secret string, accessExpiry, refreshExpiry time.Duration) *Manager {
	return &Manager{
		secret:        []byte(secret),
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
		blacklist:     newTokenBlacklist(),
	}
}

// Blacklist 吊销单个令牌 ID，直到它的自然过期时刻为止。
//
// 这是最细粒度的吊销，只影响一个 jti；要让一次登录的整对令牌一起失效请用
// RevokeSession，要踢掉某个管理员的所有设备请用 RevokeAdminTokens。
// blacklist 为 nil 时直接返回，方便零值 Manager 在测试里使用而不 panic。
func (m *Manager) Blacklist(tokenID string, expiry time.Time) {
	if m.blacklist == nil {
		return
	}
	m.blacklist.add(tokenID, expiry)
}

// IsBlacklisted 查询 token ID 当前是否处于吊销状态；黑名单为 nil 时恒为 false。
func (m *Manager) IsBlacklisted(tokenID string) bool {
	if m.blacklist == nil {
		return false
	}
	return m.blacklist.contains(tokenID)
}

// RevokeSession 吊销一次登录签发的整对令牌（访问 + 刷新）。
//
// 登出与刷新轮换都用它：刷新令牌本来就是"凭证"，只作废旧访问令牌等于让泄露的
// 刷新令牌可以无限续命。expiry 传该会话里最晚的过期时刻，到期后条目自动清理。
// sessionID 为空时不做任何事（旧令牌可能没有会话 ID）。
func (m *Manager) RevokeSession(sessionID string, expiry time.Time) {
	if m.blacklist == nil || sessionID == "" {
		return
	}
	m.blacklist.addSession(sessionID, expiry)
}

// RevokeAdminTokens 让某管理员在 at 时刻（含）之前签发的所有令牌失效。
//
// 改密后调用它可以真正把其他设备上的会话踢下线；at 传 time.Now() 即可，此时
// 紧接着登录拿到的令牌也在 at 之后，不受影响。令牌里的签发时刻是毫秒精度的
// iat_ms，不是标准 iat——标准 iat 只有秒精度，同一秒内的新旧令牌无法区分。
func (m *Manager) RevokeAdminTokens(adminID string, at time.Time) {
	if m.blacklist == nil {
		return
	}
	m.blacklist.revokeAdmin(adminID, at)
}

// IsTokenRevoked 综合判断一个令牌是否已失效。
//
// 依次检查三个来源：令牌本身被单独吊销、它所属的会话被吊销、签发它的管理员在
// 更晚的时刻要求过全量吊销。最后一种依赖 iat_ms，缺失该声明的令牌无法证明自己
// 比吊销时刻更新，按失效处理（fail closed）。claims 为 nil 时同样按失效处理。
func (m *Manager) IsTokenRevoked(claims *AdminClaims) bool {
	if claims == nil {
		return true
	}
	if m.blacklist == nil {
		return false
	}
	if m.blacklist.contains(claims.TokenID) {
		return true
	}
	if m.blacklist.containsSession(claims.SessionID) {
		return true
	}
	if at, ok := m.blacklist.adminRevokedAt(claims.AdminID); ok {
		if claims.IssuedAtMilli == 0 {
			return true
		}
		if claims.IssuedAtMilli <= at.UnixMilli() {
			return true
		}
	}
	return false
}

// GeneratePair 同时签出访问令牌与刷新令牌，两个令牌共享同一 AdminID/Username/Role
// 以及同一个会话 ID（可用 RevokeSession 整对吊销）。
//
// 只有签名失败才会返回 error（例如 secret 为空也能签出 HS256，因此实际几乎不会失败）；
// 任一令牌生成失败会整体失败，不会只返回其中一个。
func (m *Manager) GeneratePair(adminID, username, role string) (accessToken, refreshToken string, err error) {
	sessionID, err := newSessionID()
	if err != nil {
		return "", "", err
	}

	accessToken, err = m.generate(adminID, username, role, sessionID, TokenTypeAccess, m.accessExpiry)
	if err != nil {
		return "", "", err
	}
	refreshToken, err = m.generate(adminID, username, role, sessionID, TokenTypeRefresh, m.refreshExpiry)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

// GenerateAccessToken 只签访问令牌，不返回刷新令牌；登录接口用 GeneratePair。
// 单独签出的访问令牌自成一个会话，吊销它不影响其他令牌。
func (m *Manager) GenerateAccessToken(adminID, username, role string) (string, error) {
	sessionID, err := newSessionID()
	if err != nil {
		return "", err
	}
	return m.generate(adminID, username, role, sessionID, TokenTypeAccess, m.accessExpiry)
}

func newSessionID() (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

func (m *Manager) generate(adminID, username, role, sessionID, tokenType string, expiry time.Duration) (string, error) {
	tokenID, err := uuid.NewV7()
	if err != nil {
		return "", err
	}

	now := time.Now()
	claims := AdminClaims{
		AdminID:       adminID,
		Username:      username,
		Role:          role,
		TokenID:       tokenID.String(),
		SessionID:     sessionID,
		Type:          tokenType,
		IssuedAtMilli: now.UnixMilli(),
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

// Parse 校验签名与时间声明并返回自定义 claims，**不检查令牌类型也不查黑名单**。
//
// 只接受 HMAC 系列签名算法，其它 alg（如 none 或 RS256）一律拒绝。过期太早/太晚、
// 签名不符都会从底层库冒出原始错误，调用方不要把它直接展示给用户。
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

// ParseAccessToken 在 Parse 的基础上要求 type 为 access；刷新令牌传进来会报
// "invalid token type"。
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

// ParseRefreshToken 在 Parse 的基础上要求 type 为 refresh；访问令牌传进来会报
// "invalid token type"。这里只验签名与有效期，是否已被吊销由调用方查
// IsTokenRevoked 决定（刷新流程必须查，否则轮换后的旧令牌还能继续换）。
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

// Refresh 用刷新令牌换一对新令牌，并让旧的一对立即失效。
//
// 旧刷新令牌换出新的之后被吊销（按会话整对），所以同一个刷新令牌只能用一次；
// 这是防止刷新令牌泄露后被无限续命的关键。Username/Role 取的是签发时的快照，
// 管理员改名后刷新出来的令牌仍带旧用户名，需要重新登录才会更新。
func (m *Manager) Refresh(refreshToken string) (accessToken, newRefreshToken string, err error) {
	claims, err := m.ParseRefreshToken(refreshToken)
	if err != nil {
		return "", "", err
	}

	if m.IsTokenRevoked(claims) {
		return "", "", errors.New("refresh token has been revoked")
	}

	accessToken, newRefreshToken, err = m.GeneratePair(claims.AdminID, claims.Username, claims.Role)
	if err != nil {
		return "", "", err
	}

	// 只吊销旧会话，新签发的令牌属于新会话，不受影响。
	expiry := time.Now().Add(m.refreshExpiry)
	if claims.ExpiresAt != nil {
		expiry = claims.ExpiresAt.Time
	}
	m.RevokeSession(claims.SessionID, expiry)
	return accessToken, newRefreshToken, nil
}

// AccessExpiry 返回配置的访问令牌有效期，登录响应里的 expires_in 直接用它换算。
func (m *Manager) AccessExpiry() time.Duration {
	return m.accessExpiry
}

// RefreshExpiry 返回配置的刷新令牌有效期，用于计算下发给客户端的过期时刻。
func (m *Manager) RefreshExpiry() time.Duration {
	return m.refreshExpiry
}
