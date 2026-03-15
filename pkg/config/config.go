// Package config provides shared configuration loading for all services.
//
// Configuration is loaded from environment variables with sensible defaults.
// TODO: Add support for YAML/TOML config files and Viper integration.
package config

import (
	"os"
	"strconv"
)

// Config holds the common configuration shared across all services.
type Config struct {
	// Service identity
	ServiceName string
	Environment string // development, staging, production

	// Server
	Port     int
	GRPCPort int

	// Logging
	LogLevel string // debug, info, warn, error

	// Database
	DatabaseURL string

	// Redis
	RedisURL string

	// Auth
	JWTSecret string
}

// Load reads configuration from environment variables with defaults.
func Load() *Config {
	return &Config{
		ServiceName: getEnv("SERVICE_NAME", "openclaw-service"),
		Environment: getEnv("ENVIRONMENT", "development"),
		Port:        getEnvInt("PORT", 8080),
		GRPCPort:    getEnvInt("GRPC_PORT", 9090),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://openclaw:openclaw@localhost:5432/openclaw?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:   getEnv("JWT_SECRET", ""),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
