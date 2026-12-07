package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/testutil"
	"github.com/molder/borealis/pkg/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// newRouterTestServer 用真实的 buildRouter 装配整套路由，只把数据目录指向临时路径。
//
// 权限相关的缺陷（漏挂中间件、分组挂错前缀）只存在于装配代码里，单元测试测不到，
// 所以这里必须走真实路由表。
func newRouterTestServer(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()

	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)

	tmp := t.TempDir()
	cfg := &config.Config{
		DBPath:                tmp + "/borealis.db",
		UploadDir:             tmp + "/uploads",
		MaxUploadSize:         10 * 1024 * 1024,
		MaxBodySize:           10 * 1024 * 1024,
		RateLimitRPS:          1000,
		RateLimitBurst:        1000,
		CORSAllowedOrigins:    "*",
		JWTSecret:             "router-test-secret",
		JWTExpireHours:        1,
		JWTRefreshExpireHours: 2,
		LogLevel:              "error",
	}

	r, err := buildRouter(cfg, db)
	require.NoError(t, err)
	return r, db
}

// createAdminWithRole 建一个指定角色的管理员账号。仓库层没有"建指定角色"的方法，
// 因为生产只会创建 owner，editor 需要人工分配，所以直接用 GORM 落库。
func createAdminWithRole(t *testing.T, db *gorm.DB, username string, role model.AdminRole) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("password-for-role-test"), bcrypt.DefaultCost)
	require.NoError(t, err)

	admin := model.Admin{
		Username:     username,
		PasswordHash: string(hash),
		Email:        username + "@example.com",
		Role:         role,
	}
	require.NoError(t, db.Create(&admin).Error)
}

// loginAs 用指定账号登录并返回 access token。
func loginAs(t *testing.T, r http.Handler, username, password string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, json.NewEncoder(&buf).Encode(dto.AdminLoginRequest{
		Username: username,
		Password: password,
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// editorToken 准备一个 editor 账号并返回其 access token。
func editorToken(t *testing.T, r http.Handler, db *gorm.DB) string {
	t.Helper()
	createAdminWithRole(t, db, "editor-user", model.AdminRoleEditor)

	w := loginAs(t, r, "editor-user", "password-for-role-test")
	require.Equal(t, http.StatusOK, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))
	require.Equal(t, string(model.AdminRoleEditor), login.Role)
	return login.AccessToken
}

// ownerToken 返回 seed 出来的默认 owner 账号的 access token。
func ownerToken(t *testing.T, r http.Handler) string {
	t.Helper()
	w := loginAs(t, r, "admin", "test-password-for-testutil-only")
	require.Equal(t, http.StatusOK, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))
	require.Equal(t, string(model.AdminRoleOwner), login.Role)
	return login.AccessToken
}

// loginToken 登录指定账号并返回 access token；失败时直接终止当前测试。
func loginToken(t *testing.T, r http.Handler, username, password string) string {
	t.Helper()
	w := loginAs(t, r, username, password)
	require.Equal(t, http.StatusOK, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))
	return login.AccessToken
}

func doRequest(r http.Handler, method, path, token string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// 内容与日常运维属于 editor 的职责范围，这些路由必须对 editor 开放。
func TestRouter_EditorCanReachContentRoutes(t *testing.T) {
	r, db := newRouterTestServer(t)
	token := editorToken(t, r, db)

	paths := []string{
		"/api/admin/dashboard",
		"/api/admin/profile",
		"/api/admin/posts",
		"/api/admin/projects",
		"/api/admin/tags",
		"/api/admin/assets",
		"/api/admin/comments",
		"/api/admin/contribution",
	}

	for _, p := range paths {
		w := doRequest(r, http.MethodGet, p, token, nil)
		assert.Equalf(t, http.StatusOK, w.Code, "editor 应能访问 %s，实际 %d", p, w.Code)
	}
}

// 站点级配置与整站数据处置属于 owner：editor 拿到这些能力就能改掉全站文案、
// 导走全部数据，或者用一次整体覆盖把线上配置写坏。
func TestRouter_EditorIsForbiddenOnOwnerRoutes(t *testing.T) {
	r, db := newRouterTestServer(t)
	token := editorToken(t, r, db)

	cases := []struct{ method, path string }{
		{http.MethodGet, "/api/admin/users"},
		{http.MethodPost, "/api/admin/users"},
		{http.MethodPut, "/api/admin/users/whatever"},
		{http.MethodPut, "/api/admin/users/whatever/password"},
		{http.MethodDelete, "/api/admin/users/whatever"},
		{http.MethodGet, "/api/admin/site"},
		{http.MethodPut, "/api/admin/site"},
		{http.MethodGet, "/api/admin/navigation"},
		{http.MethodPut, "/api/admin/navigation"},
		{http.MethodGet, "/api/admin/settings"},
		{http.MethodPut, "/api/admin/settings"},
		{http.MethodGet, "/api/admin/backups"},
		{http.MethodPost, "/api/admin/backup"},
		{http.MethodGet, "/api/admin/backups/whatever.db"},
		{http.MethodDelete, "/api/admin/backups/whatever.db"},
		{http.MethodGet, "/api/admin/export"},
	}

	for _, c := range cases {
		w := doRequest(r, c.method, c.path, token, map[string]any{})
		assert.Equalf(t, http.StatusForbidden, w.Code, "%s %s 对 editor 应返回 403，实际 %d", c.method, c.path, w.Code)
	}
}

// owner 必须能完整访问自己的路由，否则这套权限划分就是把管理员自己锁在门外。
func TestRouter_OwnerCanAccessOwnerRoutes(t *testing.T) {
	r, _ := newRouterTestServer(t)
	token := ownerToken(t, r)

	paths := []string{
		"/api/admin/users",
		"/api/admin/site",
		"/api/admin/navigation",
		"/api/admin/settings",
		"/api/admin/backups",
		"/api/admin/export",
	}

	for _, p := range paths {
		w := doRequest(r, http.MethodGet, p, token, nil)
		assert.Equalf(t, http.StatusOK, w.Code, "owner 应能访问 %s，实际 %d", p, w.Code)
	}
}

// owner 与 editor 共用一套鉴权，owner 也必须能进内容路由。
func TestRouter_OwnerCanReachContentRoutes(t *testing.T) {
	r, _ := newRouterTestServer(t)
	token := ownerToken(t, r)

	for _, p := range []string{"/api/admin/posts", "/api/admin/tags", "/api/admin/dashboard"} {
		w := doRequest(r, http.MethodGet, p, token, nil)
		assert.Equalf(t, http.StatusOK, w.Code, "owner 应能访问 %s，实际 %d", p, w.Code)
	}
}

// 没登录时先 401，而不是 403：否则匿名请求会被告知"这个路径存在但你没权限"。
func TestRouter_OwnerRoutesRejectAnonymous(t *testing.T) {
	r, _ := newRouterTestServer(t)

	for _, p := range []string{"/api/admin/users", "/api/admin/settings", "/api/admin/site", "/api/admin/backups", "/api/admin/export"} {
		w := doRequest(r, http.MethodGet, p, "", nil)
		assert.Equalf(t, http.StatusUnauthorized, w.Code, "%s 匿名访问应 401，实际 %d", p, w.Code)
	}
}

// editor 改自己的用户名与密码是正常运维，不能因为分组划分一起锁掉。
func TestRouter_EditorCanUpdateOwnProfile(t *testing.T) {
	r, db := newRouterTestServer(t)
	token := editorToken(t, r, db)

	body := dto.AdminUpdateProfileRequest{Username: "editor-renamed", Email: "editor@example.com"}
	w := doRequest(r, http.MethodPut, "/api/admin/profile", token, body)
	assert.Equal(t, http.StatusOK, w.Code)

	var updated model.Admin
	require.NoError(t, db.Where("username = ?", "editor-renamed").First(&updated).Error)

	// 改名不应顺手改掉角色：权限来自角色，改了角色会让这次改名的后果超出预期。
	assert.Equal(t, model.AdminRoleEditor, updated.Role)
}

// 管理员认证路由必须保持公开，否则没人能拿到第一个令牌。
func TestRouter_LoginRemainsPublic(t *testing.T) {
	r, _ := newRouterTestServer(t)

	w := loginAs(t, r, "admin", "test-password-for-testutil-only")
	assert.Equal(t, http.StatusOK, w.Code)
}

// 收尾：确认这次重构没有顺手改坏公开路由。
func TestRouter_PublicRoutesStillWork(t *testing.T) {
	r, _ := newRouterTestServer(t)

	for _, p := range []string{"/api/site", "/api/navigation", "/api/posts", "/api/projects", "/api/archive", "/api/tags", "/api/categories", "/api/search?q=go"} {
		w := doRequest(r, http.MethodGet, p, "", nil)
		assert.Equalf(t, http.StatusOK, w.Code, "%s 应 200，实际 %d", p, w.Code)
	}
}

// 限流必须按真实连接 IP 计数。Gin 默认信任所有代理，直连部署时客户端可以
// 每次换一个 X-Forwarded-For 伪造不同来源，把每个 IP 的令牌桶都换成新的，
// 从而完全绕过限流（登录爆破、10MB 请求体放大都靠这层兜底）。
func TestRouter_RateLimitIgnoresSpoofedForwardedFor(t *testing.T) {
	db := testutil.NewTestDB(t)
	gin.SetMode(gin.TestMode)

	tmp := t.TempDir()
	cfg := &config.Config{
		DBPath:                tmp + "/borealis.db",
		UploadDir:             tmp + "/uploads",
		MaxUploadSize:         10 * 1024 * 1024,
		MaxBodySize:           10 * 1024 * 1024,
		RateLimitRPS:          1,
		RateLimitBurst:        1,
		CORSAllowedOrigins:    "*",
		JWTSecret:             "router-test-secret",
		JWTExpireHours:        1,
		JWTRefreshExpireHours: 2,
		LogLevel:              "error",
	}
	r, err := buildRouter(cfg, db)
	require.NoError(t, err)

	codes := make([]int, 0, 2)
	for _, spoofed := range []string{"198.51.100.1", "198.51.100.2"} {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.RemoteAddr = "192.0.2.10:1234"
		req.Header.Set("X-Forwarded-For", spoofed)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		codes = append(codes, w.Code)
	}

	require.Equal(t, http.StatusOK, codes[0], "第一次请求应放行")
	assert.Equal(t, http.StatusTooManyRequests, codes[1],
		"只换 X-Forwarded-For 不应获得新的限流桶；第二次请求应 429")
}

// 安全响应头属于路由装配，必须验证真实 buildRouter 而不是 handler 测试自己搭的引擎。
func TestRouter_SetsNoSniffHeader(t *testing.T) {
	r, _ := newRouterTestServer(t)

	w := doRequest(r, http.MethodGet, "/health", "", nil)
	assert.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
}

// owner 通过 API 创建 editor、重置密码、改角色、删号，并验证 editor 始终进不了账号管理路由。
func TestRouter_OwnerManagesAdminAccounts(t *testing.T) {
	r, db := newRouterTestServer(t)
	owner := ownerToken(t, r)

	// 请求校验：短密码与非法角色都在 handler 层被拦下。
	w := doRequest(r, http.MethodPost, "/api/admin/users", owner, dto.CreateAdminUserRequest{
		Username: "writer", Password: "123",
	})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	w = doRequest(r, http.MethodPost, "/api/admin/users", owner, dto.CreateAdminUserRequest{
		Username: "writer", Password: "writer-pass", Role: "root",
	})
	assert.Equal(t, http.StatusBadRequest, w.Code)

	w = doRequest(r, http.MethodPost, "/api/admin/users", owner, dto.CreateAdminUserRequest{
		Username: "writer", Email: "writer@example.com", Password: "writer-pass", Role: "editor",
	})
	require.Equal(t, http.StatusOK, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var created dto.AdminUserItem
	require.NoError(t, json.Unmarshal(data, &created))
	require.NotEmpty(t, created.ID)
	assert.Equal(t, "editor", created.Role)

	// 新账号可以登录，但 editor 不能管理账号。
	editor := loginToken(t, r, "writer", "writer-pass")
	w = doRequest(r, http.MethodGet, "/api/admin/users", editor, nil)
	assert.Equal(t, http.StatusForbidden, w.Code)

	// owner 重置密码后：旧密码 401，新密码可登录。
	w = doRequest(r, http.MethodPut, "/api/admin/users/"+created.ID+"/password", owner,
		dto.ResetAdminUserPasswordRequest{NewPassword: "new-writer-pass"})
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, http.StatusUnauthorized, loginAs(t, r, "writer", "writer-pass").Code)
	loginToken(t, r, "writer", "new-writer-pass")

	// owner 可以改名与提权。
	w = doRequest(r, http.MethodPut, "/api/admin/users/"+created.ID, owner, dto.UpdateAdminUserRequest{
		Username: "writer-renamed", Email: "renamed@example.com", Role: "owner",
	})
	require.Equal(t, http.StatusOK, w.Code)

	var self model.Admin
	require.NoError(t, db.Where("username = ?", "admin").First(&self).Error)

	// 不能删除自己，也不能改自己的角色。
	w = doRequest(r, http.MethodDelete, "/api/admin/users/"+self.ID, owner, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	w = doRequest(r, http.MethodPut, "/api/admin/users/"+self.ID, owner, dto.UpdateAdminUserRequest{
		Username: "admin", Role: "editor",
	})
	assert.Equal(t, http.StatusBadRequest, w.Code)

	// 删除 writer 后不能再登录。
	w = doRequest(r, http.MethodDelete, "/api/admin/users/"+created.ID, owner, nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, http.StatusUnauthorized, loginAs(t, r, "writer-renamed", "new-writer-pass").Code)
}

// 部署在 openresty 网关之后时，app 必须采信网关写入的 X-Forwarded-For，
// 否则所有用户会挤在网关这一个 IP 的限流桶里。这里用两个不同的转发 IP 证明
// TRUSTED_PROXIES 生效：如果配置被忽略，第二次请求会共用同一个桶并返回 429。
func TestRouter_TrustedProxyUsesForwardedFor(t *testing.T) {
	db := testutil.NewTestDB(t)
	gin.SetMode(gin.TestMode)

	tmp := t.TempDir()
	cfg := &config.Config{
		DBPath:                tmp + "/borealis.db",
		UploadDir:             tmp + "/uploads",
		MaxUploadSize:         10 * 1024 * 1024,
		MaxBodySize:           10 * 1024 * 1024,
		RateLimitRPS:          1,
		RateLimitBurst:        1,
		TrustedProxies:        "192.0.2.0/24",
		CORSAllowedOrigins:    "*",
		JWTSecret:             "router-test-secret",
		JWTExpireHours:        1,
		JWTRefreshExpireHours: 2,
		LogLevel:              "error",
	}
	r, err := buildRouter(cfg, db)
	require.NoError(t, err)

	codes := make([]int, 0, 2)
	for _, forwarded := range []string{"198.51.100.1", "198.51.100.2"} {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.RemoteAddr = "192.0.2.10:1234"
		req.Header.Set("X-Forwarded-For", forwarded)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		codes = append(codes, w.Code)
	}

	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, codes,
		"网关转发的不同客户端 IP 应各自拥有独立的限流桶")
}

// 写错的代理网段必须在启动时暴露，而不是悄悄退化成不信任任何代理。
func TestRouter_InvalidTrustedProxiesReturnsError(t *testing.T) {
	db := testutil.NewTestDB(t)
	gin.SetMode(gin.TestMode)

	tmp := t.TempDir()
	cfg := &config.Config{
		DBPath:                tmp + "/borealis.db",
		UploadDir:             tmp + "/uploads",
		MaxUploadSize:         10 * 1024 * 1024,
		MaxBodySize:           10 * 1024 * 1024,
		RateLimitRPS:          1,
		RateLimitBurst:        1,
		TrustedProxies:        "not-an-ip",
		CORSAllowedOrigins:    "*",
		JWTSecret:             "router-test-secret",
		JWTExpireHours:        1,
		JWTRefreshExpireHours: 2,
		LogLevel:              "error",
	}

	_, err := buildRouter(cfg, db)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "TRUSTED_PROXIES")
}
