package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"d3-mail/services/api-gateway/internal/handler"
	"d3-mail/services/api-gateway/internal/health"
	"d3-mail/services/api-gateway/internal/middleware"
	"d3-mail/services/api-gateway/internal/router"
	"d3-mail/shared/config"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Get()

	if cfg.Log.Format == "json" {
		log.SetOutput(os.Stdout)
	} else {
		log.SetOutput(os.Stdout)
	}

	router := gin.Default()

	router.Use(middleware.CORS(cfg.Security.CORS))
	router.Use(middleware.RateLimit(cfg.RateLimit))
	router.Use(middleware.RequestLogger())
	router.Use(middleware.Recovery())

	router.GET("/health", health.HandleHealth)

	proxyHandler := handler.NewProxyHandler(cfg)

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", proxyHandler.Forward("auth", "/api/v1/auth/register"))
			auth.POST("/login", proxyHandler.Forward("auth", "/api/v1/auth/login"))
			auth.POST("/refresh", proxyHandler.Forward("auth", "/api/v1/auth/refresh"))
			auth.POST("/logout", proxyHandler.Forward("auth", "/api/v1/auth/logout"))
			auth.POST("/forgot-password", proxyHandler.Forward("auth", "/api/v1/auth/forgot-password"))
			auth.POST("/reset-password", proxyHandler.Forward("auth", "/api/v1/auth/reset-password"))
			auth.POST("/verify-email", proxyHandler.Forward("auth", "/api/v1/auth/verify-email"))
		}

		authProtected := api.Group("/auth")
		authProtected.Use(middleware.Auth(cfg.Security.JWT))
		{
			authProtected.GET("/me", proxyHandler.Forward("auth", "/api/v1/auth/me"))
			authProtected.PUT("/profile", proxyHandler.Forward("auth", "/api/v1/auth/profile"))
			authProtected.POST("/change-password", proxyHandler.Forward("auth", "/api/v1/auth/change-password"))
			authProtected.POST("/enable-2fa", proxyHandler.Forward("auth", "/api/v1/auth/enable-2fa"))
			authProtected.POST("/disable-2fa", proxyHandler.Forward("auth", "/api/v1/auth/disable-2fa"))
			authProtected.GET("/api-keys", proxyHandler.Forward("auth", "/api/v1/auth/api-keys"))
			authProtected.POST("/api-keys", proxyHandler.Forward("auth", "/api/v1/auth/api-keys"))
			authProtected.DELETE("/api-keys/:id", proxyHandler.Forward("auth", "/api/v1/auth/api-keys/:id"))
		}

		domains := api.Group("/domains")
		domains.Use(middleware.Auth(cfg.Security.JWT))
		{
			domains.GET("", proxyHandler.Forward("domain", "/api/v1/domains"))
			domains.POST("", proxyHandler.Forward("domain", "/api/v1/domains"))
			domains.GET("/:id", proxyHandler.Forward("domain", "/api/v1/domains/:id"))
			domains.PUT("/:id", proxyHandler.Forward("domain", "/api/v1/domains/:id"))
			domains.DELETE("/:id", proxyHandler.Forward("domain", "/api/v1/domains/:id"))
			domains.POST("/:id/verify", proxyHandler.Forward("domain", "/api/v1/domains/:id/verify"))
			domains.GET("/:id/dkim", proxyHandler.Forward("domain", "/api/v1/domains/:id/dkim"))
			domains.POST("/:id/dkim/rotate", proxyHandler.Forward("domain", "/api/v1/domains/:id/dkim/rotate"))
		}

		transactional := api.Group("/transactional")
		transactional.Use(middleware.Auth(cfg.Security.JWT))
		{
			transactional.POST("/send", proxyHandler.Forward("transactional", "/api/v1/transactional/send"))
			transactional.POST("/send-template", proxyHandler.Forward("transactional", "/api/v1/transactional/send-template"))
			transactional.GET("/templates", proxyHandler.Forward("transactional", "/api/v1/transactional/templates"))
			transactional.POST("/templates", proxyHandler.Forward("transactional", "/api/v1/transactional/templates"))
			transactional.GET("/templates/:id", proxyHandler.Forward("transactional", "/api/v1/transactional/templates/:id"))
			transactional.PUT("/templates/:id", proxyHandler.Forward("transactional", "/api/v1/transactional/templates/:id"))
			transactional.DELETE("/templates/:id", proxyHandler.Forward("transactional", "/api/v1/transactional/templates/:id"))
			transactional.GET("/events", proxyHandler.Forward("transactional", "/api/v1/transactional/events"))
		}

		marketing := api.Group("/marketing")
		marketing.Use(middleware.Auth(cfg.Security.JWT))
		{
			marketing.GET("/lists", proxyHandler.Forward("marketing", "/api/v1/marketing/lists"))
			marketing.POST("/lists", proxyHandler.Forward("marketing", "/api/v1/marketing/lists"))
			marketing.GET("/lists/:id", proxyHandler.Forward("marketing", "/api/v1/marketing/lists/:id"))
			marketing.PUT("/lists/:id", proxyHandler.Forward("marketing", "/api/v1/marketing/lists/:id"))
			marketing.DELETE("/lists/:id", proxyHandler.Forward("marketing", "/api/v1/marketing/lists/:id"))

			marketing.GET("/subscribers", proxyHandler.Forward("marketing", "/api/v1/marketing/subscribers"))
			marketing.POST("/subscribers", proxyHandler.Forward("marketing", "/api/v1/marketing/subscribers"))
			marketing.GET("/subscribers/:id", proxyHandler.Forward("marketing", "/api/v1/marketing/subscribers/:id"))
			marketing.PUT("/subscribers/:id", proxyHandler.Forward("marketing", "/api/v1/marketing/subscribers/:id"))
			marketing.DELETE("/subscribers/:id", proxyHandler.Forward("marketing", "/api/v1/marketing/subscribers/:id"))
			marketing.POST("/subscribers/import", proxyHandler.Forward("marketing", "/api/v1/marketing/subscribers/import"))

			marketing.GET("/campaigns", proxyHandler.Forward("marketing", "/api/v1/marketing/campaigns"))
			marketing.POST("/campaigns", proxyHandler.Forward("marketing", "/api/v1/marketing/campaigns"))
			marketing.GET("/campaigns/:id", proxyHandler.Forward("marketing", "/api/v1/marketing/campaigns/:id"))
			marketing.PUT("/campaigns/:id", proxyHandler.Forward("marketing", "/api/v1/marketing/campaigns/:id"))
			marketing.DELETE("/campaigns/:id", proxyHandler.Forward("marketing", "/api/v1/marketing/campaigns/:id"))
			marketing.POST("/campaigns/:id/send", proxyHandler.Forward("marketing", "/api/v1/marketing/campaigns/:id/send"))
			marketing.POST("/campaigns/:id/pause", proxyHandler.Forward("marketing", "/api/v1/marketing/campaigns/:id/pause"))
			marketing.POST("/campaigns/:id/resume", proxyHandler.Forward("marketing", "/api/v1/marketing/campaigns/:id/resume"))

			marketing.GET("/campaigns/:id/stats", proxyHandler.Forward("marketing", "/api/v1/marketing/campaigns/:id/stats"))
		}

		queue := api.Group("/queue")
		queue.Use(middleware.Auth(cfg.Security.JWT))
		{
			queue.GET("/jobs", proxyHandler.Forward("queue", "/api/v1/queue/jobs"))
			queue.GET("/jobs/:id", proxyHandler.Forward("queue", "/api/v1/queue/jobs/:id"))
			queue.POST("/jobs/:id/retry", proxyHandler.Forward("queue", "/api/v1/queue/jobs/:id/retry"))
			queue.DELETE("/jobs/:id", proxyHandler.Forward("queue", "/api/v1/queue/jobs/:id"))
		}

		smtp := api.Group("/smtp")
		smtp.Use(middleware.Auth(cfg.Security.JWT))
		{
			smtp.GET("/providers", proxyHandler.Forward("smtp", "/api/v1/smtp/providers"))
			smtp.POST("/providers", proxyHandler.Forward("smtp", "/api/v1/smtp/providers"))
			smtp.GET("/providers/:id", proxyHandler.Forward("smtp", "/api/v1/smtp/providers/:id"))
			smtp.PUT("/providers/:id", proxyHandler.Forward("smtp", "/api/v1/smtp/providers/:id"))
			smtp.DELETE("/providers/:id", proxyHandler.Forward("smtp", "/api/v1/smtp/providers/:id"))
			smtp.POST("/providers/:id/test", proxyHandler.Forward("smtp", "/api/v1/smtp/providers/:id/test"))
		}
	}

	api.GET("/features", func(c *gin.Context) {
		flags := config.GetFeatureFlags()
		c.JSON(http.StatusOK, flags.GetAll())
	})

	api.GET("/themes", func(c *gin.Context) {
		themes := config.GetThemeVariables()
		c.JSON(http.StatusOK, themes.GetAll())
	})

	addr := fmt.Sprintf("%s:%d", cfg.Service.Host, cfg.Service.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		log.Printf("API Gateway starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
