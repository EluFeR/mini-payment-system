package httptransport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(ctx context.Context) error { return f.err }

func TestReadyz(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"database ok", nil, http.StatusOK},
		{"database down", errors.New("down"), http.StatusServiceUnavailable},
	}
	for _, c := range cases {
		h := NewHealthHandler(fakePinger{err: c.err})
		rec := httptest.NewRecorder()
		h.Readyz(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		if rec.Code != c.want {
			t.Errorf("%s: want %d, got %d", c.name, c.want, rec.Code)
		}
	}
}

func TestHealthzAlwaysOK(t *testing.T) {
	h := NewHealthHandler(fakePinger{err: errors.New("down")})
	rec := httptest.NewRecorder()
	h.Healthz(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("healthz must stay 200, got %d", rec.Code)
	}
}
