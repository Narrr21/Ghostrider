package config

import (
	"fmt"
	"os"
)

type Config struct {
	Host        string
	Port        string
	DatabaseURL string
}

func Load() (Config, error) {
	cfg := Config{
		Host:        env("APP_HOST", "0.0.0.0"),
		Port:        env("APP_PORT", "8080"),
		DatabaseURL: env("DATABASE_URL", "postgres://ghostrider:ghostrider@localhost:5432/ghostrider?sslmode=disable"),
	}
	if cfg.Port == "" {
		return Config{}, fmt.Errorf("APP_PORT cannot be empty")
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL cannot be empty")
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
