package main

// Additional templates for the generator

// Template for database.go
const databaseTemplate = `package database

import (
	"fmt"

	"{{.ModuleName}}/internal/config"
	"{{.ModuleName}}/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Manager handles database operations
type Manager struct {
	config *config.Config
	db     *gorm.DB
}

// NewDatabaseManager creates a new database manager
func NewDatabaseManager(cfg *config.Config) *Manager {
	return &Manager{
		config: cfg,
	}
}

// Connect establishes a database connection
func (m *Manager) Connect() error {
	var dialector gorm.Dialector

	dsn := m.config.Database.GetDSN()

	switch m.config.Database.Type {
	case "postgres":
		dialector = postgres.Open(dsn)
	case "mysql":
		dialector = mysql.Open(dsn)
	case "sqlite":
		dialector = sqlite.Open(dsn)
	default:
		return fmt.Errorf("unsupported database type: %s", m.config.Database.Type)
	}

	// Set log level based on environment
	logLevel := logger.Info
	if m.config.Environment == "production" {
		logLevel = logger.Error
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	m.db = db
	return nil
}

// AutoMigrate runs database migrations
func (m *Manager) AutoMigrate() error {
	return m.db.AutoMigrate(models.GetAllModels()...)
}

// GetDB returns the database instance
func (m *Manager) GetDB() *gorm.DB {
	return m.db
}

// SetDB sets the database instance (useful for testing)
func (m *Manager) SetDB(db *gorm.DB) {
	m.db = db
}

// Close closes the database connection
func (m *Manager) Close() error {
	sqlDB, err := m.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
`

// Template for models.go
const modelsTemplate = `package models

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel contains common columns for all tables
type BaseModel struct {
	ID        uint           ` + "`json:\"id\" gorm:\"primarykey\"`" + `
	CreatedAt time.Time      ` + "`json:\"created_at\"`" + `
	UpdatedAt time.Time      ` + "`json:\"updated_at\"`" + `
	DeletedAt gorm.DeletedAt ` + "`json:\"-\" gorm:\"index\"`" + `
}

{{if .IncludeAuth}}// User represents a user in the system
type User struct {
	BaseModel
	Email     string ` + "`json:\"email\" gorm:\"uniqueIndex;not null\"`" + `
	Password  string ` + "`json:\"-\" gorm:\"not null\"`" + `
	FirstName string ` + "`json:\"first_name\" gorm:\"not null\"`" + `
	LastName  string ` + "`json:\"last_name\" gorm:\"not null\"`" + `
	Role      string ` + "`json:\"role\" gorm:\"not null;default:'user'\"`" + `
	IsActive  bool   ` + "`json:\"is_active\" gorm:\"not null;default:true\"`" + `
	LastLogin *time.Time ` + "`json:\"last_login\"`" + `
}

// RefreshToken represents a JWT refresh token
type RefreshToken struct {
	BaseModel
	Token     string    ` + "`json:\"-\" gorm:\"not null;uniqueIndex\"`" + `
	UserID    uint      ` + "`json:\"user_id\" gorm:\"not null\"`" + `
	User      User      ` + "`json:\"user,omitempty\" gorm:\"foreignKey:UserID\"`" + `
	ExpiresAt time.Time ` + "`json:\"expires_at\" gorm:\"not null\"`" + `
	IsRevoked bool      ` + "`json:\"is_revoked\" gorm:\"not null;default:false\"`" + `
}{{end}}

{{if .IncludeExamples}}// ExampleEntity represents a generic entity for demonstration
// Replace this with your actual business models
type ExampleEntity struct {
	BaseModel
	Title       string ` + "`json:\"title\" gorm:\"not null\"`" + `
	Description string ` + "`json:\"description\"`" + `
	Status      string ` + "`json:\"status\" gorm:\"not null;default:'active'\"`" + `{{if .IncludeAuth}}
	UserID      uint   ` + "`json:\"user_id\" gorm:\"not null\"`" + `
	User        User   ` + "`json:\"user,omitempty\" gorm:\"foreignKey:UserID\"`" + `{{end}}
}{{end}}

{{if .IncludeAuth}}// UserRole defines user roles
type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)

// TableName returns the table name for User
func (User) TableName() string {
	return "users"
}

// TableName returns the table name for RefreshToken
func (RefreshToken) TableName() string {
	return "refresh_tokens"
}

// GetFullName returns the user's full name
func (u *User) GetFullName() string {
	return u.FirstName + " " + u.LastName
}

// IsAdmin checks if the user has admin role
func (u *User) IsAdmin() bool {
	return u.Role == string(RoleAdmin)
}

// BeforeCreate hooks
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// Set default role if not specified
	if u.Role == "" {
		u.Role = string(RoleUser)
	}
	return nil
}{{end}}

{{if .IncludeExamples}}// TableName returns the table name for ExampleEntity
func (ExampleEntity) TableName() string {
	return "example_entities"
}{{end}}

// GetAllModels returns all models for migration
func GetAllModels() []interface{} {
	models := []interface{}{
{{if .IncludeAuth}}		&User{},
		&RefreshToken{},{{end}}{{if .IncludeExamples}}
		&ExampleEntity{},{{end}}
	}
	return models
}
`

// Template for response.go
const responseTemplate = `package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        ` + "`json:\"success\"`" + `
	Message string      ` + "`json:\"message,omitempty\"`" + `
	Data    interface{} ` + "`json:\"data,omitempty\"`" + `
	Error   string      ` + "`json:\"error,omitempty\"`" + `
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Success bool        ` + "`json:\"success\"`" + `
	Message string      ` + "`json:\"message,omitempty\"`" + `
	Data    interface{} ` + "`json:\"data\"`" + `
	Total   int64       ` + "`json:\"total\"`" + `
	Page    int         ` + "`json:\"page\"`" + `
	Limit   int         ` + "`json:\"limit\"`" + `
	Error   string      ` + "`json:\"error,omitempty\"`" + `
}

// Success sends a successful response
func Success(c *gin.Context, statusCode int, data interface{}, message string) {
	c.JSON(statusCode, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error sends an error response
func Error(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Error:   message,
	})
}

// PaginatedSuccess sends a successful paginated response
func PaginatedSuccess(c *gin.Context, data interface{}, total int64, page, limit int, message string) {
	c.JSON(http.StatusOK, PaginatedResponse{
		Success: true,
		Message: message,
		Data:    data,
		Total:   total,
		Page:    page,
		Limit:   limit,
	})
}

// ValidationError sends a validation error response
func ValidationError(c *gin.Context, err error) {
	Error(c, http.StatusBadRequest, "Validation failed: "+err.Error())
}

// InternalServerError sends an internal server error response
func InternalServerError(c *gin.Context, err error) {
	Error(c, http.StatusInternalServerError, "Internal server error: "+err.Error())
}

// NotFound sends a not found error response
func NotFound(c *gin.Context, message string) {
	if message == "" {
		message = "Resource not found"
	}
	Error(c, http.StatusNotFound, message)
}

// Unauthorized sends an unauthorized error response
func Unauthorized(c *gin.Context, message string) {
	if message == "" {
		message = "Unauthorized"
	}
	Error(c, http.StatusUnauthorized, message)
}

// Forbidden sends a forbidden error response
func Forbidden(c *gin.Context, message string) {
	if message == "" {
		message = "Forbidden"
	}
	Error(c, http.StatusForbidden, message)
}
`

// Template for CORS middleware
const corsMiddlewareTemplate = `package middleware

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORSMiddleware returns a CORS middleware with default configuration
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