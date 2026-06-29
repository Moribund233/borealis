package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/response"
	"github.com/stretchr/testify/assert"
)

func TestRequestLogger_PublicRequest_NoAdminID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))

	r := gin.New()
	r.Use(RequestLogger())
	r.GET("/public", func(c *gin.Context) {
		response.OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/public", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	logOutput := buf.String()
	assert.Contains(t, logOutput, "request")
	assert.Contains(t, logOutput, "path=/public")
	assert.NotContains(t, logOutput, "admin_id")
}

func TestRequestLogger_AuthenticatedRequest_LogsAdminID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))

	r := gin.New()
	r.Use(RequestLogger())
	r.GET("/admin/profile", func(c *gin.Context) {
		c.Set(AuthContextKey, AuthInfo{
			AdminID:   "admin-001",
			Username:  "admin",
			Role:      "owner",
			TokenID:   "token-001",
			ExpiresAt: time.Now().Add(time.Hour),
		})
		response.OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/profile", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	logOutput := buf.String()
	assert.Contains(t, logOutput, "request")
	assert.Contains(t, logOutput, "admin_id=admin-001")
}
