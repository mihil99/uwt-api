// Package middleware provides HTTP middleware functions for request processing.
package middleware

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateLimitEntry struct {
	count       int
	windowStart time.Time
}

type fixedWindowRateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	nowFn  func() time.Time
	store  map[string]rateLimitEntry
}

// NewRateLimitMiddleware returns a fixed-window rate limiting middleware.
func NewRateLimitMiddleware(limit int, window time.Duration) gin.HandlerFunc {
	limiter := newFixedWindowRateLimiter(limit, window, time.Now)
	return limiter.middleware()
}

func newFixedWindowRateLimiter(limit int, window time.Duration, nowFn func() time.Time) *fixedWindowRateLimiter {
	if limit < 1 {
		limit = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &fixedWindowRateLimiter{
		limit:  limit,
		window: window,
		nowFn:  nowFn,
		store:  make(map[string]rateLimitEntry),
	}
}

func (l *fixedWindowRateLimiter) middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := clientIP(c.Request) + "|" + c.Request.URL.Path
		allowed, retryAfter := l.allow(key)
		if !allowed {
			c.Header("Retry-After", retryAfter)
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Too many requests, please try again later",
			})
			return
		}
		c.Next()
	}
}

func (l *fixedWindowRateLimiter) allow(key string) (bool, string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.nowFn()
	entry, exists := l.store[key]
	if !exists || now.Sub(entry.windowStart) >= l.window {
		l.store[key] = rateLimitEntry{
			count:       1,
			windowStart: now,
		}
		return true, "0"
	}

	if entry.count >= l.limit {
		retryIn := l.window - now.Sub(entry.windowStart)
		retrySecs := int(math.Ceil(retryIn.Seconds()))
		if retrySecs < 1 {
			retrySecs = 1
		}
		return false, strconv.Itoa(retrySecs)
	}

	entry.count++
	l.store[key] = entry
	return true, "0"
}

func clientIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}
