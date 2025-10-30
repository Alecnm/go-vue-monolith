package main

import (
	"fmt"
	"os"
	"testing"

	"go-vue-monolith/internal/config"
	"go-vue-monolith/internal/database"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestMain runs before all tests and can be used for setup/teardown
func TestMain(m *testing.M) {
	// Set test environment
	os.Setenv("GO_ENV", "test")
	os.Setenv("JWT_SECRET", "test-secret-key-for-testing-only")
	os.Setenv("DB_TYPE", "sqlite")
	os.Setenv("DB_DSN", ":memory:")
	
	// Run tests
	code := m.Run()
	
	// Exit with the same code as the test run
	os.Exit(code)
}

// SetupTestEnvironment sets up a test environment for running tests
func SetupTestEnvironment() (*config.Config, *gorm.DB, error) {
	// Load test configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load config: %w", err)
	}
	
	// Override config for testing
	cfg.Environment = "test"
	cfg.Database.Type = "sqlite"
	cfg.Database.DSN = ":memory:"
	cfg.JWT.Secret = "test-secret-key-for-testing-only"
	
	// Create test database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to test database: %w", err)
	}
	
	// Run migrations
	dbManager := database.NewDatabaseManager(cfg)
	dbManager.SetDB(db)
	
	err = dbManager.AutoMigrate()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to run migrations: %w", err)
	}
	
	return cfg, db, nil
}