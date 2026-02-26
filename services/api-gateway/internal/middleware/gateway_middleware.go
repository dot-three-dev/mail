package middleware

import (
	"time"

	"d3-mail/shared/config"

	"github.com/gin-gonic/gin"
)

func CORS(corsConfig config.CORSConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !corsConfig.Enabled {
			c.Next()
			return
		}

		origin := c.GetHeader("Origin")
		if origin != "" {
			for _, allowedOrigin := range corsConfig.AllowOrigins {
				if origin == allowedOrigin || allowedOrigin == "*" {
					c.Header("Access-Control-Allow-Origin", origin)
					break
				}
			}
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-API-Key, X-CSRF-Token")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func RateLimit(rateLimitConfig config.RateLimitConfig) gin.HandlerFunc {
	type client struct {
		requests  int
		lastReset time.Time
	}
	clients := make(map[string]*client)

	return func(c *gin.Context) {
		if !rateLimitConfig.Enabled {
			c.Next()
			return
		}

		ip := c.ClientIP()
		now := time.Now()

		if _, exists := clients[ip]; !exists {
			clients[ip] = &client{requests: 0, lastReset: now}
		}

		if now.Sub(clients[ip].lastReset) > time.Minute {
			clients[ip].requests = 0
			clients[ip].lastReset = now
		}

		clients[ip].requests++

		if clients[ip].requests > rateLimitConfig.RequestsPerMin {
			c.AbortWithStatusJSON(429, gin.H{"error": "rate limit exceeded"})
			return
		}

		c.Next()
	}
}

func RequestLogger() gin.HandlerFunc {
	return gin.Logger()
}

func Recovery() gin.HandlerFunc {
	return gin.Recovery()
}
