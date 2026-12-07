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

func newAdminCategoryTestServer(t *testing.T) (*gin.Engine, *jwt.Manager) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	adminRepo := repository.NewAdminRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)

	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	authService := service.NewAdminAuthService(adminRepo, jwtManager)
	categoryService := service.NewAdminCategoryService(categoryRepo)

	authHandler := NewAdminAuthHandler(authService)
	categoryHandler := NewAdminCategoryHandler(categoryService)

	admin := r.Group("/api/admin")
	{
		admin.POST("/login", authHandler.Login)

		protected := admin.Group("")
		protected.Use(middleware.AuthRequired(jwtManager))
		{
			protected.GET("/categories", categoryHandler.List)
			protected.POST("/categories", categoryHandler.Create)
			protected.GET("/categories/:id", categoryHandler.GetByID)
			protected.PUT("/categories/:id", categoryHandler.Update)
			protected.DELETE("/categories/:id", categoryHandler.Delete)
		}
	}

	return r, jwtManager
}

func decodeCategoryPagination(t *testing.T, body []byte) dto.AdminCategoryPagination {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(body, &resp))
	data, err := json.Marshal(resp.Data)
	require.NoError(t, err)
	var result dto.AdminCategoryPagination
	require.NoError(t, json.Unmarshal(data, &result))
	return result
}

func TestAdminCategoryHandler_List(t *testing.T) {
	r, _ := newAdminCategoryTestServer(t)
	token := adminLogin(t, r)
	w := performAdminRequest(r, http.MethodGet, "/api/admin/categories", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	result := decodeCategoryPagination(t, w.Body.Bytes())
	assert.Equal(t, int64(6), result.Total)
	assert.Len(t, result.List, 6)
}

func TestAdminCategoryHandler_List_Unauthorized(t *testing.T) {
	r, _ := newAdminCategoryTestServer(t)
	w := performAdminRequest(r, http.MethodGet, "/api/admin/categories", "", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAdminCategoryHandler_Create(t *testing.T) {
	r, _ := newAdminCategoryTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodPost, "/api/admin/categories", token, dto.CreateCategoryRequest{
		Label: "Handler Category",
		Color: "#123456",
		IsNew: true,
	})

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var category dto.AdminCategoryDetail
	require.NoError(t, json.Unmarshal(data, &category))
	assert.Equal(t, "Handler Category", category.Label)
	assert.Equal(t, "#123456", category.Color)
	assert.True(t, category.IsNew)
}

func TestAdminCategoryHandler_Create_InvalidRequest(t *testing.T) {
	r, _ := newAdminCategoryTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodPost, "/api/admin/categories", token, dto.CreateCategoryRequest{Label: ""})
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAdminCategoryHandler_Create_Duplicate(t *testing.T) {
	r, _ := newAdminCategoryTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodPost, "/api/admin/categories", token, dto.CreateCategoryRequest{Label: "Frontend"})
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Contains(t, resp.Message, "category label already exists")
}

func TestAdminCategoryHandler_GetByID(t *testing.T) {
	r, _ := newAdminCategoryTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/categories", token, nil)
	list := decodeCategoryPagination(t, listResp.Body.Bytes())
	require.NotEmpty(t, list.List)

	w := performAdminRequest(r, http.MethodGet, "/api/admin/categories/"+list.List[0].ID, token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminCategoryHandler_GetByID_NotFound(t *testing.T) {
	r, _ := newAdminCategoryTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodGet, "/api/admin/categories/non-existent-id", token, nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAdminCategoryHandler_Update(t *testing.T) {
	r, _ := newAdminCategoryTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/categories", token, nil)
	list := decodeCategoryPagination(t, listResp.Body.Bytes())
	require.NotEmpty(t, list.List)
	id := list.List[0].ID

	w := performAdminRequest(r, http.MethodPut, "/api/admin/categories/"+id, token, dto.UpdateCategoryRequest{
		Label: "Renamed Category",
		Color: "#abcdef",
	})
	assert.Equal(t, http.StatusOK, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var category dto.AdminCategoryDetail
	require.NoError(t, json.Unmarshal(data, &category))
	assert.Equal(t, "Renamed Category", category.Label)
}

func TestAdminCategoryHandler_Update_NotFound(t *testing.T) {
	r, _ := newAdminCategoryTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodPut, "/api/admin/categories/non-existent-id", token, dto.UpdateCategoryRequest{Label: "X"})
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAdminCategoryHandler_Delete(t *testing.T) {
	r, _ := newAdminCategoryTestServer(t)
	token := adminLogin(t, r)

	// 现建一个空分类再删它，而不是删列表里的第一条：seed 的分类下都挂着文章，
	// 删除会被引用护栏挡下（那是另一条测试要验证的行为），这里只想验证删除本身。
	created := performAdminRequest(r, http.MethodPost, "/api/admin/categories", token, dto.CreateCategoryRequest{
		Label: "Deletable Category",
		Color: "#123456",
	})
	require.Equal(t, http.StatusOK, created.Code)

	var createResp response.Response
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createResp))
	createData, err := json.Marshal(createResp.Data)
	require.NoError(t, err)
	var category dto.AdminCategoryDetail
	require.NoError(t, json.Unmarshal(createData, &category))
	require.NotEmpty(t, category.ID)

	w := performAdminRequest(r, http.MethodDelete, "/api/admin/categories/"+category.ID, token, nil)
	assert.Equal(t, http.StatusOK, w.Code)

	after := performAdminRequest(r, http.MethodGet, "/api/admin/categories/"+category.ID, token, nil)
	assert.Equal(t, http.StatusNotFound, after.Code)
}
