package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/middleware"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/internal/testutil"
	"github.com/molder/borealis/pkg/jwt"
	"github.com/molder/borealis/pkg/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newAdminAuthTestServer(t *testing.T) (*gin.Engine, *jwt.Manager) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	authService := service.NewAdminAuthService(adminRepo, jwtManager)
	authHandler := NewAdminAuthHandler(authService)

	admin := r.Group("/api/admin")
	{
		admin.POST("/login", authHandler.Login)
		admin.POST("/refresh", authHandler.Refresh)

		protected := admin.Group("")
		protected.Use(middleware.AuthRequired(jwtManager))
		{
			protected.POST("/logout", authHandler.Logout)
			protected.GET("/profile", authHandler.Profile)
			protected.PUT("/password", authHandler.ChangePassword)
		}
	}

	return r, jwtManager
}

func performJSONRequest(r http.Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAdminAuthHandler_Login_Success(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	w := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "test-password-for-testutil-only",
	})

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var result dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, "admin", result.Username)
	assert.Equal(t, "owner", result.Role)
	assert.NotEmpty(t, result.AccessToken)
	assert.NotEmpty(t, result.RefreshToken)
	assert.Greater(t, result.ExpiresIn, int64(0))
}

func TestAdminAuthHandler_Login_InvalidPassword(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	w := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "wrong-password",
	})

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAdminAuthHandler_Login_InvalidRequest(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	w := performJSONRequest(r, http.MethodPost, "/api/admin/login", map[string]string{
		"username": "admin",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAdminAuthHandler_Refresh_Success(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	loginResp := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "test-password-for-testutil-only",
	})

	var resp response.Response
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))

	w := performJSONRequest(r, http.MethodPost, "/api/admin/refresh", dto.AdminRefreshRequest{
		RefreshToken: login.RefreshToken,
	})

	assert.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ = json.Marshal(resp.Data)
	var result dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &result))
	assert.NotEmpty(t, result.AccessToken)
	assert.NotEmpty(t, result.RefreshToken)
}

func TestAdminAuthHandler_Profile(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	loginResp := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "test-password-for-testutil-only",
	})

	var resp response.Response
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))

	req := httptest.NewRequest(http.MethodGet, "/api/admin/profile", nil)
	req.Header.Set("Authorization", "Bearer "+login.AccessToken)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ = json.Marshal(resp.Data)
	var profile dto.AdminProfileResponse
	require.NoError(t, json.Unmarshal(data, &profile))
	assert.Equal(t, "admin", profile.Username)
	assert.Equal(t, "owner", profile.Role)
}

func TestAdminAuthHandler_Profile_Unauthorized(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/admin/profile", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAdminAuthHandler_Logout(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	loginResp := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "test-password-for-testutil-only",
	})

	var resp response.Response
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))

	req := httptest.NewRequest(http.MethodPost, "/api/admin/logout", nil)
	req.Header.Set("Authorization", "Bearer "+login.AccessToken)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminAuthHandler_Logout_BlacklistsToken(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	loginResp := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "test-password-for-testutil-only",
	})

	var resp response.Response
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))

	// 登出
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/admin/logout", nil)
	logoutReq.Header.Set("Authorization", "Bearer "+login.AccessToken)
	r.ServeHTTP(httptest.NewRecorder(), logoutReq)

	// 再次使用同一 token 访问受保护接口应被拦截
	profileReq := httptest.NewRequest(http.MethodGet, "/api/admin/profile", nil)
	profileReq.Header.Set("Authorization", "Bearer "+login.AccessToken)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, profileReq)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "token has been revoked")
}

func TestAdminAuthHandler_ChangePassword_Success(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	loginResp := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "test-password-for-testutil-only",
	})

	var resp response.Response
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))

	req := httptest.NewRequest(http.MethodPut, "/api/admin/password", nil)
	req.Header.Set("Authorization", "Bearer "+login.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	body, _ := json.Marshal(dto.AdminChangePasswordRequest{
		OldPassword: "test-password-for-testutil-only",
		NewPassword: "new-password-123",
	})
	req.Body = io.NopCloser(bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// 旧密码应无法登录
	oldLoginResp := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "test-password-for-testutil-only",
	})
	assert.Equal(t, http.StatusUnauthorized, oldLoginResp.Code)

	// 新密码应可登录
	newLoginResp := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "new-password-123",
	})
	assert.Equal(t, http.StatusOK, newLoginResp.Code)
}

func TestAdminAuthHandler_ChangePassword_WrongOldPassword(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	loginResp := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "test-password-for-testutil-only",
	})

	var resp response.Response
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))

	req := httptest.NewRequest(http.MethodPut, "/api/admin/password", nil)
	req.Header.Set("Authorization", "Bearer "+login.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	body, _ := json.Marshal(dto.AdminChangePasswordRequest{
		OldPassword: "wrong-password",
		NewPassword: "new-password-123",
	})
	req.Body = io.NopCloser(bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAdminAuthHandler_ChangePassword_Unauthorized(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	w := performJSONRequest(r, http.MethodPut, "/api/admin/password", dto.AdminChangePasswordRequest{
		OldPassword: "test-password-for-testutil-only",
		NewPassword: "new-password-123",
	})
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAdminAuthHandler_ChangePassword_InvalidRequest(t *testing.T) {
	r, _ := newAdminAuthTestServer(t)
	loginResp := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "test-password-for-testutil-only",
	})

	var resp response.Response
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))

	req := httptest.NewRequest(http.MethodPut, "/api/admin/password", nil)
	req.Header.Set("Authorization", "Bearer "+login.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	body, _ := json.Marshal(map[string]string{
		"old_password": "test-password-for-testutil-only",
		"new_password": "123",
	})
	req.Body = io.NopCloser(bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
