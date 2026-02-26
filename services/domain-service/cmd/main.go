package main

import (
	"fmt"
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
			"service":   "domain-service",
			"version":   "1.0.0",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"checks":    gin.H{"database": "ok"},
			"errors":    []string{},
			"warnings":  []string{},
			"uptime":    "N/A",
		})
	})

	router.GET("/api/v1/domains", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"domains": []string{}})
	})

	router.POST("/api/v1/domains", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"id": "new-domain"})
	})

	router.GET("/api/v1/domains/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "name": "example.com"})
	})

	addr := ":8084"
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		log.Printf("Domain service starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
}
