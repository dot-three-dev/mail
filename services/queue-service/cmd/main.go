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

	"d3-mail/services/queue-service/internal/health"
	"d3-mail/services/queue-service/internal/worker"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/health", health.HandleHealth)

	queue := worker.NewQueue(1000)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	queue.Start(ctx, 5)

	router.POST("/api/v1/queue/jobs", func(c *gin.Context) {
		var req struct {
			Type    string `json:"type"`
			Payload string `json:"payload"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		job, err := queue.Enqueue(ctx, req.Type, req.Payload)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, job)
	})

	router.GET("/api/v1/queue/jobs", func(c *gin.Context) {
		jobs := queue.List()
		c.JSON(http.StatusOK, jobs)
	})

	router.GET("/api/v1/queue/jobs/:id", func(c *gin.Context) {
		id := c.Param("id")
		job := queue.Get(id)
		if job == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
			return
		}
		c.JSON(http.StatusOK, job)
	})

	addr := ":8083"
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		log.Printf("Queue service starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	cancel()
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	if err := srv.Shutdown(ctx2); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
