package web

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// limiter begrenzt Anfragen je IP-Adresse in festen Zeitfenstern. Er hält
// nur Zähler im Speicher, keine Inhalte, und vergisst sie nach dem Fenster.
type limiter struct {
	max    int
	window time.Duration

	mu    sync.Mutex
	start time.Time
	count map[string]int
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{max: max, window: window, start: time.Now(), count: map[string]int{}}
}

func (l *limiter) allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.start) >= l.window {
		l.start = now
		l.count = map[string]int{}
	}
	l.count[ip]++
	return l.count[ip] <= l.max
}

func (l *limiter) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && !l.allow(clientIP(r), time.Now()) {
			w.Header().Set("Retry-After", "60")
			http.Error(w, "Zu viele Anfragen; bitte in einer Minute erneut.", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP nimmt den letzten Eintrag aus X-Forwarded-For (vom Proxy des
// Hosters angehängt), sonst die Gegenstelle.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[len(parts)-1])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
