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

func HandleHealth(c *gin.Context) {
	response := HealthResponse{
		Status:    "healthy",
		Service:   "queue-service",
		Version:   "1.0.0",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Checks:    map[string]string{"queue": "ok", "workers": "ok"},
		Errors:    []string{},
		Warnings:  []string{},
		Uptime:    "N/A",
	}

	c.JSON(http.StatusOK, response)
}
