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

func newAdminTagTestServer(t *testing.T) (*gin.Engine, *jwt.Manager) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	adminRepo := repository.NewAdminRepository(db)
	tagRepo := repository.NewTagRepository(db)

	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	authService := service.NewAdminAuthService(adminRepo, jwtManager)
	tagService := service.NewAdminTagService(tagRepo)

	authHandler := NewAdminAuthHandler(authService)
	tagHandler := NewAdminTagHandler(tagService)

	admin := r.Group("/api/admin")
	{
		admin.POST("/login", authHandler.Login)

		protected := admin.Group("")
		protected.Use(middleware.AuthRequired(jwtManager))
		{
			protected.GET("/tags", tagHandler.List)
			protected.POST("/tags", tagHandler.Create)
			protected.GET("/tags/:id", tagHandler.GetByID)
			protected.PUT("/tags/:id", tagHandler.Update)
			protected.DELETE("/tags/:id", tagHandler.Delete)
		}
	}

	return r, jwtManager
}

func TestAdminTagHandler_List(t *testing.T) {
	r, _ := newAdminTagTestServer(t)
	token := adminLogin(t, r)
	w := performAdminRequest(r, http.MethodGet, "/api/admin/tags", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var result dto.AdminTagPagination
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, int64(34), result.Total)
	assert.Len(t, result.List, 10)
}

func TestAdminTagHandler_List_Unauthorized(t *testing.T) {
	r, _ := newAdminTagTestServer(t)
	w := performAdminRequest(r, http.MethodGet, "/api/admin/tags", "", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAdminTagHandler_Create(t *testing.T) {
	r, _ := newAdminTagTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodPost, "/api/admin/tags", token, dto.CreateTagRequest{
		Label:     "HandlerTag",
		ClassName: "handler",
		Color:     "#123456",
	})

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var tag dto.AdminTagDetail
	require.NoError(t, json.Unmarshal(data, &tag))
	assert.Equal(t, "HandlerTag", tag.Label)
	assert.Equal(t, "handler", tag.ClassName)
}

func TestAdminTagHandler_Create_InvalidRequest(t *testing.T) {
	r, _ := newAdminTagTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodPost, "/api/admin/tags", token, dto.CreateTagRequest{
		Label: "",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAdminTagHandler_GetByID(t *testing.T) {
	r, _ := newAdminTagTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/tags", token, nil)
	var resp response.Response
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var list dto.AdminTagPagination
	require.NoError(t, json.Unmarshal(data, &list))
	require.NotEmpty(t, list.List)

	w := performAdminRequest(r, http.MethodGet, "/api/admin/tags/"+list.List[0].ID, token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminTagHandler_GetByID_NotFound(t *testing.T) {
	r, _ := newAdminTagTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodGet, "/api/admin/tags/non-existent-id", token, nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAdminTagHandler_Update(t *testing.T) {
	r, _ := newAdminTagTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/tags", token, nil)
	var resp response.Response
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var list dto.AdminTagPagination
	require.NoError(t, json.Unmarshal(data, &list))
	require.NotEmpty(t, list.List)

	w := performAdminRequest(r, http.MethodPut, "/api/admin/tags/"+list.List[0].ID, token, dto.UpdateTagRequest{
		Label:     "UpdatedByHandler",
		ClassName: "updated",
		Color:     "#abcdef",
	})
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminTagHandler_Delete(t *testing.T) {
	r, _ := newAdminTagTestServer(t)
	token := adminLogin(t, r)

	createResp := performAdminRequest(r, http.MethodPost, "/api/admin/tags", token, dto.CreateTagRequest{
		Label: "ToBeDeletedHandler",
	})
	var resp response.Response
	require.NoError(t, json.Unmarshal(createResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var tag dto.AdminTagDetail
	require.NoError(t, json.Unmarshal(data, &tag))

	w := performAdminRequest(r, http.MethodDelete, "/api/admin/tags/"+tag.ID, token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminTagHandler_Delete_Referenced(t *testing.T) {
	r, _ := newAdminTagTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/tags", token, nil)
	var resp response.Response
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var list dto.AdminTagPagination
	require.NoError(t, json.Unmarshal(data, &list))
	require.NotEmpty(t, list.List)

	w := performAdminRequest(r, http.MethodDelete, "/api/admin/tags/"+list.List[0].ID, token, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
