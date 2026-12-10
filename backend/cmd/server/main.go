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
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/seed"
	"github.com/molder/borealis/internal/service"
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

	// 确保实验室应用的可写目录存在。内置应用目录（只读挂载）不建：
	// 它由 lab-builder 产出，容器里只读挂载，建目录只会报错。
	if err := os.MkdirAll(cfg.LabAppsDir, 0o755); err != nil {
		slog.Error("failed to create lab apps directory", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// 把磁盘上已有的应用登记进数据库。
	//
	// 两个目录都要扫，因为它们代表同一种事实——「目录里有产物，但数据库里可能
	// 还没有记录」，而所有读取路径都以记录为准（启用状态存在记录里）：
	//   - LabAppsDir    ：本地 `labtool build` 的输出（也等于后台上传的安装目录）；
	//   - LabBuiltinAppsDir：lab-builder 容器产出的只读目录。
	// 只扫内置目录的话，本地开发构建出来的应用会一直不出现，且没有任何报错。
	labAppRepo := repository.NewLabAppRepository(db)
	for _, dir := range []string{cfg.LabAppsDir, cfg.LabBuiltinAppsDir} {
		if dir == "" {
			continue
		}
		created, syncErr := service.SyncAppsFromDisk(labAppRepo, dir)
		if syncErr != nil {
			// 不阻止启动：某个目录扫描失败不影响站点其余部分。
			slog.Warn("failed to sync lab apps", slog.String("dir", dir), slog.String("error", syncErr.Error()))
			continue
		}
		// 无论新增几条都记一行：静默成功会让「为什么应用没出现」无从排查，
		// 而这正是这个功能第一次上线时踩到的坑。
		slog.Info("lab apps synced", slog.Int("created", created), slog.String("dir", dir))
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
