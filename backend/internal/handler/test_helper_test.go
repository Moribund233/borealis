package handler

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/internal/testutil"
	"gorm.io/gorm"
)

// newTestServer 创建已注册所有公开 API 路由的 Gin 引擎，用于 Handler 测试。
func newTestServer(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	postRepo := repository.NewPostRepository(db)
	projectRepo := repository.NewProjectRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	cfgRepo := repository.NewSiteConfigRepository(db)

	siteCache := service.NewSiteCache()
	siteService := service.NewSiteService(cfgRepo, tagRepo, categoryRepo, siteCache)
	siteService.SetStatsSources(postRepo, projectRepo)
	apiHandler := NewAPIHandler(
		service.NewPostService(postRepo, siteCache),
		service.NewProjectService(projectRepo, siteCache),
		siteService,
		service.NewArchiveService(postRepo, siteCache),
		service.NewRSSService(nil, postRepo, siteService),
		nil,
	)

	api := r.Group("/api")
	{
		api.GET("/site", apiHandler.GetSite)
		api.GET("/navigation", apiHandler.GetNavigation)
		api.GET("/stats", apiHandler.GetStats)
		api.GET("/stats/realtime", apiHandler.GetRealStats)
		api.GET("/tags", apiHandler.GetTags)
		api.GET("/categories", apiHandler.GetCategories)

		api.GET("/posts", apiHandler.ListPosts)
		api.GET("/posts/featured", apiHandler.GetFeaturedPost)
		api.GET("/posts/:slug", apiHandler.GetPost)
		api.GET("/posts/:slug/related", apiHandler.GetRelatedPosts)
		api.GET("/posts/:slug/prev-next", apiHandler.GetPostPrevNext)

		api.GET("/projects", apiHandler.ListProjects)
		api.GET("/projects/featured", apiHandler.GetFeaturedProject)
		api.GET("/projects/:slug", apiHandler.GetProject)

		api.GET("/archive", apiHandler.GetArchive)
	}
	r.GET("/rss.xml", apiHandler.GetRSS)

	return r, db
}
