// Package logger menyiapkan slog dengan format sesuai environment.
package logger

import (
	"log/slog"
	"os"
	"strings"
)

// New membuat logger. Development/test memakai text handler, selain itu JSON.
func New(appEnv, appName, level string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: ParseLevel(level)}

	var handler slog.Handler
	if appEnv == configDevelopment || appEnv == configTest {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	return slog.New(handler).With("app", appName, "env", appEnv)
}

// ParseLevel mengubah string menjadi slog.Level. Nilai tidak dikenal = info.
func ParseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

const (
	configDevelopment = "development"
	configTest        = "test"
)
