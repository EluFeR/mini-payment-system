// Package bootstrap connects all the pieces (repositories, services, handlers).
// main.go and the integration tests both use it, so they run the SAME app.
package bootstrap

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/EluFeR/mini-payment-system/internal/app/auth"
	"github.com/EluFeR/mini-payment-system/internal/app/transfer"
	"github.com/EluFeR/mini-payment-system/internal/app/wallet"
	"github.com/EluFeR/mini-payment-system/internal/config"
	"github.com/EluFeR/mini-payment-system/internal/repository/postgres"
	httptransport "github.com/EluFeR/mini-payment-system/internal/transport/http"
	"github.com/EluFeR/mini-payment-system/internal/transport/http/middleware"
)

// NewHandler builds the complete HTTP application.
func NewHandler(pool *pgxpool.Pool, cfg config.Config) http.Handler {
	devFunding := cfg.Env == "development"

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
	return httptransport.NewRouter(handlers, tokens, devFunding, limits)
}
