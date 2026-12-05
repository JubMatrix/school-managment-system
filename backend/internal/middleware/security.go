package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// BodySizeLimit caps the maximum request body size in bytes.
func BodySizeLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}
		c.Next()
	}
}

type ipBucket struct {
	timestamps []time.Time
}

// RateLimiter applies a per-IP sliding-window limit on incoming requests.
type RateLimiter struct {
	mu          sync.Mutex
	maxRequests int
	window      time.Duration
	clients     map[string]*ipBucket
}

// NewRateLimiter creates a per-IP sliding-window RateLimiter.
func NewRateLimiter(maxRequests int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		maxRequests: maxRequests,
		window:      window,
		clients:     make(map[string]*ipBucket),
	}
}

// Middleware enforces the rate limit per client IP address.
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()
		cutoff := now.Add(-rl.window)

		rl.mu.Lock()
		bucket, exists := rl.clients[ip]
		if !exists {
			bucket = &ipBucket{}
			rl.clients[ip] = bucket
		}

		valid := bucket.timestamps[:0]
		for _, ts := range bucket.timestamps {
			if ts.After(cutoff) {
				valid = append(valid, ts)
			}
		}
		bucket.timestamps = valid

		if len(bucket.timestamps) >= rl.maxRequests {
			rl.mu.Unlock()
			utils.Error(c, http.StatusTooManyRequests, "too many login attempts, please try again later")
			c.Abort()
			return
		}

		bucket.timestamps = append(bucket.timestamps, now)
		rl.mu.Unlock()

		c.Next()
	}
}
