package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config 保存服务端所有配置项。
type Config struct {
	ServerHost            string
	ServerPort            int
	ServerMode            string
	DBPath                string
	MigrationsDir         string
	JWTSecret             string
	JWTExpireHours        int
	JWTRefreshExpireHours int
	DefaultAdminUsername  string
	DefaultAdminPassword  string
	UploadDir             string
	MaxUploadSize         int64
	LogLevel              string
	AutoSeed              bool
	SeedSQLPath           string
	BaseURL               string
	CORSAllowedOrigins    string
	TrustedProxies        string
	RateLimitRPS          int
	RateLimitBurst        int
	MaxBodySize           int64
	CacheTTLSeconds       int
	GitHubUsername        string
	// LabAppsDir 是实验室应用的解压根目录（可写）。
	//
	// 与 UploadDir 分开：上传资源由资源库管理、按 /uploads/* 平铺直出；
	// 实验室应用有启用状态、独立目录、需要整体删除，两者的生命周期不同，
	// 混在同一个目录里会让「哪些文件属于哪个应用」变得没法回答。
	//
	// 后台安装的应用落在这里；删除应用时也只会动这个目录。
	LabAppsDir string
	// LabBuiltinAppsDir 是「随仓库发布的」应用目录（只读）。
	//
	// 为什么需要两个目录：内置示例应用（如 lab/apps/hello）是构建产物，不该
	// 走一次「上传」才能用；而管理员上传的应用必须能写到持久卷里。
	// 一个目录无法同时满足这两件事——要么内置应用得占一次上传名额，
	// 要么上传的东西落进构建上下文被覆盖。因此主目录负责写，这个目录负责读。
	//
	// 留空表示没有内置应用。同名应用以可写目录优先。
	LabBuiltinAppsDir string
}

// Load 从 .env 文件和环境变量中读取配置。
// 环境变量优先级高于 .env 文件。
func Load(envPath string) (*Config, error) {
	if envPath == "" {
		envPath = ".env"
	}

	// .env 文件可选，不存在时不报错
	_ = godotenv.Load(envPath)

	cfg := &Config{
		ServerHost:            getEnv("SERVER_HOST", "0.0.0.0"),
		ServerPort:            getEnvAsInt("SERVER_PORT", 8080),
		ServerMode:            getEnv("SERVER_MODE", "debug"),
		DBPath:                getEnv("DB_PATH", "./data/borealis.db"),
		MigrationsDir:         getEnv("MIGRATIONS_DIR", "migrations"),
		JWTSecret:             getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpireHours:        getEnvAsInt("JWT_EXPIRE_HOURS", 24),
		JWTRefreshExpireHours: getEnvAsInt("JWT_REFRESH_EXPIRE_HOURS", 168),
		DefaultAdminUsername:  getEnv("DEFAULT_ADMIN_USERNAME", "admin"),
		DefaultAdminPassword:  getEnv("DEFAULT_ADMIN_PASSWORD", ""),
		UploadDir:             getEnv("UPLOAD_DIR", "./data/uploads"),
		MaxUploadSize:         getEnvAsInt64("MAX_UPLOAD_SIZE", 10*1024*1024),
		LogLevel:              getEnv("LOG_LEVEL", "info"),
		AutoSeed:              getEnvAsBool("AUTO_SEED", false),
		SeedSQLPath:           getEnv("SEED_SQL_PATH", "./data/seed.sql"),
		BaseURL:               getEnv("BASE_URL", ""),
		CORSAllowedOrigins:    getEnv("CORS_ALLOWED_ORIGINS", "*"),
		TrustedProxies:        getEnv("TRUSTED_PROXIES", ""),
		RateLimitRPS:          getEnvAsInt("RATE_LIMIT_RPS", 20),
		RateLimitBurst:        getEnvAsInt("RATE_LIMIT_BURST", 50),
		MaxBodySize:           getEnvAsInt64("MAX_BODY_SIZE", 10*1024*1024),
		CacheTTLSeconds:       getEnvAsNonNegativeInt("CACHE_TTL_SECONDS", 300),
		GitHubUsername:        getEnv("GITHUB_USERNAME", ""),
		LabAppsDir:            getEnv("LAB_APPS_DIR", "./data/lab"),
		LabBuiltinAppsDir:     getEnv("LAB_BUILTIN_APPS_DIR", ""),
	}

	if cfg.JWTSecret == "change-me-in-production" {
		fmt.Fprintln(os.Stderr, "[WARN] JWT_SECRET is using default value, please change it in production")
	}
	if cfg.ServerMode == "release" && (cfg.JWTSecret == "" || cfg.JWTSecret == "change-me-in-production") {
		return nil, fmt.Errorf("JWT_SECRET must be explicitly configured in release mode")
	}
	if cfg.ServerMode == "release" && cfg.DefaultAdminPassword == "" {
		return nil, fmt.Errorf("DEFAULT_ADMIN_PASSWORD must be configured in release mode")
	}

	return cfg, nil
}

// Addr 拼出 net/http 需要的 host:port 监听地址。
//
// ServerHost 留空时结果是 ":9000" 这类写法，Go 会把它理解成监听全部网卡（含外网
// 地址）。只想本机可访问时应显式配置成 127.0.0.1。这里不做端口校验。
func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.ServerHost, c.ServerPort)
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return defaultValue
	}
	return n
}

func getEnvAsInt64(key string, defaultValue int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return defaultValue
	}
	return n
}

// getEnvAsNonNegativeInt 解析非负整数环境变量；空值、非数字与负数都回落默认值。
//
// 与 getEnvAsInt 的差别只在"负数视为写错"：像缓存 TTL 这种 0 有意义（永不过期）、
// 负数没有合法语义的配置项，写错负数时回落到默认值比传出 -1 更安全。
func getEnvAsNonNegativeInt(key string, defaultValue int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return defaultValue
	}
	return n
}

func getEnvAsBool(key string, defaultValue bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if v == "" {
		return defaultValue
	}
	switch v {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return defaultValue
	}
}
