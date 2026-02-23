package http

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type rateState struct {
	Count   int
	ResetAt time.Time
}

type InMemoryRateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	clients map[string]*rateState
}

func NewInMemoryRateLimiter(limit int, window time.Duration) *InMemoryRateLimiter {
	return &InMemoryRateLimiter{limit: limit, window: window, clients: map[string]*rateState{}}
}

func (rl *InMemoryRateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := clientKey(r)
		if uid, ok := UserIDFromContext(r.Context()); ok {
			id = "user:" + fmtInt(uid)
		}

		now := time.Now()
		rl.mu.Lock()
		st, ok := rl.clients[id]
		if !ok || now.After(st.ResetAt) {
			st = &rateState{Count: 0, ResetAt: now.Add(rl.window)}
			rl.clients[id] = st
		}
		st.Count++
		remaining := rl.limit - st.Count
		resetIn := int(time.Until(st.ResetAt).Seconds())
		rl.mu.Unlock()

		w.Header().Set("X-RateLimit-Limit", fmtInt(int64(rl.limit)))
		w.Header().Set("X-RateLimit-Remaining", fmtInt(int64(maxInt(remaining, 0))))
		w.Header().Set("X-RateLimit-Reset", fmtInt(int64(resetIn)))

		if st.Count > rl.limit {
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func clientKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func fmtInt(v int64) string { return strconv.FormatInt(v, 10) }
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
