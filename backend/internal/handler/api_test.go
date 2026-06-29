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
	var projects []dto.Project
	require.NoError(t, json.Unmarshal(data, &projects))
	assert.Len(t, projects, 7)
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
	assert.Equal(t, "~/dev/blog", site.Title)
}
