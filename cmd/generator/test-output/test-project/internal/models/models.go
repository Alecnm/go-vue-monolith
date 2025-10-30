package models

import (
	"time"

	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type Example struct {
	BaseModel
	Title       string `json:"title" gorm:"not null"`
	Description string `json:"description"`
}

func GetAllModels() []interface{} {
	return []interface{}{
		&Example{},
	}
}
