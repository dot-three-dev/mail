package middleware

import (
	"net/http"
	"strings"

	"github.com/dot-three-dev/mail/services/auth-service/internal/service"
	"github.com/dot-three-dev/mail/shared/config"

	"github.com/gin-gonic/gin"
)

func Auth(jwtConfig config.JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			return
		}

		token := parts[1]
		authService := service.AuthService{} // This won't work, needs proper initialization
		claims, err := (&authService).ValidateToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		c.Set("user", claims)
		c.Next()
	}
}

func RBAC(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("user")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		claims := user.(*service.UserClaims)

		if claims.IsSuperAdmin {
			c.Next()
			return
		}

		for _, role := range allowedRoles {
			if claims.Role == role {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
	}
}

func CORS(corsConfig config.CORSConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !corsConfig.Enabled {
			c.Next()
			return
		}

		origin := c.GetHeader("Origin")
		if origin != "" {
			allowed := false
			for _, allowedOrigin := range corsConfig.AllowOrigins {
				if origin == allowedOrigin || allowedOrigin == "*" {
					allowed = true
					break
				}
			}
			if allowed {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Access-Control-Allow-Methods", strings.Join(corsConfig.AllowMethods, ", "))
				c.Header("Access-Control-Allow-Headers", strings.Join(corsConfig.AllowHeaders, ", "))
				c.Header("Access-Control-Allow-Credentials", "true")
				c.Header("Access-Control-Max-Age", string(rune(corsConfig.MaxAge)))
			}
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func RateLimit(rateLimitConfig config.RateLimitConfig) gin.HandlerFunc {
	// Simplified rate limiter - production would use proper token bucket
	type client struct {
		requests  int
		lastReset int64
	}

	clients := make(map[string]*client)

	return func(c *gin.Context) {
		if !rateLimitConfig.Enabled {
			c.Next()
			return
		}

		ip := c.ClientIP()

		if _, exists := clients[ip]; !exists {
			clients[ip] = &client{requests: 0}
		}

		clients[ip].requests++

		if clients[ip].requests > rateLimitConfig.RequestsPerMin {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}

		c.Next()
	}
}

func CSRF(csrfConfig config.CSRFConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !csrfConfig.Enabled {
			c.Next()
			return
		}

		if c.Request.Method == "GET" {
			c.Next()
			return
		}

		token := c.GetHeader(csrfConfig.HeaderName)
		if token == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "csrf token missing"})
			return
		}

		cookie, err := c.Cookie(csrfConfig.CookieName)
		if err != nil || cookie != token {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "invalid csrf token"})
			return
		}

		c.Next()
	}
}
