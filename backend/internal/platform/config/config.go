// Package config loads runtime configuration from the environment. Secrets
// only ever come from env vars, never from committed files.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr        string
	DatabaseURL     string
	JWTSecret       string
	JWTIssuer       string
	JWTTTL          time.Duration
	SeedDemo        bool
	SeedPassword    string
	WorkerPollEvery time.Duration
	Environment     string
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:        envOr("HTTP_ADDR", ":8080"),
		DatabaseURL:     envOr("DATABASE_URL", "postgres://forgecrm:forgecrm@localhost:5432/forgecrm?sslmode=disable"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		JWTIssuer:       envOr("JWT_ISSUER", "forgecrm"),
		JWTTTL:          12 * time.Hour,
		SeedDemo:        envBool("SEED_DEMO", true),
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

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return parsed
}
