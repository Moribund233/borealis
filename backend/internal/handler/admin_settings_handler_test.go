package handler

import (
	"encoding/json"
	"net/http"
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

func newAdminSettingsTestServer(t *testing.T) *gin.Engine {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	adminRepo := repository.NewAdminRepository(db)
	cfgRepo := repository.NewSiteConfigRepository(db)

	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	authService := service.NewAdminAuthService(adminRepo, jwtManager)
	settingsService := service.NewAdminSettingsService(cfgRepo, nil)

	authHandler := NewAdminAuthHandler(authService)
	settingsHandler := NewAdminSettingsHandler(settingsService)

	admin := r.Group("/api/admin")
	{
		admin.POST("/login", authHandler.Login)

		protected := admin.Group("")
		protected.Use(middleware.AuthRequired(jwtManager))
		{
			protected.GET("/settings", settingsHandler.GetSettings)
			protected.PUT("/settings", settingsHandler.UpdateSettings)
		}
	}

	return r
}

func TestAdminSettingsHandler_GetSettings(t *testing.T) {
	r := newAdminSettingsTestServer(t)
	token := adminLogin(t, r)

	rec := performAdminRequest(r, http.MethodGet, "/api/admin/settings", token, nil)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var settings dto.AdminSystemSettings
	require.NoError(t, json.Unmarshal(data, &settings))
	assert.True(t, settings.RSS)
	assert.True(t, settings.Comments)
	assert.Equal(t, "Borealis", settings.SEO.Title)
}

func TestAdminSettingsHandler_UpdateSettings(t *testing.T) {
	r := newAdminSettingsTestServer(t)
	token := adminLogin(t, r)

	body := dto.AdminSystemSettings{
		SEO: dto.AdminSEOSettings{
			Title:       "Updated SEO Title",
			Description: "Updated SEO Desc",
			Keywords:    "updated, keywords",
		},
		RSS:      false,
		Comments: false,
		Backup:   true,
	}

	rec := performAdminRequest(r, http.MethodPut, "/api/admin/settings", token, body)
	assert.Equal(t, http.StatusOK, rec.Code)

	// 验证更新已生效
	rec = performAdminRequest(r, http.MethodGet, "/api/admin/settings", token, nil)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var settings dto.AdminSystemSettings
	require.NoError(t, json.Unmarshal(data, &settings))
	assert.Equal(t, "Updated SEO Title", settings.SEO.Title)
	assert.False(t, settings.RSS)
	assert.True(t, settings.Backup)
}
