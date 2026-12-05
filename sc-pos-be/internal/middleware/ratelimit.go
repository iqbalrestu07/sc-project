package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sc-pos/backend/internal/utils"
)

type rateBucket struct {
	count   int
	resetAt time.Time
}

// RateLimit returns an IP-based fixed-window rate limiter middleware for public routes.
func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	var (
		mu      sync.Mutex
		buckets = make(map[string]*rateBucket)
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		if ip == "" {
			ip = "unknown"
		}
		now := time.Now()

		mu.Lock()
		// Opportunistically prune expired buckets when map grows
		if len(buckets) > 1000 {
			for k, b := range buckets {
				if now.After(b.resetAt) {
					delete(buckets, k)
				}
			}
		}

		b, exists := buckets[ip]
		if !exists || now.After(b.resetAt) {
			buckets[ip] = &rateBucket{
				count:   1,
				resetAt: now.Add(window),
			}
			mu.Unlock()
			c.Next()
			return
		}

		if b.count >= maxRequests {
			mu.Unlock()
			utils.ErrorResponse(c, http.StatusTooManyRequests, "terlalu banyak permintaan, silakan coba beberapa saat lagi")
			c.Abort()
			return
		}

		b.count++
		mu.Unlock()
		c.Next()
	}
}
