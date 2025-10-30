package main

// Auth-related templates

// Template for auth.go
const authTemplate = `package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"{{.ModuleName}}/internal/config"
	"{{.ModuleName}}/internal/models"
)

// Claims represents JWT claims
type Claims struct {
	UserID uint   ` + "`json:\"user_id\"`" + `
	Email  string ` + "`json:\"email\"`" + `
	Role   string ` + "`json:\"role\"`" + `
	jwt.RegisteredClaims
}

// Service handles authentication operations
type Service struct {
	config *config.JWTConfig
}

// NewService creates a new auth service
func NewService(cfg *config.JWTConfig) *Service {
	return &Service{
		config: cfg,
	}
}

// HashPassword hashes a password using bcrypt
func (s *Service) HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

// CheckPassword checks if the provided password matches the hashed password
func (s *Service) CheckPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// GenerateToken generates a JWT token for a user
func (s *Service) GenerateToken(user *models.User) (string, error) {
	expirationTime := time.Now().Add(time.Duration(s.config.ExpirationTime) * time.Second)
	
	claims := &Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "{{.ProjectName}}",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.Secret))
}

// GenerateRefreshToken generates a refresh token for a user
func (s *Service) GenerateRefreshToken(user *models.User) (string, error) {
	expirationTime := time.Now().Add(time.Duration(s.config.RefreshTime) * time.Second)
	
	claims := &Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "{{.ProjectName}}-refresh",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.Secret))
}

// ValidateToken validates a JWT token and returns the claims
func (s *Service) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// IsTokenExpired checks if a token is expired
func (s *Service) IsTokenExpired(claims *Claims) bool {
	return claims.ExpiresAt.Time.Before(time.Now())
}
`

// Template for auth middleware
const authMiddlewareTemplate = `package middleware

import (
	"net/http"
	"strings"

	"{{.ModuleName}}/internal/auth"
	"{{.ModuleName}}/internal/response"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware handles JWT authentication
type AuthMiddleware struct {
	authService *auth.Service
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(authService *auth.Service) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
	}
}

// RequireAuth middleware that requires authentication
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "Authorization header required")
			c.Abort()
			return
		}

		// Check if header starts with "Bearer "
		if !strings.HasPrefix(authHeader, "Bearer ") {
			response.Unauthorized(c, "Invalid authorization header format")
			c.Abort()
			return
		}

		// Extract token
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" {
			response.Unauthorized(c, "Token required")
			c.Abort()
			return
		}

		// Validate token
		claims, err := m.authService.ValidateToken(token)
		if err != nil {
			response.Unauthorized(c, "Invalid token")
			c.Abort()
			return
		}

		// Check if token is expired
		if m.authService.IsTokenExpired(claims) {
			response.Unauthorized(c, "Token expired")
			c.Abort()
			return
		}

		// Store claims in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)
		c.Set("claims", claims)

		c.Next()
	}
}

// OptionalAuth middleware that optionally extracts user info if token is present
func (m *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		if strings.HasPrefix(authHeader, "Bearer ") {
			token := strings.TrimPrefix(authHeader, "Bearer ")
			if token != "" {
				claims, err := m.authService.ValidateToken(token)
				if err == nil && !m.authService.IsTokenExpired(claims) {
					c.Set("user_id", claims.UserID)
					c.Set("user_email", claims.Email)
					c.Set("user_role", claims.Role)
					c.Set("claims", claims)
				}
			}
		}

		c.Next()
	}
}

// RequireRole middleware that requires a specific role
func (m *AuthMiddleware) RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			response.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}

		if userRole != role {
			response.Forbidden(c, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// GetUserID helper function to get user ID from context
func GetUserID(c *gin.Context) (uint, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}
	
	id, ok := userID.(uint)
	return id, ok
}

// GetUserEmail helper function to get user email from context
func GetUserEmail(c *gin.Context) (string, bool) {
	email, exists := c.Get("user_email")
	if !exists {
		return "", false
	}
	
	emailStr, ok := email.(string)
	return emailStr, ok
}

// GetUserRole helper function to get user role from context
func GetUserRole(c *gin.Context) (string, bool) {
	role, exists := c.Get("user_role")
	if !exists {
		return "", false
	}
	
	roleStr, ok := role.(string)
	return roleStr, ok
}
`

// Template for auth handler
const authHandlerTemplate = `package handlers

import (
	"net/http"
	"time"

	"{{.ModuleName}}/internal/auth"
	"{{.ModuleName}}/internal/models"
	"{{.ModuleName}}/internal/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)`

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	db          *gorm.DB
	authService *auth.Service
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(db *gorm.DB, authService *auth.Service) *AuthHandler {
	return &AuthHandler{
		db:          db,
		authService: authService,
	}
}

// RegisterRequest represents a registration request
type RegisterRequest struct {
	Email     string ` + "`" + `json:"email" binding:"required,email"` + "`" + `
	Password  string ` + "`" + `json:"password" binding:"required,min=6"` + "`" + `
	FirstName string ` + "`" + `json:"first_name" binding:"required,min=2"` + "`" + `
	LastName  string ` + "`" + `json:"last_name" binding:"required,min=2"` + "`" + `
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string ` + "`json:\"email\" binding:\"required,email\"`" + `
	Password string ` + "`json:\"password\" binding:\"required\"`" + `
}

// RefreshTokenRequest represents a refresh token request
type RefreshTokenRequest struct {
	RefreshToken string ` + "`json:\"refresh_token\" binding:\"required\"`" + `
}

// AuthResponse represents the response after successful authentication
type AuthResponse struct {
	User         *models.User ` + "`json:\"user\"`" + `
	AccessToken  string       ` + "`json:\"access_token\"`" + `
	RefreshToken string       ` + "`json:\"refresh_token\"`" + `
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	// Check if user already exists
	var existingUser models.User
	if err := h.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		response.Error(c, http.StatusBadRequest, "User with this email already exists")
		return
	}

	// Hash password
	hashedPassword, err := h.authService.HashPassword(req.Password)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	// Create user
	user := &models.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      "user",
		IsActive:  true,
	}

	if err := h.db.Create(user).Error; err != nil {
		response.InternalServerError(c, err)
		return
	}

	// Generate tokens
	accessToken, err := h.authService.GenerateToken(user)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	refreshToken, err := h.authService.GenerateRefreshToken(user)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	// Remove password from response
	user.Password = ""

	authResponse := &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	response.Success(c, http.StatusCreated, authResponse, "User registered successfully")
}

// Login handles user login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	// Find user by email
	var user models.User
	if err := h.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		response.Error(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Check if user is active
	if !user.IsActive {
		response.Error(c, http.StatusUnauthorized, "Account is disabled")
		return
	}

	// Check password
	if err := h.authService.CheckPassword(user.Password, req.Password); err != nil {
		response.Error(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Update last login
	now := time.Now()
	user.LastLogin = &now
	h.db.Save(&user)

	// Generate tokens
	accessToken, err := h.authService.GenerateToken(&user)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	refreshToken, err := h.authService.GenerateRefreshToken(&user)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	// Remove password from response
	user.Password = ""

	authResponse := &AuthResponse{
		User:         &user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	response.Success(c, http.StatusOK, authResponse, "Login successful")
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	// Validate refresh token
	claims, err := h.authService.ValidateToken(req.RefreshToken)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	// Get user
	var user models.User
	if err := h.db.First(&user, claims.UserID).Error; err != nil {
		response.Error(c, http.StatusUnauthorized, "User not found")
		return
	}

	// Check if user is active
	if !user.IsActive {
		response.Error(c, http.StatusUnauthorized, "Account is disabled")
		return
	}

	// Generate new access token
	accessToken, err := h.authService.GenerateToken(&user)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	// Generate new refresh token
	newRefreshToken, err := h.authService.GenerateRefreshToken(&user)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	// Remove password from response
	user.Password = ""

	authResponse := &AuthResponse{
		User:         &user,
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}

	response.Success(c, http.StatusOK, authResponse, "Token refreshed successfully")
}
`