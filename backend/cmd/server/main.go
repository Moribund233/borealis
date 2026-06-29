package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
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

	// 根据 AUTO_SEED 环境变量或 -seed 命令行标志决定是否插入 seed 数据。
	forceSeed := flag.Bool("seed", false, "force seed database before starting")
	flag.Parse()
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

	postService := service.NewPostService(postRepo)
	projectService := service.NewProjectService(projectRepo)
	siteCache := service.NewSiteCache()
	siteService := service.NewSiteService(cfgRepo, tagRepo, categoryRepo, siteCache)
	archiveService := service.NewArchiveService(postRepo)

	jwtManager := jwt.NewManager(
		cfg.JWTSecret,
		time.Duration(cfg.JWTExpireHours)*time.Hour,
		time.Duration(cfg.JWTRefreshExpireHours)*time.Hour,
	)
	adminAuthService := service.NewAdminAuthService(adminRepo, jwtManager)
	adminDashboardService := service.NewAdminDashboardService(postRepo, projectRepo, tagRepo, categoryRepo)
	adminPostService := service.NewAdminPostService(postRepo, tagRepo)
	adminProjectService := service.NewAdminProjectService(projectRepo, tagRepo)
	adminTagService := service.NewAdminTagService(tagRepo)
	adminAssetService := service.NewAdminAssetService(assetRepo, cfg.UploadDir, cfg.MaxUploadSize, "/uploads")
	adminSiteService := service.NewAdminSiteService(cfgRepo, siteCache)
	adminNavService := service.NewAdminNavigationService(cfgRepo, siteCache)

	apiHandler := handler.NewAPIHandler(postService, projectService, siteService, archiveService)
	adminAuthHandler := handler.NewAdminAuthHandler(adminAuthService)
	adminDashboardHandler := handler.NewAdminDashboardHandler(adminDashboardService)
	adminPostHandler := handler.NewAdminPostHandler(adminPostService)
	adminProjectHandler := handler.NewAdminProjectHandler(adminProjectService)
	adminTagHandler := handler.NewAdminTagHandler(adminTagService)
	adminAssetHandler := handler.NewAdminAssetHandler(adminAssetService)
	adminSiteHandler := handler.NewAdminSiteHandler(adminSiteService)
	adminNavHandler := handler.NewAdminNavigationHandler(adminNavService)
	assetHandler := handler.NewAssetHandler(adminAssetService)

	// 公开路由
	healthHandler := handler.NewHealthHandler()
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

		api.GET("/projects", apiHandler.ListProjects)
		api.GET("/projects/featured", apiHandler.GetFeaturedProject)

		api.GET("/archive", apiHandler.GetArchive)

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
