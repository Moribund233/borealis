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
		DefaultAdminPassword:  getEnv("DEFAULT_ADMIN_PASSWORD", "admin123"),
		UploadDir:             getEnv("UPLOAD_DIR", "./data/uploads"),
		MaxUploadSize:         getEnvAsInt64("MAX_UPLOAD_SIZE", 10*1024*1024),
		LogLevel:              getEnv("LOG_LEVEL", "info"),
		AutoSeed:              getEnvAsBool("AUTO_SEED", false),
		SeedSQLPath:           getEnv("SEED_SQL_PATH", "./data/seed.sql"),
	}

	if cfg.JWTSecret == "change-me-in-production" {
		fmt.Fprintln(os.Stderr, "[WARN] JWT_SECRET is using default value, please change it in production")
	}
	if cfg.ServerMode == "release" && cfg.DefaultAdminPassword == "admin123" {
		fmt.Fprintln(os.Stderr, "[WARN] DEFAULT_ADMIN_PASSWORD is using default value, please change it in production")
	}

	return cfg, nil
}

// Addr 返回服务监听地址。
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
