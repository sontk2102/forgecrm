// Package config loads runtime configuration from the environment. Secrets
// only ever come from env vars, never from committed files.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr        string
	DatabaseURL     string
	DBSchema        string
	StaticDir       string
	EmbedWorker     bool
	JWTSecret       string
	JWTIssuer       string
	JWTTTL          time.Duration
	SeedDemo        bool
	SeedPassword    string
	WorkerPollEvery time.Duration
	Environment     string
}

func Load() (Config, error) {
	addr, err := resolveHTTPAddr()
	if err != nil {
		return Config{}, err
	}
	schema, err := resolveDBSchema()
	if err != nil {
		return Config{}, err
	}
	seedDemo, err := envBool("SEED_DEMO", true)
	if err != nil {
		return Config{}, err
	}
	embedWorker, err := envBool("EMBED_WORKER", false)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		HTTPAddr:        addr,
		DatabaseURL:     envOr("DATABASE_URL", "postgres://forgecrm:forgecrm@localhost:5432/forgecrm?sslmode=disable"),
		DBSchema:        schema,
		StaticDir:       strings.TrimSpace(os.Getenv("STATIC_DIR")),
		EmbedWorker:     embedWorker,
		JWTSecret:       os.Getenv("JWT_SECRET"),
		JWTIssuer:       envOr("JWT_ISSUER", "forgecrm"),
		JWTTTL:          12 * time.Hour,
		SeedDemo:        seedDemo,
		SeedPassword:    envOr("SEED_DEMO_PASSWORD", "Forge@123"),
		WorkerPollEvery: 2 * time.Second,
		Environment:     envOr("APP_ENV", "development"),
	}
	if cfg.JWTSecret == "" {
		if cfg.Environment == "production" {
			return cfg, fmt.Errorf("JWT_SECRET is required in production")
		}
		cfg.JWTSecret = "dev-only-secret-change-me"
	}
	if hours := os.Getenv("JWT_TTL_HOURS"); hours != "" {
		n, err := strconv.Atoi(hours)
		if err != nil || n < 1 {
			return cfg, fmt.Errorf("JWT_TTL_HOURS must be a positive integer")
		}
		cfg.JWTTTL = time.Duration(n) * time.Hour
	}
	return cfg, nil
}
