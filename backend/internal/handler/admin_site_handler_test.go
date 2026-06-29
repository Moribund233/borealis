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

func newAdminSiteTestServer(t *testing.T) *gin.Engine {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	adminRepo := repository.NewAdminRepository(db)
	cfgRepo := repository.NewSiteConfigRepository(db)

	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	authService := service.NewAdminAuthService(adminRepo, jwtManager)
	cache := service.NewSiteCache()
	siteService := service.NewAdminSiteService(cfgRepo, cache)

	authHandler := NewAdminAuthHandler(authService)
	siteHandler := NewAdminSiteHandler(siteService)

	admin := r.Group("/api/admin")
	{
		admin.POST("/login", authHandler.Login)

		protected := admin.Group("")
		protected.Use(middleware.AuthRequired(jwtManager))
		{
			protected.GET("/site", siteHandler.GetSiteConfig)
			protected.PUT("/site", siteHandler.UpdateSiteConfig)
		}
	}

	return r
}

func TestAdminSiteHandler_GetSiteConfig(t *testing.T) {
	r := newAdminSiteTestServer(t)
	token := adminLogin(t, r)

	rec := performAdminRequest(r, http.MethodGet, "/api/admin/site", token, nil)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var config dto.AdminSiteConfig
	require.NoError(t, json.Unmarshal(data, &config))
	assert.Equal(t, "~/dev/blog", config.Title)
	assert.Equal(t, "Nexus Chen", config.Author.Name)
}

func TestAdminSiteHandler_UpdateSiteConfig(t *testing.T) {
	r := newAdminSiteTestServer(t)
	token := adminLogin(t, r)

	body := dto.AdminSiteConfig{
		Title:       "Updated Title",
		Description: "Updated Desc",
		Version:     "v9",
		Author: dto.AdminSiteAuthor{
			Name:     "Updated Author",
			Handle:   "@updated",
			Role:     "Role",
			Bio:      "Bio",
			Location: "Loc",
			Email:    "updated@example.com",
		},
		Stats: dto.AdminSiteStats{
			Posts:    "99",
			Reads:    "9k",
			Projects: "9",
			Stars:    "900",
		},
		Social: []dto.AdminSiteSocial{
			{Label: "GitHub", URL: "https://github.com/updated"},
		},
	}

	rec := performAdminRequest(r, http.MethodPut, "/api/admin/site", token, body)
	assert.Equal(t, http.StatusOK, rec.Code)

	// 验证更新已生效
	rec = performAdminRequest(r, http.MethodGet, "/api/admin/site", token, nil)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var config dto.AdminSiteConfig
	require.NoError(t, json.Unmarshal(data, &config))
	assert.Equal(t, "Updated Title", config.Title)
	assert.Equal(t, "@updated", config.Author.Handle)
	assert.Equal(t, "99", config.Stats.Posts)
}
