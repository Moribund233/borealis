package handler

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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

func newAdminAssetTestServer(t *testing.T) (*gin.Engine, string) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)
	uploadDir := t.TempDir()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.SecurityHeaders())

	adminRepo := repository.NewAdminRepository(db)
	assetRepo := repository.NewAssetRepository(db)

	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	authService := service.NewAdminAuthService(adminRepo, jwtManager)
	assetService := service.NewAdminAssetService(assetRepo, db, uploadDir, 1024*1024, "/uploads")

	authHandler := NewAdminAuthHandler(authService)
	assetHandler := NewAdminAssetHandler(assetService)
	publicAssetHandler := NewAssetHandler(assetService)

	admin := r.Group("/api/admin")
	{
		admin.POST("/login", authHandler.Login)

		protected := admin.Group("")
		protected.Use(middleware.AuthRequired(jwtManager))
		{
			protected.POST("/upload", assetHandler.Upload)
			protected.GET("/assets", assetHandler.List)
			protected.DELETE("/assets/:id", assetHandler.Delete)
		}
	}
	r.GET("/api/assets/:file_key", publicAssetHandler.Serve)
	r.Static("/uploads", uploadDir)

	return r, uploadDir
}

func performUploadRequest(r http.Handler, path, token, filename, content string) *httptest.ResponseRecorder {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	fw, _ := w.CreateFormFile("file", filename)
	_, _ = fw.Write([]byte(content))
	_ = w.Close()

	req := httptest.NewRequest(http.MethodPost, path, &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestAdminAssetHandler_Upload(t *testing.T) {
	r, _ := newAdminAssetTestServer(t)
	token := adminLogin(t, r)

	rec := performUploadRequest(r, "/api/admin/upload", token, "handler.png", "fake image bytes")
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var items []dto.AdminAssetItem
	require.NoError(t, json.Unmarshal(data, &items))
	require.Len(t, items, 1)
	assert.Equal(t, "handler.png", items[0].FileName)
	assert.NotEmpty(t, items[0].URL)
}

func TestAdminAssetHandler_Upload_Unauthorized(t *testing.T) {
	r, _ := newAdminAssetTestServer(t)
	rec := performUploadRequest(r, "/api/admin/upload", "", "handler.png", "x")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestAdminAssetHandler_List(t *testing.T) {
	r, _ := newAdminAssetTestServer(t)
	token := adminLogin(t, r)
	performUploadRequest(r, "/api/admin/upload", token, "list.png", "x")

	rec := performAdminRequest(r, http.MethodGet, "/api/admin/assets", token, nil)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var result dto.AdminAssetPagination
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, int64(1), result.Total)
	assert.Len(t, result.List, 1)
}

func TestAdminAssetHandler_Delete(t *testing.T) {
	r, uploadDir := newAdminAssetTestServer(t)
	token := adminLogin(t, r)
	uploadRec := performUploadRequest(r, "/api/admin/upload", token, "delete.png", "x")

	var resp response.Response
	require.NoError(t, json.Unmarshal(uploadRec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var items []dto.AdminAssetItem
	require.NoError(t, json.Unmarshal(data, &items))
	require.Len(t, items, 1)

	rec := performAdminRequest(r, http.MethodDelete, "/api/admin/assets/"+items[0].ID, token, nil)
	assert.Equal(t, http.StatusOK, rec.Code)

	// 验证磁盘文件已删除
	relPath := strings.TrimPrefix(items[0].URL, "/uploads/")
	localPath := filepath.Join(uploadDir, filepath.FromSlash(relPath))
	_, err := os.Stat(localPath)
	assert.True(t, os.IsNotExist(err) || err != nil)
}

func TestAssetHandler_Serve(t *testing.T) {
	r, uploadDir := newAdminAssetTestServer(t)
	token := adminLogin(t, r)
	uploadRec := performUploadRequest(r, "/api/admin/upload", token, "public.txt", "hello asset")

	var resp response.Response
	require.NoError(t, json.Unmarshal(uploadRec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var items []dto.AdminAssetItem
	require.NoError(t, json.Unmarshal(data, &items))
	require.Len(t, items, 1)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/assets/"+items[0].FileKey, nil)
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "hello asset", rec.Body.String())
	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"),
		"按数据库里的 MIME 直出时需禁止浏览器嗅探，避免扩展名与内容不一致的文件被当成 HTML 执行")

	// 同时验证 /uploads 静态路由可访问
	localPath := strings.TrimPrefix(items[0].URL, "/uploads/")
	staticReq := httptest.NewRequest(http.MethodGet, "/uploads/"+localPath, nil)
	staticRec := httptest.NewRecorder()
	r.ServeHTTP(staticRec, staticReq)
	assert.Equal(t, http.StatusOK, staticRec.Code)
	assert.Equal(t, "hello asset", staticRec.Body.String())
	assert.Equal(t, "nosniff", staticRec.Header().Get("X-Content-Type-Options"),
		"/uploads 直出同样需要禁止浏览器嗅探")

	_ = uploadDir
}
