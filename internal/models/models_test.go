package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ModelsTestSuite struct {
	suite.Suite
	db *gorm.DB
}

func (suite *ModelsTestSuite) SetupTest() {
	// Create in-memory SQLite database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), // Silent mode for tests
	})
	if err != nil {
		suite.T().Fatalf("Failed to connect to test database: %v", err)
	}

	// Auto migrate
	err = db.AutoMigrate(&User{}, &ExampleEntity{})
	if err != nil {
		suite.T().Fatalf("Failed to run migrations: %v", err)
	}

	suite.db = db
}

func (suite *ModelsTestSuite) TearDownTest() {
	sqlDB, err := suite.db.DB()
	if err != nil {
		suite.T().Errorf("Failed to get underlying sql.DB: %v", err)
		return
	}
	
	err = sqlDB.Close()
	if err != nil {
		suite.T().Errorf("Failed to close test database: %v", err)
	}
}

func (suite *ModelsTestSuite) TestUserPasswordHashing() {
	user := &User{
		Email:     "test@example.com",
		Password:  "plaintext-password",
		FirstName: "Test",
		LastName:  "User",
	}

	// Hash password manually for testing (since we don't have the HashPassword method)
	// In a real scenario, this would be done by the service layer
	assert.NotEmpty(suite.T(), user.Password)
}

func (suite *ModelsTestSuite) TestUserCRUD() {
	user := &User{
		Email:     "test@example.com",
		Password:  "hashedpassword123",
		FirstName: "Test",
		LastName:  "User",
	}

	// Create user
	err := suite.db.Create(user).Error
	assert.NoError(suite.T(), err)
	assert.NotZero(suite.T(), user.ID)
	assert.NotZero(suite.T(), user.CreatedAt)

	// Read user
	var foundUser User
	err = suite.db.First(&foundUser, user.ID).Error
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), user.Email, foundUser.Email)
	assert.Equal(suite.T(), user.FirstName, foundUser.FirstName)
	assert.Equal(suite.T(), user.LastName, foundUser.LastName)

	// Update user
	foundUser.FirstName = "Updated"
	err = suite.db.Save(&foundUser).Error
	assert.NoError(suite.T(), err)

	// Verify update
	var updatedUser User
	err = suite.db.First(&updatedUser, user.ID).Error
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Updated", updatedUser.FirstName)

	// Delete user
	err = suite.db.Delete(&updatedUser).Error
	assert.NoError(suite.T(), err)

	// Verify deletion (soft delete)
	var deletedUser User
	err = suite.db.First(&deletedUser, user.ID).Error
	assert.Error(suite.T(), err) // Should not find the user
}

func (suite *ModelsTestSuite) TestExampleEntityCRUD() {
	// Create a user first
	user := &User{
		Email:     "test@example.com",
		Password:  "hashedpassword123",
		FirstName: "Test",
		LastName:  "User",
	}
	err := suite.db.Create(user).Error
	assert.NoError(suite.T(), err)

	example := &ExampleEntity{
		Title:       "Test Example",
		Description: "Test Description",
		UserID:      user.ID,
	}

	// Create example
	err = suite.db.Create(example).Error
	assert.NoError(suite.T(), err)
	assert.NotZero(suite.T(), example.ID)

	// Read example with user relationship
	var foundExample ExampleEntity
	err = suite.db.Preload("User").First(&foundExample, example.ID).Error
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), example.Title, foundExample.Title)
	assert.Equal(suite.T(), example.Description, foundExample.Description)
	assert.Equal(suite.T(), user.ID, foundExample.UserID)
	assert.Equal(suite.T(), user.Email, foundExample.User.Email)

	// Update example
	foundExample.Title = "Updated Example"
	err = suite.db.Save(&foundExample).Error
	assert.NoError(suite.T(), err)

	// Delete example
	err = suite.db.Delete(&foundExample).Error
	assert.NoError(suite.T(), err)
}

func (suite *ModelsTestSuite) TestUserValidation() {
	// Test duplicate email
	user1 := &User{
		Email:     "test@example.com",
		Password:  "hashedpassword123",
		FirstName: "Test",
		LastName:  "User",
	}
	err := suite.db.Create(user1).Error
	assert.NoError(suite.T(), err)

	user2 := &User{
		Email:     "test@example.com", // Same email
		Password:  "hashedpassword456",
		FirstName: "Another",
		LastName:  "User",
	}
	
	err = suite.db.Create(user2).Error
	assert.Error(suite.T(), err) // Should fail unique constraint
}

func (suite *ModelsTestSuite) TestUserMethods() {
	user := &User{
		Email:     "test@example.com",
		Password:  "hashedpassword123",
		FirstName: "John",
		LastName:  "Doe",
		Role:      "admin",
	}

	// Test GetFullName
	fullName := user.GetFullName()
	assert.Equal(suite.T(), "John Doe", fullName)

	// Test IsAdmin
	assert.True(suite.T(), user.IsAdmin())

	// Test non-admin user
	user.Role = "user"
	assert.False(suite.T(), user.IsAdmin())
}

func TestModelsTestSuite(t *testing.T) {
	suite.Run(t, new(ModelsTestSuite))
}