package config

import "os"

// Config holds process configuration loaded from the environment.
// It intentionally contains no provider wiring yet.
type Config struct {
	Port        string
	Environment string
	DatabaseURL string
	FrontendURL string
}

func Load() Config {
	return Config{
		Port:        envOr("PORT", "8080"),
		Environment: envOr("APP_ENV", "development"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		FrontendURL: envOr("FRONTEND_URL", "http://localhost:3000"),
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
