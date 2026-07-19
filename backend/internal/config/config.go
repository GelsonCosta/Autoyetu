package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	Env       string
	Port      int
	JWTSecret string
	Database  DatabaseConfig
}

// DatabaseConfig holds database specific configurations
type DatabaseConfig struct {
	URL string
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file from the current directory, if it exists
	_ = godotenv.Load(".env")
	// Load .env file from the root directory, if it exists
	_ = godotenv.Load("../.env")

	portStr := getEnv("PORT", "8080")
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid PORT value: %w", err)
	}

	cfg := &Config{
		Env:       getEnv("APP_ENV", "development"),
		Port:      port,
		JWTSecret: getEnv("JWT_SECRET", "super_secret_key_change_me"),
		Database: DatabaseConfig{
			URL: getEnv("DATABASE_URL", ""),
		},
	}

	if cfg.Database.URL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is required")
	}

	return cfg, nil
}

// getEnv gets an environment variable or returns a fallback
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
