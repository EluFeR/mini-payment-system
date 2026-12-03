package config

import (
	"errors"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env             string
	Port            string
	DatabaseURL     string
	JWTSecret       string
	JWTExpiry       time.Duration
	DefaultCurrency string
}

// Load reads settings from environment variables (your .env file).
func Load() (Config, error) {
	cfg := Config{
		Env:             getenv("APP_ENV", "development"),
		Port:            getenv("PORT", "8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		DefaultCurrency: getenv("DEFAULT_CURRENCY", "ETB"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 16 {
		return Config{}, errors.New("JWT_SECRET is required and must be at least 16 characters")
	}

	minutes, err := strconv.Atoi(getenv("JWT_EXPIRY_MINUTES", "15"))
	if err != nil || minutes <= 0 {
		return Config{}, errors.New("JWT_EXPIRY_MINUTES must be a positive number")
	}
	cfg.JWTExpiry = time.Duration(minutes) * time.Minute

	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}