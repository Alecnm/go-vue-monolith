package main

// Template for docker-compose.yml
const dockerComposeTemplate = `version: '3.8'

services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - GO_ENV=development{{if eq .DatabaseType "postgres"}}
      - DB_TYPE=postgres
      - DB_HOST=db
      - DB_PORT=5432
      - DB_NAME={{.ProjectName}}
      - DB_USER=postgres
      - DB_PASSWORD=password{{else if eq .DatabaseType "mysql"}}
      - DB_TYPE=mysql
      - DB_HOST=db
      - DB_PORT=3306
      - DB_NAME={{.ProjectName}}
      - DB_USER=root
      - DB_PASSWORD=password{{else}}
      - DB_TYPE=sqlite
      - DB_PATH=/app/data/{{.ProjectName}}.db{{end}}
      - JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
    volumes:{{if eq .DatabaseType "sqlite"}}
      - ./data:/app/data{{end}}
      - ./web/dist:/app/web/dist
    depends_on:{{if ne .DatabaseType "sqlite"}}
      - db{{end}}
      - frontend

  frontend:
    build:
      context: ./web
      dockerfile: Dockerfile
    ports:
      - "5173:5173"
    volumes:
      - ./web:/app
      - /app/node_modules
    command: npm run dev

{{if eq .DatabaseType "postgres"}}  db:
    image: postgres:15
    environment:
      - POSTGRES_DB={{.ProjectName}}
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=password
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

volumes:
  postgres_data:{{else if eq .DatabaseType "mysql"}}  db:
    image: mysql:8.0
    environment:
      - MYSQL_DATABASE={{.ProjectName}}
      - MYSQL_ROOT_PASSWORD=password
    ports:
      - "3306:3306"
    volumes:
      - mysql_data:/var/lib/mysql

volumes:
  mysql_data:{{end}}
`

// Template for Dockerfile
const dockerfileTemplate = `FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o main ./cmd/server/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/main .
COPY --from=builder /app/web/dist ./web/dist

# Expose port
EXPOSE 8080

# Run the application
CMD ["./main"]
`

// Template for main.go
const mainTemplate = `package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"{{.ModuleName}}/internal/config"
	"{{.ModuleName}}/internal/database"{{if .IncludeAuth}}
	"{{.ModuleName}}/internal/auth"
	"{{.ModuleName}}/internal/handlers"{{end}}
	"{{.ModuleName}}/internal/middleware"{{if .IncludeExamples}}
	"{{.ModuleName}}/internal/services"{{end}}

	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Initialize database
	dbManager := database.NewDatabaseManager(cfg)
	if err := dbManager.Connect(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := dbManager.AutoMigrate(); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	db := dbManager.GetDB()

	// Set Gin mode
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize router
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware())

	// Serve static files
	router.Use(static.Serve("/", static.LocalFile("./web/dist", false)))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"service":   "{{.ProjectName}}",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	// API routes
	api := router.Group("/api")
	{
{{if .IncludeAuth}}		// Authentication setup
		authService := auth.NewService(&cfg.JWT)
		authHandler := handlers.NewAuthHandler(db, authService)
		authMiddleware := middleware.NewAuthMiddleware(authService)

		// Auth routes
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/refresh", authHandler.RefreshToken)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(authMiddleware.RequireAuth())
		{
{{if .IncludeExamples}}			// Example routes
			exampleService := services.NewExampleService(db)
			exampleHandler := handlers.NewExampleHandler(exampleService)
			
			examples := protected.Group("/examples")
			{
				examples.POST("", exampleHandler.Create)
				examples.GET("", exampleHandler.GetAll)
				examples.GET("/:id", exampleHandler.GetByID)
				examples.PUT("/:id", exampleHandler.Update)
				examples.DELETE("/:id", exampleHandler.Delete)
			}{{end}}
		}{{else}}{{if .IncludeExamples}}		// Example routes (without auth)
		exampleService := services.NewExampleService(db)
		exampleHandler := handlers.NewExampleHandler(exampleService)
		
		examples := api.Group("/examples")
		{
			examples.POST("", exampleHandler.Create)
			examples.GET("", exampleHandler.GetAll)
			examples.GET("/:id", exampleHandler.GetByID)
			examples.PUT("/:id", exampleHandler.Update)
			examples.DELETE("/:id", exampleHandler.Delete)
		}{{end}}{{end}}
	}

	// Catch-all route for SPA
	router.NoRoute(func(c *gin.Context) {
		c.File("./web/dist/index.html")
	})

	// Server configuration
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on %s:%s", cfg.Server.Host, cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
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

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}
`

// Template for config.go
const configTemplate = `package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// Config holds all configuration for our application
type Config struct {
	Server      ServerConfig      ` + "`mapstructure:\"server\"`" + `
	Database    DatabaseConfig    ` + "`mapstructure:\"database\"`" + `
	JWT         JWTConfig         ` + "`mapstructure:\"jwt\"`" + `
	CORS        CORSConfig        ` + "`mapstructure:\"cors\"`" + `
	Environment string            ` + "`mapstructure:\"environment\"`" + `
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Host string ` + "`mapstructure:\"host\"`" + `
	Port string ` + "`mapstructure:\"port\"`" + `
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Type     string ` + "`mapstructure:\"type\"`" + `
	Host     string ` + "`mapstructure:\"host\"`" + `
	Port     string ` + "`mapstructure:\"port\"`" + `
	Name     string ` + "`mapstructure:\"name\"`" + `
	User     string ` + "`mapstructure:\"user\"`" + `
	Password string ` + "`mapstructure:\"password\"`" + `
	SSLMode  string ` + "`mapstructure:\"ssl_mode\"`" + `
	Path     string ` + "`mapstructure:\"path\"`" + ` // For SQLite
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret         string ` + "`mapstructure:\"secret\"`" + `
	ExpirationTime int    ` + "`mapstructure:\"expiration_time\"`" + ` // in seconds
	RefreshTime    int    ` + "`mapstructure:\"refresh_time\"`" + `    // in seconds
}

// CORSConfig holds CORS configuration
type CORSConfig struct {
	AllowedOrigins []string ` + "`mapstructure:\"allowed_origins\"`" + `
	AllowedMethods []string ` + "`mapstructure:\"allowed_methods\"`" + `
	AllowedHeaders []string ` + "`mapstructure:\"allowed_headers\"`" + `
}

// LoadConfig reads configuration from environment variables and config files
func LoadConfig() (*Config, error) {
	viper.SetDefault("server.host", "localhost")
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("database.type", "{{.DatabaseType}}")
	viper.SetDefault("database.ssl_mode", "disable")
	viper.SetDefault("jwt.expiration_time", 3600)
	viper.SetDefault("jwt.refresh_time", 86400)
	viper.SetDefault("cors.allowed_origins", []string{"http://localhost:3000", "http://localhost:5173"})
	viper.SetDefault("cors.allowed_methods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	viper.SetDefault("cors.allowed_headers", []string{"Content-Type", "Authorization"})
	viper.SetDefault("environment", "development")

	// Environment variable bindings
	viper.BindEnv("environment", "GO_ENV")
	viper.BindEnv("server.host", "SERVER_HOST")
	viper.BindEnv("server.port", "SERVER_PORT")
	viper.BindEnv("database.type", "DB_TYPE")
	viper.BindEnv("database.host", "DB_HOST")
	viper.BindEnv("database.port", "DB_PORT")
	viper.BindEnv("database.name", "DB_NAME")
	viper.BindEnv("database.user", "DB_USER")
	viper.BindEnv("database.password", "DB_PASSWORD")
	viper.BindEnv("database.ssl_mode", "DB_SSL_MODE")
	viper.BindEnv("database.path", "DB_PATH")
	viper.BindEnv("jwt.secret", "JWT_SECRET")
	viper.BindEnv("jwt.expiration_time", "JWT_EXPIRATION_TIME")
	viper.BindEnv("jwt.refresh_time", "JWT_REFRESH_TIME")
	viper.BindEnv("cors.allowed_origins", "CORS_ALLOWED_ORIGINS")
	viper.BindEnv("cors.allowed_methods", "CORS_ALLOWED_METHODS")
	viper.BindEnv("cors.allowed_headers", "CORS_ALLOWED_HEADERS")

	// Read from .env file if it exists
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.ReadInConfig() // ignore error

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// GetDSN returns the database connection string
func (c *DatabaseConfig) GetDSN() string {
	switch c.Type {
	case "postgres":
		return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode)
	case "mysql":
		return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			c.User, c.Password, c.Host, c.Port, c.Name)
	case "sqlite":
		if c.Path == "" {
			return "{{.ProjectName}}.db"
		}
		return c.Path
	default:
		return ""
	}
}
`