package testutils

import (
	"testing"

	"go-vue-monolith/internal/auth"
	"go-vue-monolith/internal/config"
	"go-vue-monolith/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestDB provides utilities for testing with a database
type TestDB struct {
	DB     *gorm.DB
	Config *config.Config
}

// SetupTestDB creates a new in-memory SQLite database for testing
func SetupTestDB(t *testing.T) *TestDB {
	// Create test configuration
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Driver:   "sqlite",
			Database: ":memory:",
		},
		JWT: config.JWTConfig{
			Secret:         "test-secret-key-for-testing-only",
			ExpirationTime: 24,
		},
		Server: config.ServerConfig{
			Port:        "8080",
			Host:        "localhost",
			Environment: "test",
		},
	}

	// Create database connection
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), // Silent mode for tests
	})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Initialize database by running migrations
	err = db.AutoMigrate(models.GetAllModels()...)
	if err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	return &TestDB{
		DB:     db,
		Config: cfg,
	}
}

// TeardownTestDB cleans up the test database
func (tdb *TestDB) TeardownTestDB(t *testing.T) {
	sqlDB, err := tdb.DB.DB()
	if err != nil {
		t.Errorf("Failed to get underlying sql.DB: %v", err)
		return
	}
	
	err = sqlDB.Close()
	if err != nil {
		t.Errorf("Failed to close test database: %v", err)
	}
}

// CleanDatabase truncates all tables to reset state between tests
func (tdb *TestDB) CleanDatabase(t *testing.T) {
	// Get all table names
	var tables []string
	err := tdb.DB.Raw("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'").Scan(&tables).Error
	if err != nil {
		t.Fatalf("Failed to get table names: %v", err)
	}

	// Disable foreign key checks
	tdb.DB.Exec("PRAGMA foreign_keys = OFF")

	// Truncate all tables
	for _, table := range tables {
		if err := tdb.DB.Exec("DELETE FROM " + table).Error; err != nil {
			t.Errorf("Failed to truncate table %s: %v", table, err)
		}
	}

	// Re-enable foreign key checks
	tdb.DB.Exec("PRAGMA foreign_keys = ON")
}

// CreateTestUser creates a test user in the database
func (tdb *TestDB) CreateTestUser(t *testing.T, email, password string) *models.User {
	user := &models.User{
		Email:     email,
		Password:  password,
		FirstName: "Test",
		LastName:  "User",
	}

	// Hash password using auth service
	authService := auth.NewService(&tdb.Config.JWT)
	hashedPassword, err := authService.HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}
	user.Password = hashedPassword

	if err := tdb.DB.Create(user).Error; err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	return user
}

// CreateTestExample creates a test example entity in the database
func (tdb *TestDB) CreateTestExample(t *testing.T, userID uint, title, description string) *models.ExampleEntity {
	example := &models.ExampleEntity{
		Title:       title,
		Description: description,
		UserID:      userID,
	}

	if err := tdb.DB.Create(example).Error; err != nil {
		t.Fatalf("Failed to create test example: %v", err)
	}

	return example
}