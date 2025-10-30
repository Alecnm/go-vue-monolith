package services

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"go-vue-monolith/internal/auth"
	"go-vue-monolith/internal/database"
	"go-vue-monolith/internal/models"
)

// UserService handles user-related business logic
type UserService struct {
	db          *gorm.DB
	authService *auth.Service
}

// NewUserService creates a new user service
func NewUserService(authService *auth.Service) *UserService {
	return &UserService{
		db:          database.GetDB(),
		authService: authService,
	}
}

// GetAll returns all users with pagination
func (s *UserService) GetAll(page, limit int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	// Count total users
	if err := s.db.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated users
	offset := (page - 1) * limit
	if err := s.db.Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// GetByID returns a user by ID
func (s *UserService) GetByID(id uint) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

// GetByEmail returns a user by email
func (s *UserService) GetByEmail(email string) (*models.User, error) {
	var user models.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

// Create creates a new user
func (s *UserService) Create(req *auth.RegisterRequest) (*models.User, error) {
	// Check if user already exists
	_, err := s.GetByEmail(req.Email)
	if err == nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := s.authService.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &models.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      string(models.RoleUser),
		IsActive:  true,
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// Update updates a user
func (s *UserService) Update(id uint, updates map[string]interface{}) (*models.User, error) {
	user, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Remove sensitive fields that shouldn't be updated directly
	delete(updates, "password")
	delete(updates, "email") // Email changes might need verification

	if err := s.db.Model(user).Updates(updates).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// Delete soft deletes a user
func (s *UserService) Delete(id uint) error {
	user, err := s.GetByID(id)
	if err != nil {
		return err
	}

	return s.db.Delete(user).Error
}

// ChangePassword changes a user's password
func (s *UserService) ChangePassword(id uint, req *auth.ChangePasswordRequest) error {
	user, err := s.GetByID(id)
	if err != nil {
		return err
	}

	// Verify current password
	if err := s.authService.CheckPassword(user.Password, req.CurrentPassword); err != nil {
		return errors.New("current password is incorrect")
	}

	// Hash new password
	hashedPassword, err := s.authService.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	// Update password
	return s.db.Model(user).Update("password", hashedPassword).Error
}

// Login authenticates a user and returns tokens
func (s *UserService) Login(req *auth.LoginRequest) (*auth.AuthResponse, error) {
	// Get user by email
	user, err := s.GetByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// Check password
	if err := s.authService.CheckPassword(user.Password, req.Password); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Generate tokens
	accessToken, err := s.authService.GenerateToken(user)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.authService.GenerateRefreshToken(user)
	if err != nil {
		return nil, err
	}

	// Update last login
	now := time.Now()
	user.LastLogin = &now
	s.db.Model(user).Update("last_login", now)

	return &auth.AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(time.Hour), // Access token expiry
	}, nil
}

// Register creates a new user account
func (s *UserService) Register(req *auth.RegisterRequest) (*auth.AuthResponse, error) {
	// Create user
	user, err := s.Create(req)
	if err != nil {
		return nil, err
	}

	// Generate tokens
	accessToken, err := s.authService.GenerateToken(user)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.authService.GenerateRefreshToken(user)
	if err != nil {
		return nil, err
	}

	return &auth.AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(time.Hour),
	}, nil
}