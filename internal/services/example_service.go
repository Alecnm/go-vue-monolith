package services

import (
	"errors"

	"gorm.io/gorm"

	"go-vue-monolith/internal/database"
	"go-vue-monolith/internal/models"
)

// ExampleService demonstrates a generic CRUD service pattern
// This serves as a template for implementing business-specific services
type ExampleService struct {
	db *gorm.DB
}

// NewExampleService creates a new example service
func NewExampleService(db ...*gorm.DB) *ExampleService {
	var dbConn *gorm.DB
	if len(db) > 0 {
		dbConn = db[0]
	} else {
		dbConn = database.GetDB()
	}
	
	return &ExampleService{
		db: dbConn,
	}
}

// CreateRequest represents a generic creation request
type CreateRequest struct {
	Title       string `json:"title" binding:"required,min=2"`
	Description string `json:"description"`
	Status      string `json:"status,omitempty"`
}

// UpdateRequest represents a generic update request
type UpdateRequest struct {
	Title       *string `json:"title,omitempty" binding:"omitempty,min=2"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
}

// GetAll returns all entities with pagination
func (s *ExampleService) GetAll(page, limit int) ([]models.ExampleEntity, int64, error) {
	var entities []models.ExampleEntity
	var total int64

	// Count total records
	if err := s.db.Model(&models.ExampleEntity{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated records
	offset := (page - 1) * limit
	if err := s.db.Preload("User").Limit(limit).Offset(offset).Find(&entities).Error; err != nil {
		return nil, 0, err
	}

	return entities, total, nil
}

// GetByID returns an entity by ID
func (s *ExampleService) GetByID(id uint) (*models.ExampleEntity, error) {
	var entity models.ExampleEntity
	if err := s.db.Preload("User").First(&entity, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("entity not found")
		}
		return nil, err
	}
	return &entity, nil
}

// Create creates a new entity
func (s *ExampleService) Create(userID uint, req *CreateRequest) (*models.ExampleEntity, error) {
	entity := &models.ExampleEntity{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		UserID:      userID,
	}

	if entity.Status == "" {
		entity.Status = "active"
	}

	if err := s.db.Create(entity).Error; err != nil {
		return nil, err
	}

	// Reload with relationships
	return s.GetByID(entity.ID)
}

// Update updates an entity
func (s *ExampleService) Update(id uint, userID uint, req *UpdateRequest) (*models.ExampleEntity, error) {
	entity, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Check ownership (optional - implement based on business rules)
	if entity.UserID != userID {
		return nil, errors.New("unauthorized to update this entity")
	}

	// Prepare updates
	updates := make(map[string]interface{})
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}

	// Update entity
	if err := s.db.Model(entity).Updates(updates).Error; err != nil {
		return nil, err
	}

	// Return updated entity
	return s.GetByID(entity.ID)
}

// Delete soft deletes an entity
func (s *ExampleService) Delete(id uint, userID uint) error {
	entity, err := s.GetByID(id)
	if err != nil {
		return err
	}

	// Check ownership (optional)
	if entity.UserID != userID {
		return errors.New("unauthorized to delete this entity")
	}

	return s.db.Delete(entity).Error
}

// GetByUserID returns entities for a specific user
func (s *ExampleService) GetByUserID(userID uint, page, limit int) ([]models.ExampleEntity, int64, error) {
	var entities []models.ExampleEntity
	var total int64

	query := s.db.Model(&models.ExampleEntity{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Limit(limit).Offset(offset).Find(&entities).Error; err != nil {
		return nil, 0, err
	}

	return entities, total, nil
}

// Search searches entities by title or description
func (s *ExampleService) Search(query string, page, limit int) ([]models.ExampleEntity, int64, error) {
	var entities []models.ExampleEntity
	var total int64

	searchQuery := s.db.Model(&models.ExampleEntity{}).
		Where("title LIKE ? OR description LIKE ?", "%"+query+"%", "%"+query+"%").
		Preload("User")

	// Count total matching entities
	if err := searchQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := searchQuery.Limit(limit).Offset(offset).Find(&entities).Error; err != nil {
		return nil, 0, err
	}

	return entities, total, nil
}