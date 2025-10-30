package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"

	"go-vue-monolith/internal/auth"
	"go-vue-monolith/internal/config"
	"go-vue-monolith/internal/database"
	"go-vue-monolith/internal/handlers"
	"go-vue-monolith/internal/middleware"
	"go-vue-monolith/internal/models"
	"go-vue-monolith/internal/services"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Set Gin mode based on environment
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Run migrations
	if err := database.Migrate(models.GetAllModels()...); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize services
	authService := auth.NewService(&cfg.JWT)
	userService := services.NewUserService(authService)
	exampleService := services.NewExampleService()

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()
	authHandler := handlers.NewAuthHandler(userService)
	userHandler := handlers.NewUserHandler(userService)
	exampleHandler := handlers.NewExampleHandler(exampleService)

	// Setup router
	router := setupRouter(cfg, healthHandler, authHandler, userHandler, exampleHandler, authService)

	// Setup server
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on port %s", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func setupRouter(cfg *config.Config, healthHandler *handlers.HealthHandler, authHandler *handlers.AuthHandler, userHandler *handlers.UserHandler, exampleHandler *handlers.ExampleHandler, authService *auth.Service) *gin.Engine {
	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogger())
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.SetupCORS(&cfg.CORS))

	// Static file serving
	staticPath := getStaticPath(cfg.Server.StaticPath)
	router.Use(static.Serve("/", static.LocalFile(staticPath, false)))

	// API routes
	api := router.Group("/api")
	{
		// Health endpoints
		health := api.Group("/health")
		{
			health.GET("", healthHandler.Check)
			health.GET("/ready", healthHandler.Ready)
			health.GET("/live", healthHandler.Live)
		}

		// Auth endpoints (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.JWTAuth(authService))
		{
			// Profile endpoints
			protected.GET("/profile", authHandler.GetProfile)
			protected.PUT("/profile/password", authHandler.ChangePassword)

			// User endpoints
			users := protected.Group("/users")
			{
				users.GET("", middleware.RequireAdmin(), userHandler.GetUsers)
				users.GET("/:id", userHandler.GetUser)
				users.PUT("/:id", userHandler.UpdateUser)
				users.DELETE("/:id", middleware.RequireAdmin(), userHandler.DeleteUser)
			}

			// Example CRUD endpoints (template for business entities)
			examples := protected.Group("/examples")
			{
				examples.GET("", exampleHandler.GetAll)
				examples.GET("/search", exampleHandler.Search)
				examples.GET("/:id", exampleHandler.GetByID)
				examples.POST("", exampleHandler.Create)
				examples.PUT("/:id", exampleHandler.Update)
				examples.DELETE("/:id", exampleHandler.Delete)
			}
		}

		// Public example endpoints (read-only)
		publicExamples := api.Group("/public/examples")
		{
			publicExamples.GET("", exampleHandler.GetAll)
			publicExamples.GET("/:id", exampleHandler.GetByID)
		}
	}

	// Fallback to serve index.html for SPA routing
	router.NoRoute(func(c *gin.Context) {
		// Don't serve index.html for API routes
		if gin.IsDebugging() || !isAPIRoute(c.Request.URL.Path) {
			indexPath := filepath.Join(staticPath, "index.html")
			c.File(indexPath)
		} else {
			c.JSON(404, gin.H{"error": "API endpoint not found"})
		}
	})

	return router
}

// getStaticPath determines the correct path to static files
func getStaticPath(configPath string) string {
	// First try the configured path
	if _, err := os.Stat(configPath); err == nil {
		return configPath
	}

	// Check for static directory in current directory (for production binary)
	if _, err := os.Stat("static"); err == nil {
		return "static"
	}

	// Check for web/dist (Vite default)
	if _, err := os.Stat("web/dist"); err == nil {
		return "web/dist"
	}

	// Check for frontend/dist
	if _, err := os.Stat("frontend/dist"); err == nil {
		return "frontend/dist"
	}

	// Default fallback
	return configPath
}

// isAPIRoute checks if the path is an API route
func isAPIRoute(path string) bool {
	return len(path) >= 4 && path[:4] == "/api"
}