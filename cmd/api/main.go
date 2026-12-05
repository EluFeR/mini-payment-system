package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	"github.com/EluFeR/mini-payment-system/internal/bootstrap"
	"github.com/EluFeR/mini-payment-system/internal/config"
	"github.com/EluFeR/mini-payment-system/internal/observability"
	"github.com/EluFeR/mini-payment-system/internal/repository/postgres"
)

func main() {
	observability.Setup()
	_ = godotenv.Load() // reads .env if it exists

	cfg, err := config.Load()
	if err != nil {
		slog.Error("bad configuration", "error", err)
		os.Exit(1)
	}

	pool, err := postgres.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("cannot connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           bootstrap.NewHandler(pool, cfg),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}

	slog.Info("server starting", "port", cfg.Port, "env", cfg.Env, "dev_funding", cfg.Env == "development")
	if err := server.ListenAndServe(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
