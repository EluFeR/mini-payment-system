package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
}

func TestRateLimiterBlocksAfterLimit(t *testing.T) {
	h := NewRateLimiter(3, time.Minute).Middleware(okHandler())

	for i := 1; i <= 5; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		want := http.StatusOK
		if i > 3 {
			want = http.StatusTooManyRequests
		}
		if rec.Code != want {
			t.Errorf("request %d: want %d, got %d", i, want, rec.Code)
		}
		if i > 3 && rec.Header().Get("Retry-After") == "" {
			t.Error("a 429 answer must have a Retry-After header")
		}
	}

	// A different IP address has its own counter
	other := httptest.NewRequest(http.MethodGet, "/", nil)
	other.RemoteAddr = "203.0.113.9:5555"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, other)
	if rec.Code != http.StatusOK {
		t.Errorf("another IP should not be blocked, got %d", rec.Code)
	}
}

func TestRateLimiterResetsAfterWindow(t *testing.T) {
	h := NewRateLimiter(1, 50*time.Millisecond).Middleware(okHandler())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second request should be blocked, got %d", rec.Code)
	}

	time.Sleep(80 * time.Millisecond)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("after the window it should work again, got %d", rec.Code)
	}
}
