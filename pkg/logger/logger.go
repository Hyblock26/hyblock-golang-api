package logger

import (
	"log/slog"
	"os"
	"strings"
)

// L is the default logger used by the application. Initialized by Init.
var L *slog.Logger

func init() {
	// Default: info level, text handler (override with Init if needed).
	L = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

// Init configures the global logger from environment.
// LOG_LEVEL: debug, info, warn, error (default: info)
// LOG_FORMAT: json, text (default: text)
func Init() {
	level := slog.LevelInfo
	if v := strings.TrimSpace(strings.ToLower(os.Getenv("LOG_LEVEL"))); v != "" {
		switch v {
		case "debug":
			level = slog.LevelDebug
		case "info":
			level = slog.LevelInfo
		case "warn", "warning":
			level = slog.LevelWarn
		case "error":
			level = slog.LevelError
		}
	}
	opts := &slog.HandlerOptions{Level: level}
	format := strings.TrimSpace(strings.ToLower(os.Getenv("LOG_FORMAT")))
	if format == "json" {
		L = slog.New(slog.NewJSONHandler(os.Stdout, opts))
	} else {
		L = slog.New(slog.NewTextHandler(os.Stdout, opts))
	}
}

// Logger returns the global logger (for middleware or custom use).
func Logger() *slog.Logger {
	return L
}

// Debug logs at LevelDebug.
func Debug(msg string, args ...any) {
	L.Debug(msg, args...)
}

// Info logs at LevelInfo.
func Info(msg string, args ...any) {
	L.Info(msg, args...)
}

// Warn logs at LevelWarn.
func Warn(msg string, args ...any) {
	L.Warn(msg, args...)
}

// Error logs at LevelError.
func Error(msg string, args ...any) {
	L.Error(msg, args...)
}
