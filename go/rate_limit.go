package main

import (
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	defaultRateLimitMaxRequests = 100
	defaultRateLimitWindowSecs  = 60
)

type rateLimitDecision struct {
	allowed           bool
	retryAfterSeconds int64
}

type tokenBucketRateLimiter struct {
	mu          sync.Mutex
	maxRequests int
	refillRate  rate.Limit
	clients     map[string]*rate.Limiter
}

func newTokenBucketRateLimiter(maxRequests int, window time.Duration) *tokenBucketRateLimiter {
	if maxRequests <= 0 {
		panic("rate limit max requests must be positive")
	}
	if window <= 0 {
		panic("rate limit window must be positive")
	}
	return &tokenBucketRateLimiter{
		maxRequests: maxRequests,
		refillRate:  rate.Limit(float64(maxRequests) / window.Seconds()),
		clients:     make(map[string]*rate.Limiter),
	}
}

func (l *tokenBucketRateLimiter) allow(key string) rateLimitDecision {
	l.mu.Lock()
	limiter, ok := l.clients[key]
	if !ok {
		limiter = rate.NewLimiter(l.refillRate, l.maxRequests)
		l.clients[key] = limiter
	}
	l.mu.Unlock()

	reservation := limiter.Reserve()
	delay := reservation.Delay()
	if delay <= 0 {
		return rateLimitDecision{allowed: true}
	}
	reservation.Cancel()
	retryAfter := int64(math.Ceil(delay.Seconds()))
	if retryAfter < 1 {
		retryAfter = 1
	}
	return rateLimitDecision{allowed: false, retryAfterSeconds: retryAfter}
}

func (l *tokenBucketRateLimiter) reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.clients = make(map[string]*rate.Limiter)
}

func (ac *apiConf) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			decision := ac.rateLimiter.allow(clientIP(r.RemoteAddr))
			if !decision.allowed {
				w.Header().Set("Retry-After", strconv.FormatInt(decision.retryAfterSeconds, 10))
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte("Too many requests"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func clientIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil && host != "" {
		return host
	}
	return remoteAddr
}

func envPositiveInt(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
