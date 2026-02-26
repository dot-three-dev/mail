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

	"d3-mail/services/frontend/internal/handler"
	"d3-mail/services/frontend/internal/health"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.Use(func(c *gin.Context) {
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	})

	router.GET("/health", health.HandleHealth)

	router.Static("/static", "./static")

	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title":   "D3-Mail",
			"version": "1.0.0",
		})
	})

	router.GET("/login", handler.ServeLogin)
	router.GET("/register", handler.ServeRegister)
	router.GET("/dashboard", handler.ServeDashboard)
	router.GET("/settings", handler.ServeSettings)
	router.GET("/domains", handler.ServeDomains)
	router.GET("/templates", handler.ServeTemplates)
	router.GET("/campaigns", handler.ServeCampaigns)
	router.GET("/subscribers", handler.ServeSubscribers)
	router.GET("/lists", handler.ServeLists)

	addr := ":3000"
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		log.Printf("Frontend starting on %s", addr)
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
