package handlers

import (
	"time"

	"github.com/gin-gonic/gin"

	"go-vue-monolith/internal/database"
	"go-vue-monolith/pkg/response"
)

// HealthHandler handles health check endpoints
type HealthHandler struct{}

// NewHealthHandler creates a new health handler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status      string            `json:"status"`
	Timestamp   time.Time         `json:"timestamp"`
	Service     string            `json:"service"`
	Version     string            `json:"version"`
	Environment string            `json:"environment"`
	Uptime      string            `json:"uptime"`
	Checks      map[string]string `json:"checks"`
}

var startTime = time.Now()

// Check handles the main health check
func (h *HealthHandler) Check(c *gin.Context) {
	checks := make(map[string]string)

	// Database health check
	if err := database.Health(); err != nil {
		checks["database"] = "unhealthy: " + err.Error()
		response.Custom(c, 503, HealthResponse{
			Status:      "unhealthy",
			Timestamp:   time.Now(),
			Service:     "go-vue-framework",
			Version:     "1.0.0",
			Environment: "development", // This should come from config
			Uptime:      time.Since(startTime).String(),
			Checks:      checks,
		}, "", "Service unhealthy")
		return
	}
	checks["database"] = "healthy"

	// Add more health checks here (Redis, external APIs, etc.)

	response.Success(c, HealthResponse{
		Status:      "healthy",
		Timestamp:   time.Now(),
		Service:     "go-vue-framework",
		Version:     "1.0.0",
		Environment: "development", // This should come from config
		Uptime:      time.Since(startTime).String(),
		Checks:      checks,
	}, "Service is healthy")
}

// Ready handles readiness check
func (h *HealthHandler) Ready(c *gin.Context) {
	// Check if all required services are ready
	if err := database.Health(); err != nil {
		response.Custom(c, 503, gin.H{
			"status": "not ready",
			"reason": "database not ready",
		}, "", "Service not ready")
		return
	}

	response.Success(c, gin.H{
		"status": "ready",
	}, "Service is ready")
}

// Live handles liveness check
func (h *HealthHandler) Live(c *gin.Context) {
	// Basic liveness check - if we can respond, we're alive
	response.Success(c, gin.H{
		"status": "alive",
		"uptime": time.Since(startTime).String(),
	}, "Service is alive")
}