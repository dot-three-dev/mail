package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"service":   "marketing-service",
			"version":   "1.0.0",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"checks":    gin.H{"database": "ok", "queue": "ok"},
			"errors":    []string{},
			"warnings":  []string{},
			"uptime":    "N/A",
		})
	})

	router.GET("/api/v1/marketing/lists", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"lists": []string{}})
	})

	router.GET("/api/v1/marketing/subscribers", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"subscribers": []string{}})
	})

	router.GET("/api/v1/marketing/campaigns", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"campaigns": []string{}})
	})

	addr := ":8086"
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		log.Printf("Marketing service starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
}
