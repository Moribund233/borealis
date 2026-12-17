package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/handler"
	"github.com/molder/borealis/internal/labrelay"
	"github.com/molder/borealis/internal/middleware"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/jwt"
	"gorm.io/gorm"
)

// buildRouter 装配中间件、依赖与全部路由，返回可直接服务的 gin 引擎。
//
// 与 main 的进程生命周期（配置、日志、迁移、优雅退出）分开，是为了让路由表本身
// 可被测试：中间件顺序、鉴权分组、owner/editor 的权限边界都只在装配代码里体现，
// 没有独立入口就只能靠手工起服务去点，漏挂一个中间件不会有任何测试变红。
func buildRouter(cfg *config.Config, db *gorm.DB) (*gin.Engine, error) {
	r := gin.New()
	r.MaxMultipartMemory = cfg.MaxUploadSize

	// 默认不信任任何代理：ClientIP 取真实连接地址，客户端自带的 X-Forwarded-For
	// 不能换来新的限流桶。部署在 openresty 等网关之后时，用 TRUSTED_PROXIES 填
	// 网关的 IP/CIDR，才会采信它转发的 X-Forwarded-For。
	var trustedProxies []string
	if raw := strings.TrimSpace(cfg.TrustedProxies); raw != "" {
		for _, p := range strings.Split(raw, ",") {
			if p = strings.TrimSpace(p); p != "" {
				trustedProxies = append(trustedProxies, p)
			}
		}
	}
	if err := r.SetTrustedProxies(trustedProxies); err != nil {
		return nil, fmt.Errorf("invalid TRUSTED_PROXIES: %w", err)
	}

	corsCfg := cors.DefaultConfig()
	if cfg.CORSAllowedOrigins == "*" {
		corsCfg.AllowAllOrigins = true
	} else {
		corsCfg.AllowOrigins = strings.Split(cfg.CORSAllowedOrigins, ",")
	}
	corsCfg.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsCfg.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}

	r.Use(middleware.SecurityHeaders())
	r.Use(cors.New(corsCfg))
	r.Use(middleware.MaxBodySize(cfg.MaxBodySize))
	r.Use(middleware.RateLimiter(cfg.RateLimitRPS, cfg.RateLimitBurst))
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger())

	// 依赖注入
	postRepo := repository.NewPostRepository(db)
	projectRepo := repository.NewProjectRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	cfgRepo := repository.NewSiteConfigRepository(db)
	adminRepo := repository.NewAdminRepository(db)
	assetRepo := repository.NewAssetRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	labAppRepo := repository.NewLabAppRepository(db)
	labCommentRepo := repository.NewLabCommentRepository(db)

	siteCache := service.NewSiteCacheWithTTL(time.Duration(cfg.CacheTTLSeconds) * time.Second)
	systemSettingsService := service.NewSystemSettingsService(cfgRepo)
	wallpaperSourceService := service.NewWallpaperSourceService(systemSettingsService)

	postService := service.NewPostService(postRepo, siteCache)
	projectService := service.NewProjectService(projectRepo, siteCache)
	siteService := service.NewSiteService(cfgRepo, tagRepo, categoryRepo, siteCache)
	siteService.SetStatsSources(postRepo, projectRepo)
	archiveService := service.NewArchiveService(postRepo, siteCache)
	rssService := service.NewRSSService(cfg, postRepo, siteService)
	contributionService := service.NewContributionService(cfg.GitHubUsername)
	commentService := service.NewCommentService(commentRepo, postRepo)
	searchService := service.NewSearchService(db, postRepo)

	jwtManager := jwt.NewManager(
		cfg.JWTSecret,
		time.Duration(cfg.JWTExpireHours)*time.Hour,
		time.Duration(cfg.JWTRefreshExpireHours)*time.Hour,
	)
	adminAuthService := service.NewAdminAuthService(adminRepo, jwtManager)
	adminUserService := service.NewAdminUserService(adminRepo, jwtManager)
	adminDashboardService := service.NewAdminDashboardService(postRepo, projectRepo, tagRepo, categoryRepo, commentRepo)
	adminPostService := service.NewAdminPostService(postRepo, tagRepo, siteCache)
	adminProjectService := service.NewAdminProjectService(projectRepo, tagRepo, siteCache)
	adminTagService := service.NewAdminTagService(tagRepo, siteCache)
	adminCategoryService := service.NewAdminCategoryService(categoryRepo, siteCache)
	adminAssetService := service.NewAdminAssetService(assetRepo, db, cfg.UploadDir, cfg.MaxUploadSize, "/uploads")
	adminSiteService := service.NewAdminSiteService(cfgRepo, siteCache)
	adminNavService := service.NewAdminNavigationService(cfgRepo, siteCache)
	adminSettingsService := service.NewAdminSettingsService(cfgRepo, systemSettingsService, wallpaperSourceService)
	adminCommentService := service.NewAdminCommentService(commentRepo, postRepo)
	adminBackupService := service.NewAdminBackupService(
		db, filepath.Join(filepath.Dir(cfg.DBPath), "backups"),
		postRepo, projectRepo, tagRepo, commentRepo, siteCache,
	)
	adminLabService := service.NewAdminLabService(labAppRepo, cfg.LabAppsDir)
	labService := service.NewLabService(labAppRepo)
	labCommentService := service.NewLabCommentService(labCommentRepo, labAppRepo)
	// 中继的房间表活在进程内存里，因此它必须是单例、且不能塞进 SiteCache
	// 那类可失效的缓存——房间的存在与否由连接本身决定。
	labRelayHub := labrelay.NewHub()

	apiHandler := handler.NewAPIHandler(postService, projectService, siteService, archiveService, rssService, systemSettingsService)
	wallpaperHandler := handler.NewWallpaperHandler(adminAssetService, wallpaperSourceService)
	adminAuthHandler := handler.NewAdminAuthHandler(adminAuthService)
	adminUserHandler := handler.NewAdminUserHandler(adminUserService)
	adminDashboardHandler := handler.NewAdminDashboardHandler(adminDashboardService)
	adminPostHandler := handler.NewAdminPostHandler(adminPostService)
	adminProjectHandler := handler.NewAdminProjectHandler(adminProjectService)
	adminTagHandler := handler.NewAdminTagHandler(adminTagService)
	adminCategoryHandler := handler.NewAdminCategoryHandler(adminCategoryService)
	adminAssetHandler := handler.NewAdminAssetHandler(adminAssetService)
	adminSiteHandler := handler.NewAdminSiteHandler(adminSiteService)
	adminNavHandler := handler.NewAdminNavigationHandler(adminNavService)
	adminSettingsHandler := handler.NewAdminSettingsHandler(adminSettingsService)
	assetHandler := handler.NewAssetHandler(adminAssetService)
	contributionHandler := handler.NewContributionHandler(contributionService)
	commentHandler := handler.NewCommentHandler(commentService, systemSettingsService)
	searchHandler := handler.NewSearchHandler(searchService)
	adminCommentHandler := handler.NewAdminCommentHandler(adminCommentService)
	adminBackupHandler := handler.NewAdminBackupHandler(adminBackupService, systemSettingsService)
	adminLabHandler := handler.NewAdminLabHandler(adminLabService, cfg.MaxUploadSize)
	labHandler := handler.NewLabHandler(labService, cfg.LabAppsDir, cfg.LabBuiltinAppsDir)
	labCommentHandler := handler.NewLabCommentHandler(labCommentService)

	// 公开路由
	healthHandler := handler.NewHealthHandler(func() error {
		return db.Raw("SELECT 1").Error
	})
	r.GET("/health", healthHandler.Check)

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
		api.GET("/posts/:slug/comments", commentHandler.ListByPost)

		api.GET("/projects", apiHandler.ListProjects)
		api.GET("/projects/featured", apiHandler.GetFeaturedProject)
		// /projects/:slug 必须注册在 /projects/featured 之后，否则 "featured" 会被
		// 当成 slug 吃掉，特色项目接口永远走不到。
		api.GET("/projects/:slug", apiHandler.GetProject)

		api.GET("/archive", apiHandler.GetArchive)
		api.GET("/contribution", contributionHandler.GetCalendar)
		api.POST("/comments", commentHandler.Create)
		api.GET("/search", searchHandler.SearchPosts)

		// 壁纸候选：公开，访客在前台换壁纸时用（无需登录）
		api.GET("/wallpapers", wallpaperHandler.List)

		// 实验室应用列表：公开，只返回已启用的应用。
		api.GET("/lab/apps", labHandler.ListApps)
		// 实验室气泡评论：按 slug 取最近 50 条，提交即公开。
		api.GET("/lab/comments", labCommentHandler.List)
		api.POST("/lab/comments", labCommentHandler.Create)
		// 实验室实时中继：匿名 WebSocket，房间随最后一个连接销毁。
		api.GET("/lab/relay", labRelayHub.Handler())

		// 管理员认证路由（公开）
		adminAuth := api.Group("/admin")
		{
			adminAuth.POST("/login", adminAuthHandler.Login)
			adminAuth.POST("/refresh", adminAuthHandler.Refresh)
		}

		// 管理员受保护路由：登录即可访问的部分（内容与日常运维）
		admin := api.Group("/admin")
		admin.Use(middleware.AuthRequired(jwtManager))
		{
			admin.POST("/logout", adminAuthHandler.Logout)
			admin.GET("/profile", adminAuthHandler.Profile)
			admin.PUT("/profile", adminAuthHandler.UpdateProfile)
			admin.PUT("/password", adminAuthHandler.ChangePassword)
			admin.GET("/dashboard", adminDashboardHandler.GetDashboard)

			admin.GET("/posts", adminPostHandler.List)
			admin.POST("/posts", adminPostHandler.Create)
			admin.POST("/posts/batch", adminPostHandler.Batch)
			admin.GET("/posts/:id", adminPostHandler.GetByID)
			admin.PUT("/posts/:id", adminPostHandler.Update)
			admin.DELETE("/posts/:id", adminPostHandler.Delete)
			admin.POST("/posts/:id/publish", adminPostHandler.Publish)
			admin.POST("/posts/:id/unpublish", adminPostHandler.Unpublish)
			admin.POST("/posts/:id/feature", adminPostHandler.Feature)
			admin.POST("/posts/:id/unfeature", adminPostHandler.Unfeature)
			admin.POST("/posts/:id/pin", adminPostHandler.Pin)
			admin.POST("/posts/:id/unpin", adminPostHandler.Unpin)

			admin.GET("/projects", adminProjectHandler.List)
			admin.POST("/projects", adminProjectHandler.Create)
			admin.POST("/projects/batch", adminProjectHandler.Batch)
			admin.GET("/projects/:id", adminProjectHandler.GetByID)
			admin.PUT("/projects/:id", adminProjectHandler.Update)
			admin.DELETE("/projects/:id", adminProjectHandler.Delete)
			admin.POST("/projects/:id/feature", adminProjectHandler.Feature)
			admin.POST("/projects/:id/unfeature", adminProjectHandler.Unfeature)

			admin.GET("/tags", adminTagHandler.List)
			admin.POST("/tags", adminTagHandler.Create)
			admin.GET("/tags/:id", adminTagHandler.GetByID)
			admin.PUT("/tags/:id", adminTagHandler.Update)
			admin.DELETE("/tags/:id", adminTagHandler.Delete)

			admin.GET("/categories", adminCategoryHandler.List)
			admin.POST("/categories", adminCategoryHandler.Create)
			admin.GET("/categories/:id", adminCategoryHandler.GetByID)
			admin.PUT("/categories/:id", adminCategoryHandler.Update)
			admin.DELETE("/categories/:id", adminCategoryHandler.Delete)

			admin.POST("/upload", adminAssetHandler.Upload)
			admin.GET("/assets", adminAssetHandler.List)
			admin.PUT("/assets/:id", adminAssetHandler.Update)
			admin.GET("/assets/:id/refs", adminAssetHandler.Refs)
			admin.DELETE("/assets/:id", adminAssetHandler.Delete)

			admin.POST("/contribution/refresh", contributionHandler.Refresh)
			admin.GET("/contribution", contributionHandler.Status)

			admin.GET("/comments", adminCommentHandler.List)
			admin.POST("/comments/:id/approve", adminCommentHandler.Approve)
			admin.POST("/comments/:id/reject", adminCommentHandler.Reject)
			admin.DELETE("/comments/:id", adminCommentHandler.Delete)
			admin.POST("/comments/:id/reply", adminCommentHandler.Reply)

			// 实验室应用的日常运维：列表与启停。上传/删除见下方 owner 分组。
			admin.GET("/lab/apps", adminLabHandler.List)
			admin.PUT("/lab/apps/:id", adminLabHandler.Update)
			admin.GET("/lab/comments", labCommentHandler.AdminList)
			admin.DELETE("/lab/comments/:id", labCommentHandler.AdminDelete)
		}

		// owner 专属路由：管理员账号、站点级配置与数据处置。这些操作会整体覆盖
		// 线上配置、或把整站数据导出/备份，editor 只负责内容，不应持有这类能力。
		owner := api.Group("/admin")
		owner.Use(middleware.AuthRequired(jwtManager))
		owner.Use(middleware.RoleRequired(string(model.AdminRoleOwner)))
		{
			owner.GET("/users", adminUserHandler.List)
			owner.POST("/users", adminUserHandler.Create)
			owner.PUT("/users/:id", adminUserHandler.Update)
			owner.PUT("/users/:id/password", adminUserHandler.ResetPassword)
			owner.DELETE("/users/:id", adminUserHandler.Delete)

			owner.GET("/site", adminSiteHandler.GetSiteConfig)
			owner.PUT("/site", adminSiteHandler.UpdateSiteConfig)

			owner.GET("/navigation", adminNavHandler.GetNavigation)
			owner.PUT("/navigation", adminNavHandler.UpdateNavigation)

			// 实验室应用的上传与删除只对 owner 开放：上传的 wasm 会在站点域名下
			// 执行任意代码，比改文章危险得多。启用/停用（PUT /lab/apps/:id）挂在
			// 上面的 admin 分组，editor 也能操作日常的上下线。
			owner.POST("/lab/apps", adminLabHandler.Upload)
			owner.DELETE("/lab/apps/:id", adminLabHandler.Delete)

			owner.GET("/settings", adminSettingsHandler.GetSettings)
			owner.PUT("/settings", adminSettingsHandler.UpdateSettings)

			owner.POST("/backup", adminBackupHandler.Create)
			owner.GET("/backups", adminBackupHandler.List)
			owner.POST("/backups/:fileName/restore", adminBackupHandler.Restore)
			owner.GET("/backups/:fileName", adminBackupHandler.Download)
			owner.DELETE("/backups/:fileName", adminBackupHandler.Delete)
			owner.GET("/export", adminBackupHandler.ExportJSON)
		}
	}

	r.GET("/rss.xml", apiHandler.GetRSS)
	r.GET("/api/assets/:file_key", assetHandler.Serve)
	r.Static("/uploads", cfg.UploadDir)

	// 实验室应用的静态产物。用 /labapp/ 而不是 /lab/ 前缀是有原因的：
	// /lab 与 /lab/:slug 是**前端路由**（列表页与 iframe 宿主页），而应用产物是
	// 磁盘上的真实文件。两者共用一个前缀时，网关无法区分「这是要 React 渲染的
	// 页面」还是「这是要直接投递的 wasm」，最终必然把其中一种请求送错地方。
	//
	// 分开之后：/lab/* 全部交给 SPA，/labapp/* 全部交给后端静态投递，语义唯一。
	//
	// 注意：这条路由必须自己校验「应用存在且已启用」，r.Static 做不到。
	r.GET("/labapp/:slug/*filepath", labHandler.ServeApp)

	// 未匹配路由统一返回 404
	r.NoRoute(handler.NotFound)

	return r, nil
}
