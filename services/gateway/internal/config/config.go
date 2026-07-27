// Package config resolves the gateway runtime settings from the environment.
package config

import (
	"os"
	"strings"
)

// Config holds everything the gateway needs to boot.
type Config struct {
	HTTPPort       string
	AuthGRPCAddr   string
	AuthHTTPAddr   string
	AllowedOrigins []string
	LogLevel       string
	AppEnv         string
}

// Load reads configuration from the environment, applying development defaults.
func Load() Config {
	return Config{
		HTTPPort:     envOr("HTTP_PORT", "8080"),
		AuthGRPCAddr: envOr("AUTH_GRPC_ADDR", "localhost:9081"),
		AuthHTTPAddr: envOr("AUTH_HTTP_ADDR", "http://localhost:8081"),
		// Dev default is the Vite origin only — never "*" (constitution §7.5).
		AllowedOrigins: splitCSV(envOr("ALLOWED_ORIGINS", "http://localhost:5173")),
		LogLevel:       envOr("LOG_LEVEL", "info"),
		AppEnv:         envOr("APP_ENV", "development"),
	}
}

// IsProduction reports whether hardened behaviour (e.g. HSTS) should apply.
func (c Config) IsProduction() bool {
	return c.AppEnv == "production"
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
