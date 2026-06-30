package handler

import (
	"encoding/json"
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

func newAdminDashboardTestServer(t *testing.T) (*gin.Engine, *jwt.Manager) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	adminRepo := repository.NewAdminRepository(db)
	postRepo := repository.NewPostRepository(db)
	projectRepo := repository.NewProjectRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)

	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	authService := service.NewAdminAuthService(adminRepo, jwtManager)
	commentRepo := repository.NewCommentRepository(db)
	dashboardService := service.NewAdminDashboardService(postRepo, projectRepo, tagRepo, categoryRepo, commentRepo)

	authHandler := NewAdminAuthHandler(authService)
	dashboardHandler := NewAdminDashboardHandler(dashboardService)

	admin := r.Group("/api/admin")
	{
		admin.POST("/login", authHandler.Login)
		admin.POST("/refresh", authHandler.Refresh)

		protected := admin.Group("")
		protected.Use(middleware.AuthRequired(jwtManager))
		{
			protected.GET("/dashboard", dashboardHandler.GetDashboard)
		}
	}

	return r, jwtManager
}

func TestAdminDashboardHandler_GetDashboard(t *testing.T) {
	r, _ := newAdminDashboardTestServer(t)

	// 先登录获取 token
	loginResp := performJSONRequest(r, http.MethodPost, "/api/admin/login", dto.AdminLoginRequest{
		Username: "admin",
		Password: "test-password-for-testutil-only",
	})
	var resp response.Response
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))

	// 访问仪表盘
	req := httptest.NewRequest(http.MethodGet, "/api/admin/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+login.AccessToken)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ = json.Marshal(resp.Data)
	var dashboard dto.AdminDashboardResponse
	require.NoError(t, json.Unmarshal(data, &dashboard))

	assert.Equal(t, int64(5), dashboard.Stats.TotalPosts)
	assert.Equal(t, int64(7), dashboard.Stats.TotalProjects)
	assert.GreaterOrEqual(t, dashboard.Stats.TotalTags, int64(10))
	assert.Equal(t, int64(6), dashboard.Stats.TotalCategories)
	assert.Len(t, dashboard.RecentPosts, 5)
	assert.Len(t, dashboard.RecentProjects, 5)
}

func TestAdminDashboardHandler_GetDashboard_Unauthorized(t *testing.T) {
	r, _ := newAdminDashboardTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/admin/dashboard", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
