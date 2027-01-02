package config

import (
	"fmt"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var schemaPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// resolveHTTPAddr prefers an explicit HTTP_ADDR (local/compose). On Render
// only PORT is provided, so fall back to :PORT; otherwise keep :8080.
func resolveHTTPAddr() (string, error) {
	if addr := strings.TrimSpace(os.Getenv("HTTP_ADDR")); addr != "" {
		if err := validateAddrPort(addr); err != nil {
			return "", fmt.Errorf("HTTP_ADDR %q is invalid: %w", addr, err)
		}
		return addr, nil
	}
	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
		n, err := parsePort(port)
		if err != nil {
			return "", fmt.Errorf("PORT %q is invalid: %w", port, err)
		}
		return ":" + strconv.Itoa(n), nil
	}
	return ":8080", nil
}

func validateAddrPort(addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	_, err = parsePort(port)
	return err
}

func parsePort(raw string) (int, error) {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 65535 {
		return 0, fmt.Errorf("port must be an integer between 1 and 65535")
	}
	return n, nil
}

// resolveDBSchema isolates ForgeCRM tables when it shares one PostgreSQL
// database with other apps. The identifier is validated strictly because it
// is interpolated into DDL/search_path where bind parameters cannot be used.
func resolveDBSchema() (string, error) {
	schema := strings.TrimSpace(os.Getenv("DB_SCHEMA"))
	if schema == "" {
		return "public", nil
	}
	if !schemaPattern.MatchString(schema) {
		return "", fmt.Errorf("DB_SCHEMA %q is invalid: must match ^[a-z][a-z0-9_]*$", schema)
	}
	return schema, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) (bool, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean (true/false)", key)
	}
	return parsed, nil
}
