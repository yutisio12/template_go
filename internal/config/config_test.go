package config_test

import (
	"strings"
	"testing"

	"github.com/agung/template-go/internal/config"
)

const validSecret = "this-is-a-development-secret-with-32-chars"

func setValidEnv(t *testing.T) {
	t.Helper()
	for key, value := range map[string]string{
		"APP_ENV":              "development",
		"DB_HOST":              "localhost",
		"DB_PORT":              "5432",
		"DB_USER":              "postgres",
		"DB_NAME":              "template_go",
		"JWT_SECRET":           validSecret,
		"JWT_ACCESS_TTL":       "15m",
		"JWT_REFRESH_TTL":      "168h",
		"RATELIMIT_DRIVER":     "memory",
		"CORS_ALLOWED_ORIGINS": "http://localhost:3000",
	} {
		t.Setenv(key, value)
	}
}

func TestParseDefaultValues(t *testing.T) {
	setValidEnv(t)

	cfg, err := config.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if cfg.HTTP.Addr != ":8080" {
		t.Errorf("HTTP.Addr = %q, want :8080", cfg.HTTP.Addr)
	}
	if cfg.HTTP.BasePath != "/api/v1" {
		t.Errorf("HTTP.BasePath = %q, want /api/v1", cfg.HTTP.BasePath)
	}
	if cfg.JWT.AccessTTL.Minutes() != 15 {
		t.Errorf("JWT.AccessTTL = %v, want 15m", cfg.JWT.AccessTTL)
	}
	if cfg.RateLimit.LoginRequests != 5 {
		t.Errorf("RateLimit.LoginRequests = %d, want 5", cfg.RateLimit.LoginRequests)
	}
	if cfg.CORS.AllowedHeaders == nil || len(cfg.CORS.AllowedHeaders) == 0 {
		t.Error("CORS.AllowedHeaders tidak terisi dari default")
	}
}

func TestParseNestedPrefixAndSlices(t *testing.T) {
	setValidEnv(t)
	t.Setenv("DB_MAX_CONNS", "25")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://a.example,https://b.example")

	cfg, err := config.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if cfg.Database.MaxConns != 25 {
		t.Errorf("Database.MaxConns = %d, want 25", cfg.Database.MaxConns)
	}
	if len(cfg.CORS.AllowedOrigins) != 2 {
		t.Errorf("CORS.AllowedOrigins = %v, want 2 entries", cfg.CORS.AllowedOrigins)
	}
}

func TestDatabaseDSN(t *testing.T) {
	dsn := (config.DatabaseConfig{
		Host:     "db.local",
		Port:     5433,
		User:     "user name",
		Password: "p@ss word",
		Name:     "template_go",
		SSLMode:  "require",
	}).DSN()

	for _, want := range []string{"postgres://", "user%20name", "p%40ss%20word", "db.local:5433", "/template_go", "sslmode=require"} {
		if !strings.Contains(dsn, want) {
			t.Errorf("DSN() = %q, tidak mengandung %q", dsn, want)
		}
	}
}

func TestValidateRejectsInsecureProduction(t *testing.T) {
	setValidEnv(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_COOKIE_SECURE", "false")

	_, err := config.Parse()
	if err == nil || !strings.Contains(err.Error(), "JWT_COOKIE_SECURE") {
		t.Fatalf("Parse() error = %v, want error JWT_COOKIE_SECURE", err)
	}
}

func TestValidateRejectsShortSecret(t *testing.T) {
	setValidEnv(t)
	t.Setenv("JWT_SECRET", "short")

	_, err := config.Parse()
	if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("Parse() error = %v, want error JWT_SECRET", err)
	}
}
