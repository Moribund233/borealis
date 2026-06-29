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

func newAdminNavigationTestServer(t *testing.T) *gin.Engine {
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
	navService := service.NewAdminNavigationService(cfgRepo, cache)

	authHandler := NewAdminAuthHandler(authService)
	navHandler := NewAdminNavigationHandler(navService)

	admin := r.Group("/api/admin")
	{
		admin.POST("/login", authHandler.Login)

		protected := admin.Group("")
		protected.Use(middleware.AuthRequired(jwtManager))
		{
			protected.GET("/navigation", navHandler.GetNavigation)
			protected.PUT("/navigation", navHandler.UpdateNavigation)
		}
	}

	return r
}

func TestAdminNavigationHandler_GetNavigation(t *testing.T) {
	r := newAdminNavigationTestServer(t)
	token := adminLogin(t, r)

	rec := performAdminRequest(r, http.MethodGet, "/api/admin/navigation", token, nil)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var nav dto.AdminNavigation
	require.NoError(t, json.Unmarshal(data, &nav))
	assert.Len(t, nav.Explorer, 4)
	assert.Len(t, nav.Links, 3)
}

func TestAdminNavigationHandler_UpdateNavigation(t *testing.T) {
	r := newAdminNavigationTestServer(t)
	token := adminLogin(t, r)

	body := dto.AdminNavigation{
		Explorer: []dto.AdminNavItem{
			{Label: "home/", Path: "/"},
		},
		Links: []dto.AdminNavItem{
			{Label: "rss.xml", Path: "/rss.xml"},
		},
	}

	rec := performAdminRequest(r, http.MethodPut, "/api/admin/navigation", token, body)
	assert.Equal(t, http.StatusOK, rec.Code)

	// 验证更新已生效
	rec = performAdminRequest(r, http.MethodGet, "/api/admin/navigation", token, nil)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var nav dto.AdminNavigation
	require.NoError(t, json.Unmarshal(data, &nav))
	require.Len(t, nav.Explorer, 1)
	assert.Equal(t, "home/", nav.Explorer[0].Label)
	require.Len(t, nav.Links, 1)
	assert.Equal(t, "/rss.xml", nav.Links[0].Path)
}
