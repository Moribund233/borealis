package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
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
	"gorm.io/gorm"
)

// newBackupToggleServer 搭一套带系统设置的后台备份路由，返回引擎、owner 令牌、
// 设置服务与数据库。
func newBackupToggleServer(t *testing.T) (*gin.Engine, string, *service.SystemSettingsService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	cfgRepo := repository.NewSiteConfigRepository(db)
	settings := service.NewSystemSettingsService(cfgRepo)

	adminRepo := repository.NewAdminRepository(db)
	jwtManager := jwt.NewManager("test-secret", time.Hour, 7*24*time.Hour)
	authService := service.NewAdminAuthService(adminRepo, jwtManager)
	authHandler := NewAdminAuthHandler(authService)

	// 备份服务直接对连接做 VACUUM INTO，内存库也能生成真实快照，不需要占位文件。
	dir := t.TempDir()
	backupService := service.NewAdminBackupService(
		db, filepath.Join(dir, "backups"),
		repository.NewPostRepository(db), repository.NewProjectRepository(db),
		repository.NewTagRepository(db), repository.NewCommentRepository(db),
		service.NewSiteCache(),
	)
	backupHandler := NewAdminBackupHandler(backupService, settings)

	admin := r.Group("/api/admin")
	admin.POST("/login", authHandler.Login)
	protected := admin.Group("")
	protected.Use(middleware.AuthRequired(jwtManager))
	{
		protected.POST("/backup", backupHandler.Create)
	}

	return r, adminLogin(t, r), settings, db
}

// doJSONRequest 以 JSON 请求体调用公开接口。
func doJSONRequest(r http.Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(body)
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// newFeatureToggleServer 搭一套带系统设置的公开路由，返回引擎、设置服务与数据库。
//
// 设置是"保存了但不生效"缺陷的现场：后台能改，公开侧却不读。这里让公开侧真正
// 接上设置服务，测试才能验证开关是否生效。
func newFeatureToggleServer(t *testing.T) (*gin.Engine, *service.SystemSettingsService, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	postRepo := repository.NewPostRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	cfgRepo := repository.NewSiteConfigRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	siteCache := service.NewSiteCache()
	siteService := service.NewSiteService(cfgRepo, tagRepo, categoryRepo, siteCache)
	settings := service.NewSystemSettingsService(cfgRepo)

	apiHandler := NewAPIHandler(
		service.NewPostService(postRepo, siteCache),
		service.NewProjectService(repository.NewProjectRepository(db), siteCache),
		siteService,
		service.NewArchiveService(postRepo, siteCache),
		service.NewRSSService(nil, postRepo, siteService),
		settings,
	)
	commentHandler := NewCommentHandler(service.NewCommentService(commentRepo, postRepo), settings)

	api := r.Group("/api")
	{
		api.GET("/posts/:slug/comments", commentHandler.ListByPost)
		api.POST("/comments", commentHandler.Create)
	}
	r.GET("/rss.xml", apiHandler.GetRSS)

	return r, settings, db
}

// disableFeature 直接改库并让设置缓存失效，模拟"管理员在后台关掉了这个功能"。
func disableFeature(t *testing.T, db *gorm.DB, settings *service.SystemSettingsService, mutate func(*dto.AdminSystemSettings)) {
	t.Helper()
	adminSvc := service.NewAdminSettingsService(repository.NewSiteConfigRepository(db), settings)
	current, err := adminSvc.GetSettings()
	require.NoError(t, err)
	mutate(current)
	require.NoError(t, adminSvc.UpdateSettings(*current))
}

// RSS 关掉之后就不能再输出订阅源：留着会让人订阅到一个"已经停更"的地址。
func TestAPIHandler_GetRSS_DisabledBySettings(t *testing.T) {
	r, settings, db := newFeatureToggleServer(t)

	// 先确认默认开启时是 200，避免这个测试因为别的原因假通过。
	w := performRequest(r, http.MethodGet, "/rss.xml")
	require.Equal(t, http.StatusOK, w.Code)

	disableFeature(t, db, settings, func(s *dto.AdminSystemSettings) { s.RSS = false })

	w = performRequest(r, http.MethodGet, "/rss.xml")
	assert.Equal(t, http.StatusNotFound, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "rss feed is disabled", resp.Message)
}

// 评论关掉之后：读取返回空列表（前端不必为"功能关闭"写额外分支），
// 提交则必须被明确拒绝，否则会收下一堆永远不会显示、也没人审的评论。
func TestCommentHandler_DisabledBySettings(t *testing.T) {
	r, settings, db := newFeatureToggleServer(t)

	disableFeature(t, db, settings, func(s *dto.AdminSystemSettings) { s.Comments = false })

	w := performRequest(r, http.MethodGet, "/api/posts/distributed-scheduler/comments")
	require.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var result dto.CommentListResult
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Empty(t, result.List)
	assert.Equal(t, int64(0), result.Total)

	body := dto.CreateCommentRequest{
		PostID:  "whatever",
		Author:  "someone",
		Email:   "someone@example.com",
		Content: "hello",
	}
	w = doJSONRequest(r, http.MethodPost, "/api/comments", body)
	assert.Equal(t, http.StatusForbidden, w.Code)

	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "comments are disabled", resp.Message)
}

// 评论开启时提交仍然要能成功，确认上面的拦截没有误伤正常路径。
func TestCommentHandler_EnabledStillAcceptsComments(t *testing.T) {
	r, _, db := newFeatureToggleServer(t)

	var post model.Post
	require.NoError(t, db.Where("slug = ?", "distributed-scheduler").First(&post).Error)

	body := dto.CreateCommentRequest{
		PostID:  post.ID,
		Author:  "someone",
		Email:   "someone@example.com",
		Content: "hello",
	}
	w := doJSONRequest(r, http.MethodPost, "/api/comments", body)
	assert.Equal(t, http.StatusOK, w.Code)
}

// 备份开关默认关闭：这是有磁盘与 IO 代价的操作，不应默认放开。
func TestAdminBackupHandler_DisabledBySettings(t *testing.T) {
	r, adminToken, settings, db := newBackupToggleServer(t)

	disableFeature(t, db, settings, func(s *dto.AdminSystemSettings) { s.Backup = true })

	w := performAdminRequest(r, http.MethodPost, "/api/admin/backup", adminToken, nil)
	assert.Equal(t, http.StatusOK, w.Code)

	disableFeature(t, db, settings, func(s *dto.AdminSystemSettings) { s.Backup = false })

	w = performAdminRequest(r, http.MethodPost, "/api/admin/backup", adminToken, nil)
	assert.Equal(t, http.StatusForbidden, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "backup is disabled", resp.Message)
}
