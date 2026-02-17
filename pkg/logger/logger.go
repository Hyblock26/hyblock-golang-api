package logger

import (
	"log/slog"
	"os"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/config"
)

// L is the default logger used by the application. Initialized by Init.
var L *slog.Logger

func init() {
	// Default: info level, text handler (override with Init if needed).
	L = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

// Init configures the global logger from the application config (LogLevel, LogFormat).
// Config is loaded from environment in config.Load(); pass the result here after loading.
func Init(cfg *config.Config) {
	if cfg == nil {
		return
	}
	level := slog.LevelInfo
	switch strings.TrimSpace(strings.ToLower(cfg.LogLevel)) {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn", "warning":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	opts := &slog.HandlerOptions{Level: level}
	format := strings.TrimSpace(strings.ToLower(cfg.LogFormat))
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
