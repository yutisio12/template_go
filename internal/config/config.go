// Package config memuat dan memvalidasi konfigurasi aplikasi dari environment.
package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Nilai APP_ENV yang dikenal.
const (
	EnvDevelopment = "development"
	EnvTest        = "test"
	EnvStaging     = "staging"
	EnvProduction  = "production"
)

// Config adalah semua konfigurasi aplikasi. Field env dibaca sekali saat startup.
type Config struct {
	AppEnv   string `env:"APP_ENV" envDefault:"development"`
	AppName  string `env:"APP_NAME" envDefault:"template-go"`
	LogLevel string `env:"LOG_LEVEL" envDefault:"info"`

	HTTP      HTTPConfig      `envPrefix:"HTTP_"`
	Database  DatabaseConfig  `envPrefix:"DB_"`
	JWT       JWTConfig       `envPrefix:"JWT_"`
	RateLimit RateLimitConfig `envPrefix:"RATELIMIT_"`
	CORS      CORSConfig      `envPrefix:"CORS_"`
}

// HTTPConfig mengatur server HTTP dan shutdown.
type HTTPConfig struct {
	Addr            string        `env:"ADDR" envDefault:":8080"`
	BasePath        string        `env:"BASE_PATH" envDefault:"/api/v1"`
	ReadTimeout     time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout    time.Duration `env:"WRITE_TIMEOUT" envDefault:"10s"`
	IdleTimeout     time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

// DatabaseConfig mengatur koneksi PostgreSQL.
type DatabaseConfig struct {
	Host            string        `env:"HOST" envDefault:"localhost"`
	Port            int           `env:"PORT" envDefault:"5432"`
	User            string        `env:"USER" envDefault:"postgres"`
	Password        string        `env:"PASSWORD" envDefault:"postgres"`
	Name            string        `env:"NAME" envDefault:"template_go"`
	SSLMode         string        `env:"SSLMODE" envDefault:"disable"`
	MaxConns        int32         `env:"MAX_CONNS" envDefault:"10"`
	MinConns        int32         `env:"MIN_CONNS" envDefault:"2"`
	MaxConnLifetime time.Duration `env:"MAX_CONN_LIFETIME" envDefault:"30m"`
}

// DSN mengembalikan connection string untuk pgxpool.
func (c DatabaseConfig) DSN() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   net.JoinHostPort(c.Host, strconv.Itoa(c.Port)),
		Path:   "/" + c.Name,
	}
	q := u.Query()
	q.Set("sslmode", c.SSLMode)
	u.RawQuery = q.Encode()
	return u.String()
}

// JWTConfig mengatur token dan cookie autentikasi.
type JWTConfig struct {
	Secret         string        `env:"SECRET"`
	AccessTTL      time.Duration `env:"ACCESS_TTL" envDefault:"15m"`
	RefreshTTL     time.Duration `env:"REFRESH_TTL" envDefault:"168h"`
	CookieDomain   string        `env:"COOKIE_DOMAIN"`
	CookieSecure   bool          `env:"COOKIE_SECURE" envDefault:"false"`
	CSRFCookieName string        `env:"CSRF_COOKIE_NAME" envDefault:"csrf_token"`
	CSRFHeaderName string        `env:"CSRF_HEADER_NAME" envDefault:"X-CSRF-Token"`
}

// RateLimitConfig mengatur limiter global dan limiter endpoint login.
type RateLimitConfig struct {
	Driver         string        `env:"DRIVER" envDefault:"memory"`
	GlobalRequests int           `env:"GLOBAL_REQUESTS" envDefault:"100"`
	GlobalWindow   time.Duration `env:"GLOBAL_WINDOW" envDefault:"1m"`
	LoginRequests  int           `env:"LOGIN_REQUESTS" envDefault:"5"`
	LoginWindow    time.Duration `env:"LOGIN_WINDOW" envDefault:"1m"`
}

// CORSConfig mengatur origin/method/header yang diizinkan.
type CORSConfig struct {
	AllowedOrigins []string `env:"ALLOWED_ORIGINS" envDefault:"http://localhost:3000"`
	AllowedMethods []string `env:"ALLOWED_METHODS" envDefault:"GET,POST,PUT,PATCH,DELETE,OPTIONS"`
	AllowedHeaders []string `env:"ALLOWED_HEADERS" envDefault:"Content-Type,X-CSRF-Token,X-Request-ID"`
}

// Load membaca file .env bila ada lalu mem-parsing environment.
func Load() (Config, error) {
	// File .env opsional: dalam container nilai datang langsung dari environment.
	_ = godotenv.Load()
	return Parse()
}

// Parse mem-parsing environment tanpa membaca file .env (berguna untuk test).
func Parse() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("config: parse environment: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate menolak konfigurasi yang tidak aman atau tidak masuk akal.
func (c Config) Validate() error {
	var problems []string

	switch c.AppEnv {
	case EnvDevelopment, EnvTest, EnvStaging, EnvProduction:
	default:
		problems = append(problems, "APP_ENV harus development/test/staging/production")
	}
	if strings.TrimSpace(c.AppName) == "" {
		problems = append(problems, "APP_NAME tidak boleh kosong")
	}
	if strings.TrimSpace(c.HTTP.Addr) == "" {
		problems = append(problems, "HTTP_ADDR tidak boleh kosong")
	}
	if !strings.HasPrefix(c.HTTP.BasePath, "/") {
		problems = append(problems, "HTTP_BASE_PATH harus diawali '/'")
	}
	for name, d := range map[string]time.Duration{
		"HTTP_READ_TIMEOUT":     c.HTTP.ReadTimeout,
		"HTTP_WRITE_TIMEOUT":    c.HTTP.WriteTimeout,
		"HTTP_IDLE_TIMEOUT":     c.HTTP.IdleTimeout,
		"HTTP_SHUTDOWN_TIMEOUT": c.HTTP.ShutdownTimeout,
	} {
		if d <= 0 {
			problems = append(problems, name+" harus lebih dari 0")
		}
	}

	if strings.TrimSpace(c.Database.Host) == "" || strings.TrimSpace(c.Database.User) == "" || strings.TrimSpace(c.Database.Name) == "" {
		problems = append(problems, "DB_HOST, DB_USER, dan DB_NAME wajib diisi")
	}
	if c.Database.Port < 1 || c.Database.Port > 65535 {
		problems = append(problems, "DB_PORT harus antara 1 dan 65535")
	}
	if c.Database.MaxConns <= 0 || c.Database.MinConns < 0 || c.Database.MinConns > c.Database.MaxConns {
		problems = append(problems, "DB_MIN_CONNS/DB_MAX_CONNS tidak valid")
	}
	if c.Database.MaxConnLifetime <= 0 {
		problems = append(problems, "DB_MAX_CONN_LIFETIME harus lebih dari 0")
	}
	switch c.Database.SSLMode {
	case "disable", "require", "verify-ca", "verify-full":
	default:
		problems = append(problems, "DB_SSLMODE tidak dikenal")
	}

	if len(c.JWT.Secret) < 32 {
		problems = append(problems, "JWT_SECRET minimal 32 karakter")
	}
	if c.JWT.AccessTTL <= 0 || c.JWT.RefreshTTL <= c.JWT.AccessTTL {
		problems = append(problems, "JWT_REFRESH_TTL harus lebih besar dari JWT_ACCESS_TTL")
	}
	if strings.TrimSpace(c.JWT.CSRFCookieName) == "" || strings.TrimSpace(c.JWT.CSRFHeaderName) == "" {
		problems = append(problems, "JWT_CSRF_COOKIE_NAME dan JWT_CSRF_HEADER_NAME wajib diisi")
	}
	if c.AppEnv == EnvProduction && !c.JWT.CookieSecure {
		problems = append(problems, "JWT_COOKIE_SECURE wajib true di production")
	}

	switch c.RateLimit.Driver {
	case "memory", "redis":
	default:
		problems = append(problems, "RATELIMIT_DRIVER harus memory atau redis")
	}
	if c.RateLimit.GlobalRequests <= 0 || c.RateLimit.GlobalWindow <= 0 ||
		c.RateLimit.LoginRequests <= 0 || c.RateLimit.LoginWindow <= 0 {
		problems = append(problems, "konfigurasi RATELIMIT_* harus lebih dari 0")
	}
	if len(c.CORS.AllowedOrigins) == 0 {
		problems = append(problems, "CORS_ALLOWED_ORIGINS tidak boleh kosong")
	}

	if len(problems) > 0 {
		return fmt.Errorf("config: %s", strings.Join(problems, "; "))
	}
	return nil
}
