package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/EluFeR/mini-payment-system/internal/domain"
	"github.com/EluFeR/mini-payment-system/internal/transport/http/response"
)

type ctxKey string

const userIDKey ctxKey = "user_id"

// TokenVerifier is anything that can check a token and return the user id.
type TokenVerifier interface {
	Verify(token string) (string, error)
}

// Auth is the security guard. Without a valid token the request stops here.
func Auth(verifier TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				response.Error(w, r, domain.ErrUnauthorized)
				return
			}

			userID, err := verifier.Verify(strings.TrimSpace(parts[1]))
			if err != nil {
				response.Error(w, r, domain.ErrUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext lets a handler ask "who is making this request?"
func UserIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey).(string)
	return id, ok && id != ""
}
