package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds runtime configuration for the StockFlow API server.
type Config struct {
	Port              string
	DatabaseURL       string
	CORSAllowedOrigin string
}

// Load reads configuration from .env (if present) and environment variables.
func Load() Config {
	_ = godotenv.Load()

	port := getEnv("PORT", "8080")
	dbURL := getEnv("DATABASE_URL", "postgres://stockflow:stockflow@localhost:5432/stockflow?sslmode=disable")
	corsOrigin := getEnv("CORS_ALLOWED_ORIGIN", "http://localhost:5173")

	return Config{
		Port:              port,
		DatabaseURL:       dbURL,
		CORSAllowedOrigin: corsOrigin,
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
