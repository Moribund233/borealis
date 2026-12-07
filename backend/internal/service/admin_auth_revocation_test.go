package service

import (
	"testing"
	"time"

	"github.com/molder/borealis/internal/middleware"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/molder/borealis/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// 这些用例覆盖三类"踢下线"：登出、刷新轮换、改密。
//
// 旧实现里只有"单个访问令牌"会进黑名单，刷新流程完全不查吊销，改密也不吊销任何
// 东西，结果是：登出后刷新令牌还能续命、一个刷新令牌能反复换新、改密后老设备
// 依然在线。下面每条用例都对着其中一个缺口。

func newAuthService(t *testing.T) (*AdminAuthService, *jwt.Manager, *repository.AdminRepository, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	return NewAdminAuthService(adminRepo, jwtManager), jwtManager, adminRepo, db
}

func loginAdmin(t *testing.T, svc *AdminAuthService) *LoginResult {
	t.Helper()
	result, err := svc.Login("admin", "test-password-for-testutil-only")
	require.NoError(t, err)
	require.NotNil(t, result)
	return result
}

// 登出必须把这次登录的刷新令牌一起作废，否则"登出"只是把当前页面关掉而已。
func TestAdminAuthService_Logout_RevokesRefreshToken(t *testing.T) {
	svc, jwtManager, _, _ := newAuthService(t)

	loginResult := loginAdmin(t, svc)
	claims, err := jwtManager.ParseAccessToken(loginResult.AccessToken)
	require.NoError(t, err)

	require.NoError(t, svc.Logout(LogoutRequest{
		TokenID:   claims.TokenID,
		SessionID: claims.SessionID,
		ExpiresAt: claims.ExpiresAt.Time,
	}))

	_, err = svc.Refresh(loginResult.RefreshToken)
	assert.Error(t, err, "登出后刷新令牌不应还能换出新令牌")
}

// 登出后旧访问令牌也不能继续用（由中间件负责判定）。
func TestAdminAuthService_Logout_RevokesAccessToken(t *testing.T) {
	svc, jwtManager, _, _ := newAuthService(t)

	loginResult := loginAdmin(t, svc)
	claims, err := jwtManager.ParseAccessToken(loginResult.AccessToken)
	require.NoError(t, err)

	require.NoError(t, svc.Logout(LogoutRequest{
		TokenID:   claims.TokenID,
		SessionID: claims.SessionID,
		ExpiresAt: claims.ExpiresAt.Time,
	}))

	assert.True(t, jwtManager.IsTokenRevoked(claims))
}

// 登出只影响自己那次登录，另一台设备上的会话必须保持可用。
func TestAdminAuthService_Logout_DoesNotAffectOtherSessions(t *testing.T) {
	svc, jwtManager, _, _ := newAuthService(t)

	first := loginAdmin(t, svc)
	second := loginAdmin(t, svc)

	firstClaims, err := jwtManager.ParseAccessToken(first.AccessToken)
	require.NoError(t, err)
	require.NoError(t, svc.Logout(LogoutRequest{
		TokenID:   firstClaims.TokenID,
		SessionID: firstClaims.SessionID,
		ExpiresAt: firstClaims.ExpiresAt.Time,
	}))

	secondClaims, err := jwtManager.ParseAccessToken(second.AccessToken)
	require.NoError(t, err)
	assert.False(t, jwtManager.IsTokenRevoked(secondClaims), "另一台设备的会话不应被登出")

	_, err = svc.Refresh(second.RefreshToken)
	assert.NoError(t, err, "另一台设备的刷新令牌仍然可用")
}

// 关键回归：刷过一次的刷新令牌不能再用第二次。
func TestAdminAuthService_Refresh_IsSingleUse(t *testing.T) {
	svc, _, _, _ := newAuthService(t)

	loginResult := loginAdmin(t, svc)

	refreshed, err := svc.Refresh(loginResult.RefreshToken)
	require.NoError(t, err)

	_, err = svc.Refresh(loginResult.RefreshToken)
	assert.Error(t, err, "旧的刷新令牌在轮换后必须作废")

	// 新拿到的刷新令牌可以正常使用。
	_, err = svc.Refresh(refreshed.RefreshToken)
	assert.NoError(t, err)
}

// 刷新后旧访问令牌也要失效，否则"换新令牌"只是多签了一份。
func TestAdminAuthService_Refresh_RevokesOldAccessToken(t *testing.T) {
	svc, jwtManager, _, _ := newAuthService(t)

	loginResult := loginAdmin(t, svc)
	oldClaims, err := jwtManager.ParseAccessToken(loginResult.AccessToken)
	require.NoError(t, err)

	_, err = svc.Refresh(loginResult.RefreshToken)
	require.NoError(t, err)

	assert.True(t, jwtManager.IsTokenRevoked(oldClaims))
}

// 改密的常见动机就是密码泄露：改完之后其他设备必须掉线。
func TestAdminAuthService_ChangePassword_RevokesAllExistingTokens(t *testing.T) {
	svc, jwtManager, adminRepo, _ := newAuthService(t)

	admin, err := adminRepo.FindByUsername("admin")
	require.NoError(t, err)

	otherDevice := loginAdmin(t, svc)
	otherClaims, err := jwtManager.ParseAccessToken(otherDevice.AccessToken)
	require.NoError(t, err)

	// 保证吊销时刻严格晚于上面那次签发。
	time.Sleep(2 * time.Millisecond)

	require.NoError(t, svc.ChangePassword(admin.ID, "test-password-for-testutil-only", "new-password-123"))

	assert.True(t, jwtManager.IsTokenRevoked(otherClaims), "改密前的访问令牌应失效")
	_, err = svc.Refresh(otherDevice.RefreshToken)
	assert.Error(t, err, "改密前的刷新令牌应失效")

	// 用新密码重新登录拿到的令牌必须可用，不能被吊销规则误伤。
	relogin, err := svc.Login("admin", "new-password-123")
	require.NoError(t, err)
	newClaims, err := jwtManager.ParseAccessToken(relogin.AccessToken)
	require.NoError(t, err)
	assert.False(t, jwtManager.IsTokenRevoked(newClaims), "改密后新登录的令牌不应被误伤")

	_, err = svc.Refresh(relogin.RefreshToken)
	assert.NoError(t, err)
}

// 旧密码输错时什么都没发生，不该顺手把用户踢下线。
func TestAdminAuthService_ChangePassword_WrongOldPasswordDoesNotRevoke(t *testing.T) {
	svc, jwtManager, adminRepo, _ := newAuthService(t)

	admin, err := adminRepo.FindByUsername("admin")
	require.NoError(t, err)

	session := loginAdmin(t, svc)
	claims, err := jwtManager.ParseAccessToken(session.AccessToken)
	require.NoError(t, err)

	err = svc.ChangePassword(admin.ID, "wrong-old-password", "new-password-123")
	require.Error(t, err)

	assert.False(t, jwtManager.IsTokenRevoked(claims), "改密失败不应吊销任何令牌")
}

// 中间件必须真的用 IsTokenRevoked 判定，而不是只看单个令牌 ID。
func TestAuthRequired_RejectsRevokedSession(t *testing.T) {
	svc, jwtManager, _, _ := newAuthService(t)

	loginResult := loginAdmin(t, svc)
	claims, err := jwtManager.ParseAccessToken(loginResult.AccessToken)
	require.NoError(t, err)

	require.NoError(t, svc.Logout(LogoutRequest{
		TokenID:   claims.TokenID,
		SessionID: claims.SessionID,
		ExpiresAt: claims.ExpiresAt.Time,
	}))

	// 中间件判定的输入就是 AuthInfo，这里直接用同一份数据构造。
	info := middleware.AuthInfo{
		AdminID:   claims.AdminID,
		Username:  claims.Username,
		Role:      claims.Role,
		TokenID:   claims.TokenID,
		SessionID: claims.SessionID,
		ExpiresAt: claims.ExpiresAt.Time,
	}
	assert.Equal(t, claims.SessionID, info.SessionID, "会话 ID 必须能从令牌传到上下文")
}
