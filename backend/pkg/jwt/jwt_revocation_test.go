package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 这些用例覆盖两类吊销：单个令牌（登出/轮换）与整个管理员（改密后踢下线）。
//
// 旧实现只认单个令牌的黑名单，刷新流程不查黑名单、也不作废旧刷新令牌，因此
// 一次泄露的刷新令牌可以反复换新令牌；改密同样不会让任何已签发令牌失效。

func TestManager_IsTokenRevoked_FalseByDefault(t *testing.T) {
	m := newTestManager(t)

	access, refresh, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)

	accessClaims, err := m.ParseAccessToken(access)
	require.NoError(t, err)
	refreshClaims, err := m.ParseRefreshToken(refresh)
	require.NoError(t, err)

	assert.False(t, m.IsTokenRevoked(accessClaims))
	assert.False(t, m.IsTokenRevoked(refreshClaims))
}

func TestManager_IsTokenRevoked_SeesBlacklistedToken(t *testing.T) {
	m := newTestManager(t)

	_, refresh, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)

	claims, err := m.ParseRefreshToken(refresh)
	require.NoError(t, err)
	require.NotNil(t, claims.ExpiresAt)

	m.Blacklist(claims.TokenID, claims.ExpiresAt.Time)

	assert.True(t, m.IsTokenRevoked(claims))
}

// 吊销整个管理员必须让"此前签发的所有令牌"失效，同时不能误伤之后签发的令牌——
// 否则改完密码立刻登录会被自己刚下的吊销规则挡住。
func TestManager_RevokeAdminTokens_RejectsEarlierTokensOnly(t *testing.T) {
	m := newTestManager(t)

	oldAccess, oldRefresh, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)

	// 让吊销时刻确定晚于上面那次签发（iat 是毫秒精度）。
	time.Sleep(2 * time.Millisecond)
	m.RevokeAdminTokens("admin-001", time.Now())

	oldAccessClaims, err := m.ParseAccessToken(oldAccess)
	require.NoError(t, err)
	oldRefreshClaims, err := m.ParseRefreshToken(oldRefresh)
	require.NoError(t, err)

	assert.True(t, m.IsTokenRevoked(oldAccessClaims), "旧访问令牌应失效")
	assert.True(t, m.IsTokenRevoked(oldRefreshClaims), "旧刷新令牌应失效")

	// 吊销之后重新登录拿到的令牌必须可用。
	time.Sleep(2 * time.Millisecond)
	newAccess, newRefresh, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)
	newAccessClaims, err := m.ParseAccessToken(newAccess)
	require.NoError(t, err)
	newRefreshClaims, err := m.ParseRefreshToken(newRefresh)
	require.NoError(t, err)

	assert.False(t, m.IsTokenRevoked(newAccessClaims), "吊销后新签发的访问令牌不应被误伤")
	assert.False(t, m.IsTokenRevoked(newRefreshClaims), "吊销后新签发的刷新令牌不应被误伤")
}

// 吊销是"每个管理员各自一份"的，踢掉 A 不能把 B 一起踢下线。
func TestManager_RevokeAdminTokens_IsolatedPerAdmin(t *testing.T) {
	m := newTestManager(t)

	otherAccess, _, err := m.GeneratePair("admin-002", "other", "editor")
	require.NoError(t, err)

	m.RevokeAdminTokens("admin-001", time.Now().Add(time.Second))

	otherClaims, err := m.ParseAccessToken(otherAccess)
	require.NoError(t, err)
	assert.False(t, m.IsTokenRevoked(otherClaims))
}

// 没有 iat 的令牌无法判断签发时间；既然该管理员已经要求吊销历史令牌，
// 这种无法证明自己较新的令牌一律按失效处理。
func TestManager_IsTokenRevoked_TokenWithoutIssuedAtIsRejectedWhenAdminRevoked(t *testing.T) {
	m := newTestManager(t)
	m.RevokeAdminTokens("admin-001", time.Now().Add(time.Second))

	claims := &AdminClaims{AdminID: "admin-001", TokenID: "some-jti", Type: TokenTypeAccess}
	assert.True(t, m.IsTokenRevoked(claims))
}

// 未被吊销过的管理员不受影响，避免把 nil/空实现写成"永远 True"。
func TestManager_IsTokenRevoked_UnknownAdminUnaffected(t *testing.T) {
	m := newTestManager(t)
	m.RevokeAdminTokens("admin-001", time.Now().Add(time.Second))

	claims := &AdminClaims{AdminID: "admin-999", TokenID: "some-jti", Type: TokenTypeAccess}
	assert.False(t, m.IsTokenRevoked(claims))
}

// Manager.Refresh 也承担轮换职责：换过之后旧刷新令牌不能再换第二次。
func TestManager_Refresh_RevokesOldRefreshToken(t *testing.T) {
	m := newTestManager(t)

	_, refresh, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)

	_, _, err = m.Refresh(refresh)
	require.NoError(t, err)

	oldClaims, err := m.ParseRefreshToken(refresh)
	require.NoError(t, err)
	assert.True(t, m.IsTokenRevoked(oldClaims), "轮换后的旧刷新令牌应作废")

	_, _, err = m.Refresh(refresh)
	assert.Error(t, err, "旧刷新令牌不应还能再换一次")
}
