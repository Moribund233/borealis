package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/jwt"
	"github.com/molder/borealis/pkg/response"
	"github.com/stretchr/testify/assert"
)

func newTestJWTManager(t *testing.T) *jwt.Manager {
	t.Helper()
	return jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
}

func TestAuthRequired_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := newTestJWTManager(t)
	token, _, err := m.GeneratePair("admin-001", "admin", "owner")
	requireNoError(t, err)

	r := gin.New()
	r.GET("/protected", AuthRequired(m), func(c *gin.Context) {
		info, ok := GetAuthInfo(c)
		assert.True(t, ok)
		assert.Equal(t, "admin-001", info.AdminID)
		assert.Equal(t, "admin", info.Username)
		assert.Equal(t, "owner", info.Role)
		response.OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuthRequired_MissingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := newTestJWTManager(t)

	r := gin.New()
	r.GET("/protected", AuthRequired(m), func(c *gin.Context) {
		response.OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthRequired_InvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := newTestJWTManager(t)

	r := gin.New()
	r.GET("/protected", AuthRequired(m), func(c *gin.Context) {
		response.OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthRequired_WrongTokenType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := newTestJWTManager(t)
	_, refresh, err := m.GeneratePair("admin-001", "admin", "owner")
	requireNoError(t, err)

	r := gin.New()
	r.GET("/protected", AuthRequired(m), func(c *gin.Context) {
		response.OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+refresh)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthRequired_BlacklistedToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := newTestJWTManager(t)
	token, _, err := m.GeneratePair("admin-001", "admin", "owner")
	requireNoError(t, err)

	claims, err := m.ParseAccessToken(token)
	requireNoError(t, err)
	m.Blacklist(claims.TokenID, claims.ExpiresAt.Time)

	r := gin.New()
	r.GET("/protected", AuthRequired(m), func(c *gin.Context) {
		response.OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "token has been revoked")
}

func TestRoleRequired_Allowed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := newTestJWTManager(t)
	token, _, err := m.GeneratePair("admin-001", "admin", "owner")
	requireNoError(t, err)

	r := gin.New()
	admin := r.Group("/admin")
	admin.Use(AuthRequired(m))
	admin.Use(RoleRequired("owner"))
	admin.GET("/users", func(c *gin.Context) {
		response.OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRoleRequired_Forbidden(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := newTestJWTManager(t)
	token, _, err := m.GeneratePair("admin-001", "editor", "editor")
	requireNoError(t, err)

	r := gin.New()
	admin := r.Group("/admin")
	admin.Use(AuthRequired(m))
	admin.Use(RoleRequired("owner"))
	admin.GET("/users", func(c *gin.Context) {
		response.OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestExtractBearerToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/test", func(c *gin.Context) {
		token := extractBearerToken(c)
		c.String(http.StatusOK, token)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer token123")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, "token123", w.Body.String())
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
