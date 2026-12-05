package middleware

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/EluFeR/mini-payment-system/internal/transport/http/response"
)

// Recover catches a crash (panic) inside a handler and answers with a safe 500
// instead of killing the whole program or showing private details.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recovered",
					"request_id", RequestIDFromContext(r.Context()),
					"panic", rec)
				response.Error(w, r, errors.New("panic recovered"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
