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
	"github.com/molder/borealis/internal/admininit"
	"github.com/molder/borealis/internal/config"
	"github.com/molder/borealis/internal/seed"
	"github.com/molder/borealis/pkg/database"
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

	r, err := buildRouter(cfg, db)
	if err != nil {
		slog.Error("failed to build router", slog.String("error", err.Error()))
		os.Exit(1)
	}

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
