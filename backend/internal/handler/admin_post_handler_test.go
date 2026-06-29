package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/middleware"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/internal/testutil"
	"github.com/molder/borealis/pkg/jwt"
	"github.com/molder/borealis/pkg/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newAdminPostTestServer(t *testing.T) (*gin.Engine, *jwt.Manager) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	adminRepo := repository.NewAdminRepository(db)
	postRepo := repository.NewPostRepository(db)
	tagRepo := repository.NewTagRepository(db)

	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	authService := service.NewAdminAuthService(adminRepo, jwtManager)
	postService := service.NewAdminPostService(postRepo, tagRepo, nil)

	authHandler := NewAdminAuthHandler(authService)
	postHandler := NewAdminPostHandler(postService)

	admin := r.Group("/api/admin")
	{
		admin.POST("/login", authHandler.Login)

		protected := admin.Group("")
		protected.Use(middleware.AuthRequired(jwtManager))
		{
			protected.GET("/posts", postHandler.List)
			protected.POST("/posts", postHandler.Create)
			protected.GET("/posts/:id", postHandler.GetByID)
			protected.PUT("/posts/:id", postHandler.Update)
			protected.DELETE("/posts/:id", postHandler.Delete)
			protected.POST("/posts/:id/publish", postHandler.Publish)
			protected.POST("/posts/:id/feature", postHandler.Feature)
		}
	}

	return r, jwtManager
}

func adminLogin(t *testing.T, r http.Handler) string {
	t.Helper()
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(dto.AdminLoginRequest{Username: "admin", Password: "test-password-for-testutil-only"})
	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var login dto.AdminLoginResponse
	require.NoError(t, json.Unmarshal(data, &login))
	return login.AccessToken
}

func performAdminRequest(r http.Handler, method, path, token string, body interface{}) *httptest.ResponseRecorder {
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

func TestAdminPostHandler_List(t *testing.T) {
	r, _ := newAdminPostTestServer(t)
	token := adminLogin(t, r)
	w := performAdminRequest(r, http.MethodGet, "/api/admin/posts", token, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var result dto.AdminPostPagination
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, int64(5), result.Total)
	assert.Len(t, result.List, 5)
}

func TestAdminPostHandler_List_Unauthorized(t *testing.T) {
	r, _ := newAdminPostTestServer(t)
	w := performAdminRequest(r, http.MethodGet, "/api/admin/posts", "", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAdminPostHandler_Create(t *testing.T) {
	r, _ := newAdminPostTestServer(t)
	token := adminLogin(t, r)

	w := performAdminRequest(r, http.MethodPost, "/api/admin/posts", token, dto.CreatePostRequest{
		Title:   "Handler Test Post",
		Content: "Handler test content",
		Status:  string(model.PostStatusDraft),
	})

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var post dto.AdminPostDetail
	require.NoError(t, json.Unmarshal(data, &post))
	assert.Equal(t, "handler-test-post", post.Slug)
	assert.Equal(t, "Handler Test Post", post.Title)
}

func TestAdminPostHandler_GetByID(t *testing.T) {
	r, _ := newAdminPostTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/posts", token, nil)
	var resp response.Response
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var list dto.AdminPostPagination
	require.NoError(t, json.Unmarshal(data, &list))
	require.NotEmpty(t, list.List)

	w := performAdminRequest(r, http.MethodGet, "/api/admin/posts/"+list.List[0].ID, token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminPostHandler_Update(t *testing.T) {
	r, _ := newAdminPostTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/posts", token, nil)
	var resp response.Response
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var list dto.AdminPostPagination
	require.NoError(t, json.Unmarshal(data, &list))
	require.NotEmpty(t, list.List)

	w := performAdminRequest(r, http.MethodPut, "/api/admin/posts/"+list.List[0].ID, token, dto.UpdatePostRequest{
		Title:   "Updated by Handler",
		Content: "Updated content",
	})
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminPostHandler_Delete(t *testing.T) {
	r, _ := newAdminPostTestServer(t)
	token := adminLogin(t, r)

	createResp := performAdminRequest(r, http.MethodPost, "/api/admin/posts", token, dto.CreatePostRequest{
		Title:   "To Be Deleted",
		Content: "Content",
	})
	var resp response.Response
	require.NoError(t, json.Unmarshal(createResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var post dto.AdminPostDetail
	require.NoError(t, json.Unmarshal(data, &post))

	w := performAdminRequest(r, http.MethodDelete, "/api/admin/posts/"+post.ID, token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminPostHandler_Publish(t *testing.T) {
	r, _ := newAdminPostTestServer(t)
	token := adminLogin(t, r)

	createResp := performAdminRequest(r, http.MethodPost, "/api/admin/posts", token, dto.CreatePostRequest{
		Title:   "Draft Post",
		Content: "Content",
		Status:  string(model.PostStatusDraft),
	})
	var resp response.Response
	require.NoError(t, json.Unmarshal(createResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var post dto.AdminPostDetail
	require.NoError(t, json.Unmarshal(data, &post))

	w := performAdminRequest(r, http.MethodPost, "/api/admin/posts/"+post.ID+"/publish", token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAdminPostHandler_Feature(t *testing.T) {
	r, _ := newAdminPostTestServer(t)
	token := adminLogin(t, r)

	listResp := performAdminRequest(r, http.MethodGet, "/api/admin/posts", token, nil)
	var resp response.Response
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var list dto.AdminPostPagination
	require.NoError(t, json.Unmarshal(data, &list))
	require.NotEmpty(t, list.List)

	w := performAdminRequest(r, http.MethodPost, "/api/admin/posts/"+list.List[0].ID+"/feature", token, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}
