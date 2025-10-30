package models

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel contains common columns for all tables
type BaseModel struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// User represents a user in the system
type User struct {
	BaseModel
	Email     string `json:"email" gorm:"uniqueIndex;not null"`
	Password  string `json:"-" gorm:"not null"`
	FirstName string `json:"first_name" gorm:"not null"`
	LastName  string `json:"last_name" gorm:"not null"`
	Role      string `json:"role" gorm:"not null;default:'user'"`
	IsActive  bool   `json:"is_active" gorm:"not null;default:true"`
	LastLogin *time.Time `json:"last_login"`
}

// ExampleEntity represents a generic entity for demonstration
// Replace this with your actual business models
type ExampleEntity struct {
	BaseModel
	Title       string `json:"title" gorm:"not null"`
	Description string `json:"description"`
	Status      string `json:"status" gorm:"not null;default:'active'"`
	UserID      uint   `json:"user_id" gorm:"not null"`
	User        User   `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// RefreshToken represents a JWT refresh token
type RefreshToken struct {
	BaseModel
	Token     string    `json:"-" gorm:"not null;uniqueIndex"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	User      User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null"`
	IsRevoked bool      `json:"is_revoked" gorm:"not null;default:false"`
}

// UserRole defines user roles
type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)

// TableName returns the table name for User
func (User) TableName() string {
	return "users"
}

// TableName returns the table name for ExampleEntity
func (ExampleEntity) TableName() string {
	return "example_entities"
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
}

// GetAllModels returns all models for migration
func GetAllModels() []interface{} {
	return []interface{}{
		&User{},
		&ExampleEntity{},
		&RefreshToken{},
	}
}