package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env                    string
	Port                   string
	DatabaseURL            string
	JWTSecret              string
	JWTExpiry              time.Duration
	DefaultCurrency        string
	RateLimitPerMinute     int // all requests, per IP address
	AuthRateLimitPerMinute int // register and login only, per IP address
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

	minutes, err := positiveInt("JWT_EXPIRY_MINUTES", 15)
	if err != nil {
		return Config{}, err
	}
	cfg.JWTExpiry = time.Duration(minutes) * time.Minute

	if cfg.RateLimitPerMinute, err = positiveInt("RATE_LIMIT_PER_MINUTE", 120); err != nil {
		return Config{}, err
	}
	if cfg.AuthRateLimitPerMinute, err = positiveInt("AUTH_RATE_LIMIT_PER_MINUTE", 20); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func positiveInt(key string, fallback int) (int, error) {
	n, err := strconv.Atoi(getenv(key, strconv.Itoa(fallback)))
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s must be a positive number", key)
	}
	return n, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
