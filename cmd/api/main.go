// Command api adalah entrypoint boilerplate.
// Fase 0 hanya memuat config + logger; wiring server ditambahkan di fase 5.
package main

import (
	"log/slog"
	"os"

	"github.com/agung/template-go/internal/config"
	"github.com/agung/template-go/internal/platform/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		// Logger belum tersedia saat config gagal, tulis ke stderr.
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	log := logger.New(cfg.AppEnv, cfg.AppName, cfg.LogLevel)
	slog.SetDefault(log)

	log.Info("application initialized",
		"http_addr", cfg.HTTP.Addr,
		"base_path", cfg.HTTP.BasePath,
		"database", cfg.Database.Name,
	)
}
