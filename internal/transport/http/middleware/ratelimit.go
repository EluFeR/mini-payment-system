package middleware

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/EluFeR/mini-payment-system/internal/domain"
	"github.com/EluFeR/mini-payment-system/internal/transport/http/response"
)

type bucket struct {
	count   int
	resetAt time.Time
}

// RateLimiter allows at most "limit" requests per "window" from one IP address.
// It lives in memory, so it is reset when the program restarts and it works
// for ONE program only. (A real system would share counters, for example in Redis.)
type RateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*bucket
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{limit: limit, window: window, hits: map[string]*bucket{}}
}

// allow returns (true, 0) or (false, seconds to wait).
func (rl *RateLimiter) allow(key string) (bool, int) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	// Clean old entries now and then so memory does not grow forever.
	if len(rl.hits) > 10000 {
		for k, b := range rl.hits {
			if now.After(b.resetAt) {
				delete(rl.hits, k)
			}
		}
	}

	b, ok := rl.hits[key]
	if !ok || now.After(b.resetAt) {
		rl.hits[key] = &bucket{count: 1, resetAt: now.Add(rl.window)}
		return true, 0
	}
	if b.count >= rl.limit {
		return false, int(time.Until(b.resetAt).Seconds()) + 1
	}
	b.count++
	return true, 0
}

// Middleware answers 429 when an IP sends too many requests.
// We use the real connection address, not X-Forwarded-For, because that header
// can be faked by the caller.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		allowed, wait := rl.allow(ip)
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(wait))
			response.Error(w, r, domain.ErrRateLimited)
			return
		}
		next.ServeHTTP(w, r)
	})
}
