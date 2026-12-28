// Package config reads settings from the environment.
package config

import "os"

// Config holds everything the service needs to start.
type Config struct {
	DatabaseURL string
	Addr        string
}

// Load returns the configuration; the defaults match docker-compose.yml.
func Load() Config {
	return Config{
		DatabaseURL: env("DATABASE_URL", "postgres://stockflow:stockflow@localhost:5432/stockflow?sslmode=disable"),
		Addr:        env("ADDR", ":8081"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
