package config

import (
	"os"
)

// Config holds application configuration.
type Config struct {
	Env         string
	HTTPPort    string
	DatabaseURL string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	env := getEnv("APP_ENV", "development")
	return Config{
		Env:         env,
		HTTPPort:    getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/ainyx_users?sslmode=disable"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

