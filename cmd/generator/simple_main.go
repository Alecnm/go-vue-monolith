package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

const version = "1.0.0"

// ProjectConfig holds the configuration for a new project
type ProjectConfig struct {
	ProjectName     string
	ModuleName      string
	DatabaseType    string
	IncludeAuth     bool
	IncludeExamples bool
	OutputDir       string
	Description     string
	Author          string
}

var rootCmd = &cobra.Command{
	Use:     "go-vue-generator",
	Short:   "Generate new projects using the Go-Vue framework",
	Long:    `A CLI tool to create new full-stack applications using the Go-Vue framework template.`,
	Version: version,
}

var generateCmd = &cobra.Command{
	Use:   "generate [project-name]",
	Short: "Generate a new project",
	Long:  `Generate a new Go-Vue framework project with customizable options.`,
	Args:  cobra.MaximumNArgs(1),
	Run:   generateProject,
}

var (
	outputDir       string
	databaseType    string
	moduleName      string
	includeAuth     bool
	includeExamples bool
	interactive     bool
	description     string
	author          string
)

func init() {
	generateCmd.Flags().StringVarP(&outputDir, "output", "o", ".", "Output directory for the new project")
	generateCmd.Flags().StringVarP(&databaseType, "database", "d", "sqlite", "Database type (sqlite, postgres, mysql)")
	generateCmd.Flags().StringVarP(&moduleName, "module", "m", "", "Go module name (e.g., github.com/user/project)")
	generateCmd.Flags().BoolVarP(&includeAuth, "auth", "a", true, "Include authentication system")
	generateCmd.Flags().BoolVarP(&includeExamples, "examples", "e", true, "Include example entities and handlers")
	generateCmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "Interactive mode")
	generateCmd.Flags().StringVar(&description, "description", "", "Project description")
	generateCmd.Flags().StringVar(&author, "author", "", "Project author")

	rootCmd.AddCommand(generateCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func generateProject(cmd *cobra.Command, args []string) {
	var projectName string
	if len(args) > 0 {
		projectName = args[0]
	}

	config := &ProjectConfig{
		ProjectName:     projectName,
		ModuleName:      moduleName,
		DatabaseType:    databaseType,
		IncludeAuth:     includeAuth,
		IncludeExamples: includeExamples,
		OutputDir:       outputDir,
		Description:     description,
		Author:          author,
	}

	if interactive || projectName == "" {
		err := runInteractiveMode(config)
		if err != nil {
			log.Fatalf("Error in interactive mode: %v", err)
		}
	}

	// Validate configuration
	if err := validateConfig(config); err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	// Generate project
	if err := generateProjectStructure(config); err != nil {
		log.Fatalf("Error generating project: %v", err)
	}

	fmt.Printf("✅ Successfully generated project '%s' in %s\n", config.ProjectName, filepath.Join(config.OutputDir, config.ProjectName))
	fmt.Println("\nNext steps:")
	fmt.Printf("  cd %s\n", filepath.Join(config.OutputDir, config.ProjectName))
	fmt.Println("  go mod tidy")
	fmt.Println("  go run ./cmd/server/main.go")
}

func runInteractiveMode(config *ProjectConfig) error {
	reader := bufio.NewReader(os.Stdin)

	// Project name
	if config.ProjectName == "" {
		fmt.Print("Enter project name: ")
		projectName, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		config.ProjectName = strings.TrimSpace(projectName)
	}

	// Module name
	if config.ModuleName == "" {
		fmt.Printf("Enter Go module name (e.g., github.com/user/%s): ", config.ProjectName)
		moduleName, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		moduleName = strings.TrimSpace(moduleName)
		if moduleName == "" {
			config.ModuleName = config.ProjectName
		} else {
			config.ModuleName = moduleName
		}
	}

	return nil
}

func validateConfig(config *ProjectConfig) error {
	if config.ProjectName == "" {
		return fmt.Errorf("project name is required")
	}

	if config.ModuleName == "" {
		config.ModuleName = config.ProjectName
	}

	validDBTypes := map[string]bool{
		"sqlite":   true,
		"postgres": true,
		"mysql":    true,
	}

	if !validDBTypes[config.DatabaseType] {
		return fmt.Errorf("invalid database type: %s (must be sqlite, postgres, or mysql)", config.DatabaseType)
	}

	return nil
}

func generateProjectStructure(config *ProjectConfig) error {
	projectPath := filepath.Join(config.OutputDir, config.ProjectName)

	// Create directory structure
	dirs := []string{
		"cmd/server",
		"internal/config",
		"internal/database",
		"internal/models",
		"internal/response",
		"internal/middleware",
		"web/src/components",
		"scripts",
		"bin",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(projectPath, dir), 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Generate basic files
	files := []struct {
		Path     string
		Template string
	}{
		{"go.mod", goModTemplate},
		{"README.md", readmeTemplate},
		{"cmd/server/main.go", mainGoTemplate},
		{"internal/config/config.go", configGoTemplate},
		{"internal/database/database.go", databaseGoTemplate},
		{"internal/models/models.go", modelsGoTemplate},
		{"internal/response/response.go", responseGoTemplate},
		{"internal/middleware/cors.go", corsMiddlewareTemplate},
		{"web/package.json", packageJSONTemplate},
		{"web/src/main.js", mainJSTemplate},
		{"web/src/App.vue", appVueTemplate},
	}

	// Generate each file
	for _, file := range files {
		if err := generateFile(filepath.Join(projectPath, file.Path), file.Template, config); err != nil {
			return fmt.Errorf("failed to generate file %s: %w", file.Path, err)
		}
	}

	return nil
}

func generateFile(filePath, templateStr string, config *ProjectConfig) error {
	tmpl, err := template.New("file").Parse(templateStr)
	if err != nil {
		return err
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	return tmpl.Execute(file, config)
}

// Basic templates
const goModTemplate = `module {{.ModuleName}}

go 1.21

require (
	github.com/gin-contrib/cors v1.7.6
	github.com/gin-contrib/static v1.1.5
	github.com/gin-gonic/gin v1.10.1
	github.com/spf13/viper v1.17.0
	gorm.io/driver/sqlite v1.5.4
	gorm.io/gorm v1.25.5
)
`

const readmeTemplate = `# {{.ProjectName}}

{{if .Description}}{{.Description}}{{else}}A full-stack application built with Go and Vue.js using the Go-Vue framework.{{end}}

## Quick Start

1. Install dependencies:
   ` + "```bash" + `
   go mod tidy
   cd web && npm install
   ` + "```" + `

2. Run the application:
   ` + "```bash" + `
   go run ./cmd/server/main.go
   ` + "```" + `

Visit http://localhost:8080 to see your application!
`

const mainGoTemplate = `package main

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
	"{{.ModuleName}}/internal/database"
	"{{.ModuleName}}/internal/middleware"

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
		// Add your routes here
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "pong"})
		})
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

const configGoTemplate = `package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   ` + "`mapstructure:\"server\"`" + `
	Database DatabaseConfig ` + "`mapstructure:\"database\"`" + `
}

type ServerConfig struct {
	Host string ` + "`mapstructure:\"host\"`" + `
	Port string ` + "`mapstructure:\"port\"`" + `
}

type DatabaseConfig struct {
	Type string ` + "`mapstructure:\"type\"`" + `
	Path string ` + "`mapstructure:\"path\"`" + `
}

func LoadConfig() (*Config, error) {
	viper.SetDefault("server.host", "localhost")
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("database.type", "{{.DatabaseType}}")
	viper.SetDefault("database.path", "{{.ProjectName}}.db")

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *DatabaseConfig) GetDSN() string {
	if c.Type == "sqlite" {
		return c.Path
	}
	return ""
}
`

const databaseGoTemplate = `package database

import (
	"{{.ModuleName}}/internal/config"
	"{{.ModuleName}}/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Manager struct {
	config *config.Config
	db     *gorm.DB
}

func NewDatabaseManager(cfg *config.Config) *Manager {
	return &Manager{
		config: cfg,
	}
}

func (m *Manager) Connect() error {
	dsn := m.config.Database.GetDSN()
	
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	m.db = db
	return nil
}

func (m *Manager) AutoMigrate() error {
	return m.db.AutoMigrate(models.GetAllModels()...)
}

func (m *Manager) GetDB() *gorm.DB {
	return m.db
}
`

const modelsGoTemplate = `package models

import (
	"time"

	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uint           ` + "`json:\"id\" gorm:\"primarykey\"`" + `
	CreatedAt time.Time      ` + "`json:\"created_at\"`" + `
	UpdatedAt time.Time      ` + "`json:\"updated_at\"`" + `
	DeletedAt gorm.DeletedAt ` + "`json:\"-\" gorm:\"index\"`" + `
}

type Example struct {
	BaseModel
	Title       string ` + "`json:\"title\" gorm:\"not null\"`" + `
	Description string ` + "`json:\"description\"`" + `
}

func GetAllModels() []interface{} {
	return []interface{}{
		&Example{},
	}
}
`

const responseGoTemplate = `package response

import (
	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Success bool        ` + "`json:\"success\"`" + `
	Message string      ` + "`json:\"message,omitempty\"`" + `
	Data    interface{} ` + "`json:\"data,omitempty\"`" + `
	Error   string      ` + "`json:\"error,omitempty\"`" + `
}

func Success(c *gin.Context, statusCode int, data interface{}, message string) {
	c.JSON(statusCode, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Error:   message,
	})
}
`

const corsMiddlewareTemplate = `package middleware

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{
		"http://localhost:3000",
		"http://localhost:5173",
		"http://localhost:8080",
	}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{
		"Origin",
		"Content-Type",
		"Accept",
		"Authorization",
		"X-Requested-With",
	}
	config.AllowCredentials = true

	return cors.New(config)
}
`

const packageJSONTemplate = `{
  "name": "{{.ProjectName}}-frontend",
  "version": "1.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "vite build",
    "preview": "vite preview"
  },
  "dependencies": {
    "vue": "^3.4.0"
  },
  "devDependencies": {
    "@vitejs/plugin-vue": "^5.0.0",
    "vite": "^5.0.0"
  }
}
`

const mainJSTemplate = `import { createApp } from 'vue'
import App from './App.vue'

createApp(App).mount('#app')
`

const appVueTemplate = `<template>
  <div id="app">
    <h1>Welcome to {{.ProjectName}}</h1>
    <p>Your Go-Vue application is running!</p>
  </div>
</template>

<script setup>
// Add your logic here
</script>

<style scoped>
#app {
  text-align: center;
  padding: 2rem;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto', sans-serif;
}

h1 {
  color: #2c3e50;
  margin-bottom: 1rem;
}

p {
  color: #7f8c8d;
  font-size: 1.2rem;
}
</style>
`