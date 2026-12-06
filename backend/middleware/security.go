package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders adds baseline HTTP security headers to every response.
func SecurityHeaders(isProd bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		if isProd {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}

type clientWindow struct {
	count   int
	resetAt time.Time
}

// RateLimiter limits requests per client IP within a fixed time window.
func RateLimiter(maxRequests int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	clients := make(map[string]*clientWindow)
	lastCleanup := time.Now()

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		if now.Sub(lastCleanup) > window {
			for k, cw := range clients {
				if now.After(cw.resetAt) {
					delete(clients, k)
				}
			}
			lastCleanup = now
		}

		cw, exists := clients[ip]
		if !exists || now.After(cw.resetAt) {
			cw = &clientWindow{count: 1, resetAt: now.Add(window)}
			clients[ip] = cw
			mu.Unlock()
			c.Next()
			return
		}

		if cw.count >= maxRequests {
			mu.Unlock()
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Demasiadas solicitudes, intentá nuevamente en unos minutos",
			})
			c.Abort()
			return
		}

		cw.count++
		mu.Unlock()
		c.Next()
	}
}
