package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/pkg/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func performRequest(r http.Handler, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAPIHandler_ListPosts(t *testing.T) {
	r, _ := newTestServer(t)
	w := performRequest(r, "GET", "/api/posts")

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var result dto.PostPagination
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, int64(5), result.Total)
}

// category 是公开列表新增的筛选维度，前台 /posts?category= 直接依赖它。
func TestAPIHandler_ListPosts_ByCategory(t *testing.T) {
	r, _ := newTestServer(t)
	w := performRequest(r, "GET", "/api/posts?category=Frontend")

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var result dto.PostPagination
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, int64(1), result.Total)
	require.Len(t, result.List, 1)
	assert.Equal(t, "rsc-truth", result.List[0].Slug)
}

func TestAPIHandler_GetPost(t *testing.T) {
	r, _ := newTestServer(t)
	w := performRequest(r, "GET", "/api/posts/distributed-scheduler")

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var post dto.PostDetail
	require.NoError(t, json.Unmarshal(data, &post))
	assert.Equal(t, "我如何用 Rust 重写 Node.js 服务，性能提升 40 倍", post.Title)
}

func TestAPIHandler_GetPost_NotFound(t *testing.T) {
	r, _ := newTestServer(t)
	w := performRequest(r, "GET", "/api/posts/not-exist")

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAPIHandler_ListProjects(t *testing.T) {
	r, _ := newTestServer(t)
	w := performRequest(r, "GET", "/api/projects")

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var result dto.ProjectPagination
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, int64(7), result.Total)
	assert.Len(t, result.List, 7)
	assert.Equal(t, 1, result.Page)
}

func TestAPIHandler_ListProjects_Paginated(t *testing.T) {
	r, _ := newTestServer(t)
	w := performRequest(r, "GET", "/api/projects?page=2&size=3")

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var result dto.ProjectPagination
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, int64(7), result.Total)
	assert.Len(t, result.List, 3)
	assert.Equal(t, 2, result.Page)
	assert.Equal(t, 3, result.Size)
}

func TestAPIHandler_GetProject(t *testing.T) {
	r, _ := newTestServer(t)
	w := performRequest(r, "GET", "/api/projects/scheduler")

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var project dto.Project
	require.NoError(t, json.Unmarshal(data, &project))
	assert.Equal(t, "scheduler", project.Slug)
}

func TestAPIHandler_GetProject_NotFound(t *testing.T) {
	r, _ := newTestServer(t)
	w := performRequest(r, "GET", "/api/projects/no-such-project")

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// /projects/featured 必须仍然可用：gin 里 :slug 与静态段的注册顺序写反就会
// 把 "featured" 当 slug 吃掉，这条测试是那个顺序的守卫。
func TestAPIHandler_GetFeaturedProject_RouteNotShadowed(t *testing.T) {
	r, _ := newTestServer(t)
	w := performRequest(r, "GET", "/api/projects/featured")

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var project dto.Project
	require.NoError(t, json.Unmarshal(data, &project))
	assert.True(t, project.Featured)
}

func TestAPIHandler_GetArchive(t *testing.T) {
	r, _ := newTestServer(t)
	w := performRequest(r, "GET", "/api/archive")

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var archive []dto.ArchiveYear
	require.NoError(t, json.Unmarshal(data, &archive))
	assert.GreaterOrEqual(t, len(archive), 1)
}

func TestAPIHandler_GetSite(t *testing.T) {
	r, _ := newTestServer(t)
	w := performRequest(r, "GET", "/api/site")

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	data, _ := json.Marshal(resp.Data)
	var site dto.SiteInfo
	require.NoError(t, json.Unmarshal(data, &site))
	assert.Equal(t, "Borealis", site.Title)
}
