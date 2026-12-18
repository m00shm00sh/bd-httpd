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
	defaultRateLimitMaxEntries  = 100000
)

type rateLimitDecision struct {
	allowed           bool
	retryAfterSeconds int64
}

type clientBucket struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type tokenBucketRateLimiter struct {
	mu            sync.Mutex
	maxRequests   int
	refillRate    rate.Limit
	clients       map[string]*clientBucket
	maxEntries    int
	idleTTL       time.Duration
	sweepInterval time.Duration
	lastSweep     time.Time
	now           func() time.Time
}

func newTokenBucketRateLimiter(maxRequests int, window time.Duration) *tokenBucketRateLimiter {
	if maxRequests <= 0 {
		panic("rate limit max requests must be positive")
	}
	if window <= 0 {
		panic("rate limit window must be positive")
	}
	return newTokenBucketRateLimiterWithOptions(
		maxRequests, window, defaultRateLimitMaxEntries, 2*window, window, time.Now,
	)
}

func newTokenBucketRateLimiterWithOptions(
	maxRequests int,
	window time.Duration,
	maxEntries int,
	idleTTL time.Duration,
	sweepInterval time.Duration,
	now func() time.Time,
) *tokenBucketRateLimiter {
	if maxRequests <= 0 {
		panic("rate limit max requests must be positive")
	}
	if window <= 0 {
		panic("rate limit window must be positive")
	}
	if maxEntries <= 0 {
		panic("rate limit max entries must be positive")
	}
	if idleTTL <= 0 || sweepInterval <= 0 {
		panic("rate limit expiry intervals must be positive")
	}
	return &tokenBucketRateLimiter{
		maxRequests:   maxRequests,
		refillRate:    rate.Limit(float64(maxRequests) / window.Seconds()),
		clients:       make(map[string]*clientBucket),
		maxEntries:    maxEntries,
		idleTTL:       idleTTL,
		sweepInterval: sweepInterval,
		lastSweep:     now(),
		now:           now,
	}
}

func (l *tokenBucketRateLimiter) allow(key string) rateLimitDecision {
	now := l.now()
	l.mu.Lock()
	if now.Sub(l.lastSweep) >= l.sweepInterval {
		l.pruneLocked(now)
	}
	entry, ok := l.clients[key]
	if !ok {
		if len(l.clients) >= l.maxEntries {
			l.evictOldestLocked()
		}
		entry = &clientBucket{
			limiter:  rate.NewLimiter(l.refillRate, l.maxRequests),
			lastSeen: now,
		}
		l.clients[key] = entry
	} else {
		entry.lastSeen = now
	}
	limiter := entry.limiter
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

func (l *tokenBucketRateLimiter) pruneLocked(now time.Time) {
	for key, entry := range l.clients {
		if now.Sub(entry.lastSeen) > l.idleTTL {
			delete(l.clients, key)
		}
	}
	l.lastSweep = now
}

func (l *tokenBucketRateLimiter) evictOldestLocked() {
	var oldestKey string
	var oldest time.Time
	first := true
	for key, entry := range l.clients {
		if first || entry.lastSeen.Before(oldest) {
			oldestKey = key
			oldest = entry.lastSeen
			first = false
		}
	}
	if !first {
		delete(l.clients, oldestKey)
	}
}

func (l *tokenBucketRateLimiter) reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.clients = make(map[string]*clientBucket)
	l.lastSweep = l.now()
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
