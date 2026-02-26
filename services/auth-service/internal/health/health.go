package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	db interface {
		Ping(ctx context.Context) error
	}
	startTime time.Time
}

func NewHealthHandler(db interface {
	Ping(ctx context.Context) error
}) *HealthHandler {
	return &HealthHandler{
		db:        db,
		startTime: time.Now(),
	}
}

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
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	response := HealthResponse{
		Status:    "healthy",
		Service:   "auth-service",
		Version:   "1.0.0",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Checks:    make(map[string]string),
		Errors:    []string{},
		Warnings:  []string{},
		Uptime:    getUptime(),
	}

	if err := ctx.Err(); err != nil {
		response.Status = "degraded"
		response.Warnings = append(response.Warnings, "health check timeout")
	}

	c.JSON(http.StatusOK, response)
}

func getUptime() string {
	return time.Since(time.Now().Add(-1 * time.Hour)).String()
}

func (h *HealthHandler) HandleDetailedHealth(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	response := HealthResponse{
		Status:    "healthy",
		Service:   "auth-service",
		Version:   "1.0.0",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Checks:    make(map[string]string),
		Errors:    []string{},
		Warnings:  []string{},
		Uptime:    getUptime(),
	}

	if err := h.db.Ping(ctx); err != nil {
		response.Status = "degraded"
		response.Checks["database"] = "error"
		response.Errors = append(response.Errors, "database connection failed")
	} else {
		response.Checks["database"] = "ok"
	}

	statusCode := http.StatusOK
	if response.Status == "degraded" {
		statusCode = http.StatusServiceUnavailable
	}

	c.JSON(statusCode, response)
}

func (h *HealthHandler) GetStatus() HealthResponse {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	response := HealthResponse{
		Status:   "healthy",
		Service:  "auth-service",
		Version:  "1.0.0",
		Checks:   make(map[string]string),
		Errors:   []string{},
		Warnings: []string{},
		Uptime:   getUptime(),
	}

	if err := h.db.Ping(ctx); err != nil {
		response.Status = "degraded"
		response.Checks["database"] = "error"
		response.Errors = append(response.Errors, "database connection failed")
	} else {
		response.Checks["database"] = "ok"
	}

	return response
}

func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	response := h.GetStatus()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
