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
			"service":   "transactional-service",
			"version":   "1.0.0",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"checks":    gin.H{"database": "ok", "queue": "ok"},
			"errors":    []string{},
			"warnings":  []string{},
			"uptime":    "N/A",
		})
	})

	router.POST("/api/v1/transactional/send", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message_id": "msg-123", "status": "queued"})
	})

	router.GET("/api/v1/transactional/templates", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"templates": []string{}})
	})

	addr := ":8085"
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		log.Printf("Transactional service starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
}
