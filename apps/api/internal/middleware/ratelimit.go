package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/cinetix/api/internal/pkg"
	"github.com/gin-gonic/gin"
)

type rateEntry struct {
	count     int
	windowEnd time.Time
}

type RateLimiter struct {
	mu      sync.Mutex
	entries map[string]*rateEntry
	limit   int
	window  time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		entries: make(map[string]*rateEntry),
		limit:   limit,
		window:  window,
	}
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			rl.cleanup()
		}
	}()
	return rl
}

func (rl *RateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	for k, v := range rl.entries {
		if now.After(v.windowEnd) {
			delete(rl.entries, k)
		}
	}
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP() + ":" + c.FullPath()
		now := time.Now()

		rl.mu.Lock()
		entry, exists := rl.entries[key]
		if !exists || now.After(entry.windowEnd) {
			entry = &rateEntry{
				count:     0,
				windowEnd: now.Add(rl.window),
			}
			rl.entries[key] = entry
		}
		entry.count++
		count := entry.count
		rl.mu.Unlock()

		if count > rl.limit {
			pkg.RespondError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak permintaan. Silakan coba beberapa saat lagi.")
			return
		}

		c.Next()
	}
}
