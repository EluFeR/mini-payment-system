package httptransport

import (
	"net/http"

	"github.com/EluFeR/mini-payment-system/internal/transport/http/middleware"
)

// Handlers groups all handlers, so NewRouter does not need a long list of arguments.
type Handlers struct {
	Auth     *AuthHandler
	Wallet   *WalletHandler
	Transfer *TransferHandler
	Health   *HealthHandler
}

// Limiters groups the two rate limiters.
type Limiters struct {
	General *middleware.RateLimiter // every request
	Auth    *middleware.RateLimiter // register and login only (stops password guessing)
}

func NewRouter(h Handlers, verifier middleware.TokenVerifier, devFunding bool, limits Limiters) http.Handler {
	mux := http.NewServeMux()
	requireAuth := middleware.Auth(verifier)

	// Public
	mux.HandleFunc("GET /healthz", h.Health.Healthz)
	mux.HandleFunc("GET /readyz", h.Health.Readyz)
	mux.Handle("POST /api/v1/auth/register", limits.Auth.Middleware(http.HandlerFunc(h.Auth.Register)))
	mux.Handle("POST /api/v1/auth/login", limits.Auth.Middleware(http.HandlerFunc(h.Auth.Login)))

	// Protected: the guard runs first
	mux.Handle("GET /api/v1/me", requireAuth(http.HandlerFunc(h.Auth.Me)))
	mux.Handle("GET /api/v1/wallets", requireAuth(http.HandlerFunc(h.Wallet.List)))
	mux.Handle("GET /api/v1/wallets/{id}/balance", requireAuth(http.HandlerFunc(h.Wallet.Balance)))
	mux.Handle("GET /api/v1/transfers", requireAuth(http.HandlerFunc(h.Transfer.List)))
	mux.Handle("POST /api/v1/transfers", requireAuth(http.HandlerFunc(h.Transfer.Create)))
	mux.Handle("GET /api/v1/transfers/{id}", requireAuth(http.HandlerFunc(h.Transfer.Get)))

	// Fake money: ONLY exists in development
	if devFunding {
		mux.Handle("POST /api/v1/dev/fund", requireAuth(http.HandlerFunc(h.Wallet.Fund)))
	}

	// Outermost runs first: RequestID -> Logging -> RateLimit -> Recover -> your routes
	return middleware.RequestID(middleware.Logging(limits.General.Middleware(middleware.Recover(mux))))
}
