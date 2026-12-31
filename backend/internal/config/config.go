package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv                         string
	AppPort                        string
	DBHost                         string
	DBPort                         string
	DBUser                         string
	DBPassword                     string
	DBName                         string
	DBMaxOpenConnections           int
	DBMaxIdleConnections           int
	DBConnectionMaxLifetimeMinutes int
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:     getEnv("APP_ENV", "development"),
		AppPort:    getEnv("APP_PORT", "8080"),
		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: "root", //os.Getenv("DB_PASSWORD")
		DBName:     getEnv("DB_NAME", "referral_intelligence"),
	}

	var err error

	cfg.DBMaxOpenConnections, err = getInt("DB_MAX_OPEN_CONNECTIONS", 25)
	if err != nil {
		return nil, err
	}

	cfg.DBMaxIdleConnections, err = getInt("DB_MAX_IDLE_CONNECTIONS", 10)
	if err != nil {
		return nil, err
	}

	cfg.DBConnectionMaxLifetimeMinutes, err = getInt("DB_CONNECTION_MAX_LIFETIME_MINUTES", 5)
	if err != nil {
		return nil, err
	}

	if cfg.DBHost == "" || cfg.DBPort == "" || cfg.DBUser == "" || cfg.DBName == "" {
		return nil, fmt.Errorf("database configuration is incomplete")
	}

	if cfg.DBMaxOpenConnections <= 0 ||
		cfg.DBMaxIdleConnections < 0 ||
		cfg.DBConnectionMaxLifetimeMinutes <= 0 {
		return nil, fmt.Errorf("invalid database pool configuration")
	}

	if cfg.DBMaxIdleConnections > cfg.DBMaxOpenConnections {
		return nil, fmt.Errorf("idle connections cannot exceed max open connections")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}

func getInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)

	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid integer for %s: %w", key, err)
	}

	return parsed, nil
}
