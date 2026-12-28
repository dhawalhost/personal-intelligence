package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	AppEnv   string
	HTTPAddr string
	LogLevel string
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:   valueOrDefault("APP_ENV", "development"),
		HTTPAddr: valueOrDefault("HTTP_ADDR", ":8080"),
		LogLevel: strings.ToLower(valueOrDefault("LOG_LEVEL", "info")),
	}
	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return Config{}, fmt.Errorf("invalid LOG_LEVEL %q: expected debug, info, warn, or error", cfg.LogLevel)
	}
	return cfg, nil
}

func valueOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
