package response

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

// JSON writes a successful answer.
func JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

// Error turns any error into our standard error JSON.
// Unknown errors become a generic 500 so we never leak private details.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	code := "INTERNAL_ERROR"
	message := "Something went wrong"
	status := http.StatusInternalServerError

	var de *domain.Error
	if errors.As(err, &de) {
		code = de.Code
		message = de.Message
		status = statusFor(de.Code)
	} else {
		slog.Error("unexpected error", "error", err, "path", r.URL.Path)
	}

	JSON(w, status, errorBody{Error: errorDetail{
		Code:      code,
		Message:   message,
		RequestID: r.Header.Get("X-Request-ID"), // filled properly on Day 3
	}})
}

func statusFor(code string) int {
	switch code {
	case "VALIDATION_ERROR", "INVALID_AMOUNT", "IDEMPOTENCY_KEY_REQUIRED":
		return http.StatusBadRequest // 400
	case "UNAUTHORIZED", "INVALID_CREDENTIALS":
		return http.StatusUnauthorized // 401
	case "FORBIDDEN":
		return http.StatusForbidden // 403
	case "NOT_FOUND":
		return http.StatusNotFound // 404
	case "EMAIL_ALREADY_USED", "IDEMPOTENCY_CONFLICT":
		return http.StatusConflict // 409
	case "INSUFFICIENT_FUNDS", "WALLET_BLOCKED", "CURRENCY_MISMATCH", "SELF_TRANSFER_NOT_ALLOWED":
		return http.StatusUnprocessableEntity // 422
	case "RATE_LIMITED":
		return http.StatusTooManyRequests // 429
	default:
		return http.StatusInternalServerError
	}
}
