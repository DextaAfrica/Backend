package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/DextaAfrica/Backend/internal/apperror"
	"github.com/DextaAfrica/Backend/internal/transport/http/response"
)

// visitor tracks the token bucket for a single client IP plus when it was
// last seen, so idle entries can be evicted instead of growing the map
// forever under a botnet-style scan.
type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

const maxRateLimitVisitors = 10000

// IPRateLimiter throttles public, unauthenticated endpoints (enquiry,
// newsletter signup) per client IP to blunt basic abuse and scraping without
// requiring an external dependency like Redis for a single-instance
// deployment. Memory is strictly bounded by maxRateLimitVisitors to prevent
// OOM attacks via spoofed IP floods.
type IPRateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	rps      rate.Limit
	burst    int
}

func NewIPRateLimiter(rps float64, burst int) *IPRateLimiter {
	l := &IPRateLimiter{
		visitors: make(map[string]*visitor),
		rps:      rate.Limit(rps),
		burst:    burst,
	}
	go l.cleanupLoop()
	return l
}

func (l *IPRateLimiter) getLimiter(ip string) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	v, exists := l.visitors[ip]
	if !exists {
		if len(l.visitors) >= maxRateLimitVisitors {
			// Evict stale entries first to bound memory under distributed floods.
			for k, entry := range l.visitors {
				if now.Sub(entry.lastSeen) > time.Minute {
					delete(l.visitors, k)
				}
			}
			// If still at capacity, fail closed with a zero-allowance limiter
			// instead of growing unboundedly in memory.
			if len(l.visitors) >= maxRateLimitVisitors {
				return rate.NewLimiter(0, 0)
			}
		}
		limiter := rate.NewLimiter(l.rps, l.burst)
		l.visitors[ip] = &visitor{limiter: limiter, lastSeen: now}
		return limiter
	}
	v.lastSeen = now
	return v.limiter
}

func (l *IPRateLimiter) cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		l.mu.Lock()
		for ip, v := range l.visitors {
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(l.visitors, ip)
			}
		}
		l.mu.Unlock()
	}
}

func (l *IPRateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if !l.getLimiter(ip).Allow() {
			response.Error(w, r, apperror.RateLimited())
			return
		}
		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		for i, c := range fwd {
			if c == ',' {
				fwd = fwd[:i]
				break
			}
		}
		candidate := strings.TrimSpace(fwd)
		if ip := net.ParseIP(candidate); ip != nil {
			return ip.String()
		}
	}
	if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
		if ip := net.ParseIP(realIP); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
