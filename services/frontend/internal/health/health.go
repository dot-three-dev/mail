package health

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthResponse struct {
	Status    string            `json:"status"`
	Service   string            `json:"service"`
	Version   string            `json:"version"`
	Timestamp string            `json:"timestamp"`
	Checks    map[string]string `json:"checks"`
	Errors    []string          `json:"errors"`
	Warnings  []string          `json:"warnings"`
	Uptime    string            `json:"uptime"`
}

var startTime = time.Now()

func HandleHealth(c *gin.Context) {
	response := HealthResponse{
		Status:    "healthy",
		Service:   "frontend",
		Version:   "1.0.0",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Checks:    map[string]string{"static_assets": "ok"},
		Errors:    []string{},
		Warnings:  []string{},
		Uptime:    time.Since(startTime).String(),
	}

	c.JSON(http.StatusOK, response)
}
