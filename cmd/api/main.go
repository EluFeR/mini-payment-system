package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	"github.com/EluFeR/mini-payment-system/internal/app/auth"
	"github.com/EluFeR/mini-payment-system/internal/app/transfer"
	"github.com/EluFeR/mini-payment-system/internal/app/wallet"
	"github.com/EluFeR/mini-payment-system/internal/config"
	"github.com/EluFeR/mini-payment-system/internal/observability"
	"github.com/EluFeR/mini-payment-system/internal/repository/postgres"
	httptransport "github.com/EluFeR/mini-payment-system/internal/transport/http"
	"github.com/EluFeR/mini-payment-system/internal/transport/http/middleware"
)

func main() {
	observability.Setup()
	_ = godotenv.Load() // reads .env if it exists

	cfg, err := config.Load()
	if err != nil {
		slog.Error("bad configuration", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("cannot connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	devFunding := cfg.Env == "development"

	// Wire the pieces together
	userRepo := postgres.NewUserRepo(pool)
	walletRepo := postgres.NewWalletRepo(pool)
	transferRepo := postgres.NewTransferRepo(pool)

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTExpiry)
	authService := auth.NewService(userRepo, tokens, cfg.DefaultCurrency)
	walletService := wallet.NewService(walletRepo, devFunding)
	transferService := transfer.NewService(transferRepo)

	handlers := httptransport.Handlers{
		Auth:     httptransport.NewAuthHandler(authService, tokens),
		Wallet:   httptransport.NewWalletHandler(walletService),
		Transfer: httptransport.NewTransferHandler(transferService),
		Health:   httptransport.NewHealthHandler(pool),
	}
	limits := httptransport.Limiters{
		General: middleware.NewRateLimiter(cfg.RateLimitPerMinute, time.Minute),
		Auth:    middleware.NewRateLimiter(cfg.AuthRateLimitPerMinute, time.Minute),
	}
	router := httptransport.NewRouter(handlers, tokens, devFunding, limits)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16, // 64 KB of headers at most
	}

	slog.Info("server starting", "port", cfg.Port, "env", cfg.Env, "dev_funding", devFunding)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}