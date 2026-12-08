// Package config loads and validates runtime configuration from environment
// variables (and an optional local .env file). No other package reads
// environment variables directly — every tunable or secret in the system
// flows through the Config struct built here, so every tunable is visible in
// one place and every required value fails fast at boot instead of panicking
// deep in a request handler.
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

// Config is the fully-resolved application configuration. Fields are grouped
// by the subsystem that owns them.
type Config struct {
	App        App
	Database   Database
	Auth       Auth
	CORS       CORS
	RateLimit  RateLimit
	Frontend   Frontend
	Newsletter Newsletter
	Storage    Storage
	SMTP       SMTP
}

type App struct {
	Env             string        `env:"APP_ENV" envDefault:"development"`
	Port            int           `env:"APP_PORT" envDefault:"8080"`
	PortalMode      string        `env:"PORTAL_MODE" envDefault:"admin"`
	LogLevel        string        `env:"LOG_LEVEL" envDefault:"info"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"15s"`
	RequestTimeout  time.Duration `env:"REQUEST_TIMEOUT" envDefault:"30s"`
}

func (a App) IsProduction() bool { return a.Env == "production" }

type Database struct {
	URL             string        `env:"DATABASE_URL,required"`
	MaxConns        int32         `env:"DATABASE_MAX_CONNS" envDefault:"10"`
	MinConns        int32         `env:"DATABASE_MIN_CONNS" envDefault:"2"`
	ConnMaxLifetime time.Duration `env:"DATABASE_CONN_MAX_LIFETIME" envDefault:"1h"`
	MigrationsPath  string        `env:"DATABASE_MIGRATIONS_PATH" envDefault:"file://internal/db/migrations"`
	AutoMigrate     bool          `env:"DATABASE_AUTO_MIGRATE" envDefault:"true"`
}

type Auth struct {
	JWTSecret              string        `env:"JWT_SECRET,required"`
	AccessTokenTTL         time.Duration `env:"JWT_ACCESS_TOKEN_TTL" envDefault:"24h"`
	AdminBootstrapEmail    string        `env:"ADMIN_BOOTSTRAP_EMAIL"`
	AdminBootstrapPassword string        `env:"ADMIN_BOOTSTRAP_PASSWORD"`
}

// CORS origins are always explicit and environment-supplied — never a
// hardcoded frontend domain — because the same binary serves local dev,
// staging, and production frontends from different origins.
type CORS struct {
	AllowedOrigins []string `env:"CORS_ALLOWED_ORIGINS,required" envSeparator:","`
}

type RateLimit struct {
	PublicRPS   float64 `env:"RATE_LIMIT_PUBLIC_RPS" envDefault:"2"`
	PublicBurst int     `env:"RATE_LIMIT_PUBLIC_BURST" envDefault:"10"`
}

// Frontend holds the settings needed to call back into the Next.js frontend
// when content changes, so editors see updates without waiting for the
// frontend's own cache TTL to expire.
type Frontend struct {
	RevalidateURL     string        `env:"FRONTEND_REVALIDATE_URL"`
	RevalidateSecret  string        `env:"FRONTEND_REVALIDATE_SECRET"`
	RevalidateTimeout time.Duration `env:"FRONTEND_REVALIDATE_TIMEOUT" envDefault:"5s"`
}

type Newsletter struct {
	WebhookURL     string        `env:"NEWSLETTER_WEBHOOK_URL"`
	WebhookToken   string        `env:"NEWSLETTER_WEBHOOK_TOKEN"`
	WebhookTimeout time.Duration `env:"NEWSLETTER_WEBHOOK_TIMEOUT" envDefault:"5s"`
}

// Storage holds the configuration for Cloudflare R2 / S3-compatible object storage.
type Storage struct {
	Endpoint        string `env:"STORAGE_ENDPOINT" envDefault:"https://e9b3685f470b0935209bd7e768109d2a.r2.cloudflarestorage.com"`
	Bucket          string `env:"STORAGE_BUCKET" envDefault:"dextaafricastorage"`
	Region          string `env:"STORAGE_REGION" envDefault:"auto"`
	AccessKeyID     string `env:"STORAGE_ACCESS_KEY_ID"`
	SecretAccessKey string `env:"STORAGE_SECRET_ACCESS_KEY"`
	PublicURL       string `env:"STORAGE_PUBLIC_URL"`
}

type SMTP struct {
	Host     string `env:"SMTP_HOST" envDefault:"127.0.0.1"`
	Port     int    `env:"SMTP_PORT" envDefault:"1025"`
	User     string `env:"SMTP_USER"`
	Password string `env:"SMTP_PASS"`
	From     string `env:"EMAIL_FROM" envDefault:"Dexta Africa Reception <operations@dextaafrica.com>"`
}

func (s SMTP) IsConfigured() bool {
	return s.Host != "" && s.Port > 0
}

func (s Storage) IsConfigured() bool {
	return s.Endpoint != "" && s.Bucket != "" && s.AccessKeyID != "" && s.SecretAccessKey != ""
}

func (s Storage) BasePublicURL() string {
	if s.PublicURL != "" {
		return strings.TrimRight(s.PublicURL, "/")
	}
	return fmt.Sprintf("%s/%s", strings.TrimRight(s.Endpoint, "/"), s.Bucket)
}

// Load reads a .env file when present (local development convenience only —
// production deployments are expected to inject real environment variables)
// then parses and validates the environment into a Config.
func Load() (*Config, error) {
	// Attempt loading environment files from local or parent directory
	_ = godotenv.Load(".env", ".env-prod", "../.env", "../.env-prod")

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config: parse environment: %w", err)
	}

	// Canonicalize CORS allowed origins (strip trailing slashes to match browser Origin headers)
	for i := range cfg.CORS.AllowedOrigins {
		cfg.CORS.AllowedOrigins[i] = strings.TrimRight(strings.TrimSpace(cfg.CORS.AllowedOrigins[i]), "/")
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if len(c.Auth.JWTSecret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	c.App.PortalMode = strings.ToLower(strings.TrimSpace(c.App.PortalMode))
	if c.App.PortalMode != "ops" && c.App.PortalMode != "admin" {
		return fmt.Errorf("PORTAL_MODE must be ops or admin")
	}
	if c.App.Port <= 0 || c.App.Port > 65535 {
		return fmt.Errorf("APP_PORT must be between 1 and 65535")
	}
	for _, origin := range c.CORS.AllowedOrigins {
		if origin == "" {
			return fmt.Errorf("CORS_ALLOWED_ORIGINS contains an empty origin")
		}
	}
	if (c.Auth.AdminBootstrapEmail == "") != (c.Auth.AdminBootstrapPassword == "") {
		return fmt.Errorf("ADMIN_BOOTSTRAP_EMAIL and ADMIN_BOOTSTRAP_PASSWORD must be set together")
	}
	if (c.Storage.AccessKeyID == "") != (c.Storage.SecretAccessKey == "") {
		return fmt.Errorf("STORAGE_ACCESS_KEY_ID and STORAGE_SECRET_ACCESS_KEY must be set together")
	}
	return nil
}
