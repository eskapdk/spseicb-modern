// Package config resolves the auth service runtime settings from the
// environment. Secrets never have a production-safe default — see constitution
// §7.4: the process refuses to start in production without an explicit secret.
package config

import (
	"fmt"
	"os"
)

// Config holds everything the auth service needs to boot.
type Config struct {
	GRPCPort  string
	HTTPPort  string
	JWTSecret string
	LogLevel  string
	AppEnv    string
}

// devSecret is a placeholder used only when APP_ENV is not "production".
const devSecret = "dev-secret-change-me-32-characters"

// Load reads configuration from the environment, applying development defaults.
func Load() (Config, error) {
	cfg := Config{
		GRPCPort:  envOr("GRPC_PORT", "9081"),
		HTTPPort:  envOr("HTTP_PORT", "8081"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		LogLevel:  envOr("LOG_LEVEL", "info"),
		AppEnv:    envOr("APP_ENV", "development"),
	}

	if cfg.JWTSecret == "" {
		if cfg.AppEnv == "production" {
			return Config{}, fmt.Errorf("JWT_SECRET is required when APP_ENV=production")
		}
		cfg.JWTSecret = devSecret
	}

	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
