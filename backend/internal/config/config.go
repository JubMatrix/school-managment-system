package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application.
type Config struct {
	AppPort      string
	DatabasePath string
	SQLDir       string
	JWTSecret    string
	JWTExpiryHrs int
	CORSOrigins  []string
	StaticDir    string
}

// Load reads configuration from .env file and environment variables.
func Load() (*Config, error) {
	// Load .env file (ignore error if file doesn't exist — env vars may already be set)
	_ = godotenv.Load()

	jwtExpiry, err := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRY_HOURS: %w", err)
	}

	cfg := &Config{
		AppPort:      getEnv("APP_PORT", "8080"),
		DatabasePath: getEnv("DATABASE_PATH", "data/school.db"),
		SQLDir:       getEnv("SQL_DIR", "../database"),
		JWTSecret:    getEnv("JWT_SECRET", ""),
		JWTExpiryHrs: jwtExpiry,
		CORSOrigins:  splitList(getEnv("CORS_ORIGINS", "http://localhost:5173")),
		StaticDir:    getEnv("STATIC_DIR", "../frontend/dist"),
	}

	// JWT_SECRET is optional: without it a random secret is made once and kept in data/jwt_secret
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func splitList(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
