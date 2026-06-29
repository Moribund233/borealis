package service

import (
	"testing"
	"time"

	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/molder/borealis/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestAdminAuthService_Login_Success(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	svc := NewAdminAuthService(adminRepo, jwtManager)

	result, err := svc.Login("admin", "test-password-for-testutil-only")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.NotEmpty(t, result.AccessToken)
	assert.NotEmpty(t, result.RefreshToken)
	assert.Equal(t, "admin", result.Username)
	assert.Equal(t, "owner", result.Role)
	assert.Equal(t, int64(time.Hour.Seconds()), result.ExpiresIn)

	// 验证最后登录时间已更新
	admin, err := adminRepo.FindByUsername("admin")
	require.NoError(t, err)
	assert.NotNil(t, admin.LastLoginAt)
}

func TestAdminAuthService_Login_InvalidPassword(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	svc := NewAdminAuthService(adminRepo, jwtManager)

	result, err := svc.Login("admin", "wrong-password")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid username or password")
}

func TestAdminAuthService_Login_InvalidUsername(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	svc := NewAdminAuthService(adminRepo, jwtManager)

	result, err := svc.Login("not-exist", "test-password-for-testutil-only")
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestAdminAuthService_Refresh_Success(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	svc := NewAdminAuthService(adminRepo, jwtManager)

	loginResult, err := svc.Login("admin", "test-password-for-testutil-only")
	require.NoError(t, err)

	refreshResult, err := svc.Refresh(loginResult.RefreshToken)
	require.NoError(t, err)
	require.NotNil(t, refreshResult)
	assert.NotEmpty(t, refreshResult.AccessToken)
	assert.NotEmpty(t, refreshResult.RefreshToken)
	assert.NotEqual(t, loginResult.AccessToken, refreshResult.AccessToken)
	assert.Equal(t, "admin", refreshResult.Username)
}

func TestAdminAuthService_Refresh_InvalidToken(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	svc := NewAdminAuthService(adminRepo, jwtManager)

	result, err := svc.Refresh("invalid-token")
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestAdminAuthService_Logout(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	svc := NewAdminAuthService(adminRepo, jwtManager)

	loginResult, err := svc.Login("admin", "test-password-for-testutil-only")
	require.NoError(t, err)

	claims, err := jwtManager.ParseAccessToken(loginResult.AccessToken)
	require.NoError(t, err)

	err = svc.Logout(LogoutRequest{TokenID: claims.TokenID, ExpiresAt: claims.ExpiresAt.Time})
	assert.NoError(t, err)
	assert.True(t, jwtManager.IsBlacklisted(claims.TokenID))
}

func TestHashPassword_AndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("my-secret")
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, "my-secret", hash)

	assert.True(t, VerifyPassword("my-secret", hash))
	assert.False(t, VerifyPassword("wrong-secret", hash))

	// 确保生成的哈希可被 bcrypt 正确识别
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(hash), []byte("my-secret")))
}

func TestAdminAuthService_Login_DeletedAdmin(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	svc := NewAdminAuthService(adminRepo, jwtManager)

	// 删除管理员后刷新其 token 应失败
	loginResult, err := svc.Login("admin", "test-password-for-testutil-only")
	require.NoError(t, err)

	admin, err := adminRepo.FindByUsername("admin")
	require.NoError(t, err)
	require.NoError(t, adminRepo.Delete(admin.ID))

	refreshed, err := svc.Refresh(loginResult.RefreshToken)
	assert.Error(t, err)
	assert.Nil(t, refreshed)
}

func TestAdminAuthService_ChangePassword_Success(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	svc := NewAdminAuthService(adminRepo, jwtManager)

	admin, err := adminRepo.FindByUsername("admin")
	require.NoError(t, err)

	err = svc.ChangePassword(admin.ID, "test-password-for-testutil-only", "new-password-123")
	require.NoError(t, err)

	// 旧密码应失效
	_, err = svc.Login("admin", "test-password-for-testutil-only")
	assert.Error(t, err)

	// 新密码应可登录
	result, err := svc.Login("admin", "new-password-123")
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestAdminAuthService_ChangePassword_WrongOldPassword(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	svc := NewAdminAuthService(adminRepo, jwtManager)

	admin, err := adminRepo.FindByUsername("admin")
	require.NoError(t, err)

	err = svc.ChangePassword(admin.ID, "wrong-old-password", "new-password-123")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid old password")
}

func TestAdminAuthService_ChangePassword_AdminNotFound(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	svc := NewAdminAuthService(adminRepo, jwtManager)

	err := svc.ChangePassword("non-existent-admin-id", "any", "new-password-123")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "admin not found")
}
