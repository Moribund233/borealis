package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/admininit"
	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/handler"
	"github.com/molder/borealis/internal/middleware"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/seed"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/database"
	"github.com/molder/borealis/pkg/jwt"
	"github.com/molder/borealis/pkg/logger"
)

func main() {
	// 根据 AUTO_SEED 环境变量或 -seed 命令行标志决定是否插入业务 seed 数据。
	forceSeed := flag.Bool("seed", false, "force seed database before starting")
	flag.Parse()

	cfg, err := config.Load("")
	if err != nil {
		slog.Error("failed to load config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger.Init(cfg.LogLevel)

	db, err := database.New(cfg.DBPath, cfg.MigrationsDir, cfg.ServerMode != "release")
	if err != nil {
		slog.Error("failed to connect database", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// 管理员账号初始化属于系统默认行为，与业务 seed 数据解耦。
	// 只要 admins 表为空，就会使用环境变量中的密码创建默认管理员。
	if err := admininit.InitDefaultAdmin(db, cfg); err != nil {
		slog.Error("failed to init admin account", slog.String("error", err.Error()))
		os.Exit(1)
	}

	if err := seed.Run(db, cfg, *forceSeed); err != nil {
		slog.Error("failed to seed database", slog.String("error", err.Error()))
		os.Exit(1)
	}

	if cfg.ServerMode == "release" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// 确保上传目录存在
	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		slog.Error("failed to create upload directory", slog.String("error", err.Error()))
		os.Exit(1)
	}

	r := gin.New()
	r.MaxMultipartMemory = cfg.MaxUploadSize

	corsCfg := cors.DefaultConfig()
	if cfg.CORSAllowedOrigins == "*" {
		corsCfg.AllowAllOrigins = true
	} else {
		corsCfg.AllowOrigins = strings.Split(cfg.CORSAllowedOrigins, ",")
	}
	corsCfg.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsCfg.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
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

	siteCache := service.NewSiteCache()
	postService := service.NewPostService(postRepo, siteCache)
	projectService := service.NewProjectService(projectRepo, siteCache)
	siteService := service.NewSiteService(cfgRepo, tagRepo, categoryRepo, siteCache)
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
	adminDashboardService := service.NewAdminDashboardService(postRepo, projectRepo, tagRepo, categoryRepo, commentRepo)
	adminPostService := service.NewAdminPostService(postRepo, tagRepo, siteCache)
	adminProjectService := service.NewAdminProjectService(projectRepo, tagRepo, siteCache)
	adminTagService := service.NewAdminTagService(tagRepo, siteCache)
	adminAssetService := service.NewAdminAssetService(assetRepo, cfg.UploadDir, cfg.MaxUploadSize, "/uploads")
	adminSiteService := service.NewAdminSiteService(cfgRepo, siteCache)
	adminNavService := service.NewAdminNavigationService(cfgRepo, siteCache)
	adminSettingsService := service.NewAdminSettingsService(cfgRepo)
	adminCommentService := service.NewAdminCommentService(commentRepo, postRepo)
	adminBackupService := service.NewAdminBackupService(
		db, filepath.Join(filepath.Dir(cfg.DBPath), "backups"), cfg.DBPath,
		postRepo, projectRepo, tagRepo, commentRepo,
	)

	apiHandler := handler.NewAPIHandler(postService, projectService, siteService, archiveService, rssService)
	adminAuthHandler := handler.NewAdminAuthHandler(adminAuthService)
	adminDashboardHandler := handler.NewAdminDashboardHandler(adminDashboardService)
	adminPostHandler := handler.NewAdminPostHandler(adminPostService)
	adminProjectHandler := handler.NewAdminProjectHandler(adminProjectService)
	adminTagHandler := handler.NewAdminTagHandler(adminTagService)
	adminAssetHandler := handler.NewAdminAssetHandler(adminAssetService)
	adminSiteHandler := handler.NewAdminSiteHandler(adminSiteService)
	adminNavHandler := handler.NewAdminNavigationHandler(adminNavService)
	adminSettingsHandler := handler.NewAdminSettingsHandler(adminSettingsService)
	assetHandler := handler.NewAssetHandler(adminAssetService)
	contributionHandler := handler.NewContributionHandler(contributionService)
	commentHandler := handler.NewCommentHandler(commentService)
	searchHandler := handler.NewSearchHandler(searchService)
	adminCommentHandler := handler.NewAdminCommentHandler(adminCommentService)
	adminBackupHandler := handler.NewAdminBackupHandler(adminBackupService)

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

		api.GET("/archive", apiHandler.GetArchive)
		api.GET("/contribution", contributionHandler.GetCalendar)

		api.POST("/comments", commentHandler.Create)
		api.GET("/search", searchHandler.SearchPosts)

		// 管理员认证路由（公开）
		adminAuth := api.Group("/admin")
		{
			adminAuth.POST("/login", adminAuthHandler.Login)
			adminAuth.POST("/refresh", adminAuthHandler.Refresh)
		}

		// 管理员受保护路由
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

			admin.POST("/upload", adminAssetHandler.Upload)
			admin.GET("/assets", adminAssetHandler.List)
			admin.DELETE("/assets/:id", adminAssetHandler.Delete)

			admin.GET("/site", adminSiteHandler.GetSiteConfig)
			admin.PUT("/site", adminSiteHandler.UpdateSiteConfig)
			admin.GET("/navigation", adminNavHandler.GetNavigation)
			admin.PUT("/navigation", adminNavHandler.UpdateNavigation)

			admin.GET("/settings", adminSettingsHandler.GetSettings)
			admin.PUT("/settings", adminSettingsHandler.UpdateSettings)

			admin.POST("/contribution/refresh", contributionHandler.Refresh)
			admin.GET("/contribution", contributionHandler.Status)

			admin.GET("/comments", adminCommentHandler.List)
			admin.POST("/comments/:id/approve", adminCommentHandler.Approve)
			admin.DELETE("/comments/:id", adminCommentHandler.Delete)

			admin.POST("/backup", adminBackupHandler.Create)
			admin.GET("/backups", adminBackupHandler.List)
			admin.GET("/backups/:fileName", adminBackupHandler.Download)
			admin.DELETE("/backups/:fileName", adminBackupHandler.Delete)
			admin.GET("/export", adminBackupHandler.ExportJSON)
		}
	}
	r.GET("/rss.xml", apiHandler.GetRSS)
	r.GET("/api/assets/:file_key", assetHandler.Serve)
	r.Static("/uploads", cfg.UploadDir)

	// 未匹配路由统一返回 404
	r.NoRoute(handler.NotFound)

	srv := &http.Server{
		Addr:    cfg.Addr(),
		Handler: r,
	}

	go func() {
		slog.Info("server starting", slog.String("addr", cfg.Addr()), slog.String("mode", cfg.ServerMode))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed to start", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("server shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server forced to shutdown", slog.String("error", err.Error()))
	}

	slog.Info("server exited")
}
