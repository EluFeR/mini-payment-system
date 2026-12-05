package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

func TestErrorStatusCodes(t *testing.T) {
	cases := map[*domain.Error]int{
		domain.ErrUnauthorized:         http.StatusUnauthorized,
		domain.ErrInvalidCredentials:   http.StatusUnauthorized,
		domain.ErrForbidden:            http.StatusForbidden,
		domain.ErrNotFound:             http.StatusNotFound,
		domain.ErrEmailAlreadyUsed:     http.StatusConflict,
		domain.ErrIdempotencyConflict:  http.StatusConflict,
		domain.ErrInvalidAmount:        http.StatusBadRequest,
		domain.ErrIdempotencyKeyNeeded: http.StatusBadRequest,
		domain.ErrInsufficientFunds:    http.StatusUnprocessableEntity,
		domain.ErrWalletBlocked:        http.StatusUnprocessableEntity,
		domain.ErrCurrencyMismatch:     http.StatusUnprocessableEntity,
		domain.ErrSelfTransfer:         http.StatusUnprocessableEntity,
		domain.ErrRateLimited:          http.StatusTooManyRequests,
	}
	for e, want := range cases {
		rec := httptest.NewRecorder()
		Error(rec, httptest.NewRequest(http.MethodGet, "/", nil), e)
		if rec.Code != want {
			t.Errorf("%s: want %d, got %d", e.Code, want, rec.Code)
		}
	}
}

func TestErrorBodyHasCodeAndRequestID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "abc123")
	rec := httptest.NewRecorder()
	Error(rec, req, domain.ErrInsufficientFunds)

	var body map[string]map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"]["code"] != "INSUFFICIENT_FUNDS" || body["error"]["request_id"] != "abc123" {
		t.Errorf("unexpected body: %s", rec.Body.String())
	}
}

func TestUnknownErrorsDoNotLeakDetails(t *testing.T) {
	rec := httptest.NewRecorder()
	Error(rec, httptest.NewRequest(http.MethodGet, "/", nil), errors.New("password=SuperSecret db host 10.0.0.5"))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "SuperSecret") || strings.Contains(rec.Body.String(), "10.0.0.5") {
		t.Errorf("private details leaked: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "INTERNAL_ERROR") {
		t.Errorf("expected INTERNAL_ERROR, got %s", rec.Body.String())
	}
}