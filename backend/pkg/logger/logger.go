package logger

import (
	"log/slog"
	"os"
	"strings"
)

var defaultLogger *slog.Logger

// Init 把全局 slog 默认 logger 换成 JSON 输出到 stdout，并设置最低级别。
//
// level 大小写不敏感，认 debug/info/warn/warning/error；无法识别或空串静默回落到
// info，不会报错。重复调用是安全的，后来的会整体覆盖前面的设置。
func Init(level string) {
	var programLevel slog.Level
	switch strings.ToLower(level) {
	case "debug":
		programLevel = slog.LevelDebug
	case "info":
		programLevel = slog.LevelInfo
	case "warn", "warning":
		programLevel = slog.LevelWarn
	case "error":
		programLevel = slog.LevelError
	default:
		programLevel = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: programLevel,
	}

	handler := slog.NewJSONHandler(os.Stdout, opts)
	defaultLogger = slog.New(handler)
	slog.SetDefault(defaultLogger)
}

// L 返回全局 logger；尚未显式 Init 时会以 info 级别惰性初始化。
//
// 可用性优先于正确性：这里不返回错误，调用方无需判空即可直接写日志。
func L() *slog.Logger {
	if defaultLogger == nil {
		Init("info")
	}
	return defaultLogger
}
