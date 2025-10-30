package database

import (
	"github.com/user/test-project/internal/config"
	"github.com/user/test-project/internal/models"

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
