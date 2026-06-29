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

func newAdminProjectTestServer(t *testing.T) (*gin.Engine, *jwt.Manager) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	adminRepo := repository.NewAdminRepository(db)
	projectRepo := repository.NewProjectRepository(db)
	tagRepo := repository.NewTagRepository(db)

	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	authService := service.NewAdminAuthService(adminRepo, jwtManager)
	projectService := service.NewAdminProjectService(projectRepo, tagRepo)

	authHandler := NewAdminAuthHandler(authService)
	projectHandler := NewAdminProjectHandler(projectService)

	admin := r.Group("/api/admin")
	{
		admin.POST("/login", authHandler.Login)

		protected := admin.Group("")
		protected.Use(middleware.AuthRequired(jwtManager))
		{
			protected.GET("/projects", projectHandler.List)
			protected.POST("/projects", projectHandler.Create)
			protected.GET("/projects/:id", projectHandler.GetByID)
			protected.PUT("/projects/:id", projectHandler.Update)
			protected.DELETE("/projects/:id", projectHandler.Delete)
			protected.POST("/projects/:id/feature", projectHandler.Feature)
			protected.POST("/projects/:id/unfeature", projectHandler.Unfeature)
		}
	}

	return r, jwtManager
}

func TestAdminProjectHandler_List(t *testing.T) {
	r, _ := newAdminProjectTestServer(t)
	token := adminLogin(t, r)
	w := performAdminRequest(r, http.MethodGet, "/api/admin/projects", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var result dto.AdminProjectPagination
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, int64(7), result.Total)
	assert.Len(t, result.List, 7)
}

func TestAdminProjectHandler_List_Unauthorized(t *testing.T) {
	r, _ := newAdminProjectTestServer(t)
	w := performAdminRequest(r, http.MethodGet, "/api/admin/projects", "", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAdminProjectHandler_Create(t *testing.T) {
	r, _ := newAdminProjectTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodPost, "/api/admin/projects", token, dto.CreateProjectRequest{
		Name:         "Handler Test Project",
		Description:  "Created by handler test",
		Stars:        42,
		Language:     "Go",
		LangColor:    "#00ADD8",
		Icon:         "Zap",
		IconGradient: "linear-gradient(135deg,#00d4ff,#b967ff)",
	})

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var project dto.AdminProjectDetail
	require.NoError(t, json.Unmarshal(data, &project))
	assert.Equal(t, "handler-test-project", project.Slug)
	assert.Equal(t, "Handler Test Project", project.Name)
}

func TestAdminProjectHandler_Create_InvalidRequest(t *testing.T) {
	r, _ := newAdminProjectTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodPost, "/api/admin/projects", token, dto.CreateProjectRequest{
		Name: "",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAdminProjectHandler_GetByID(t *testing.T) {
	r, _ := newAdminProjectTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/projects", token, nil)
	var resp response.Response
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var list dto.AdminProjectPagination
	require.NoError(t, json.Unmarshal(data, &list))
	require.NotEmpty(t, list.List)

	w := performAdminRequest(r, http.MethodGet, "/api/admin/projects/"+list.List[0].ID, token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminProjectHandler_GetByID_NotFound(t *testing.T) {
	r, _ := newAdminProjectTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodGet, "/api/admin/projects/non-existent-id", token, nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAdminProjectHandler_Update(t *testing.T) {
	r, _ := newAdminProjectTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/projects", token, nil)
	var resp response.Response
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var list dto.AdminProjectPagination
	require.NoError(t, json.Unmarshal(data, &list))
	require.NotEmpty(t, list.List)

	w := performAdminRequest(r, http.MethodPut, "/api/admin/projects/"+list.List[0].ID, token, dto.UpdateProjectRequest{
		Name:        "Updated by Handler",
		Description: "Updated description",
	})
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminProjectHandler_Delete(t *testing.T) {
	r, _ := newAdminProjectTestServer(t)
	token := adminLogin(t, r)

	createResp := performAdminRequest(r, http.MethodPost, "/api/admin/projects", token, dto.CreateProjectRequest{
		Name:        "To Be Deleted",
		Description: "Will be deleted",
	})
	var resp response.Response
	require.NoError(t, json.Unmarshal(createResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var project dto.AdminProjectDetail
	require.NoError(t, json.Unmarshal(data, &project))

	w := performAdminRequest(r, http.MethodDelete, "/api/admin/projects/"+project.ID, token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminProjectHandler_Feature(t *testing.T) {
	r, _ := newAdminProjectTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/projects", token, nil)
	var resp response.Response
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var list dto.AdminProjectPagination
	require.NoError(t, json.Unmarshal(data, &list))
	require.NotEmpty(t, list.List)

	w := performAdminRequest(r, http.MethodPost, "/api/admin/projects/"+list.List[0].ID+"/feature", token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminProjectHandler_Unfeature(t *testing.T) {
	r, _ := newAdminProjectTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/projects", token, nil)
	var resp response.Response
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var list dto.AdminProjectPagination
	require.NoError(t, json.Unmarshal(data, &list))
	require.NotEmpty(t, list.List)

	w := performAdminRequest(r, http.MethodPost, "/api/admin/projects/"+list.List[0].ID+"/unfeature", token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}
