package model

import (
	"time"

	"gorm.io/gorm"
)

// Module represents a registered plugin module
type Module struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:50;uniqueIndex;not null" json:"name"` // Module name (directory name)
	Version     string         `gorm:"size:20" json:"version"`                   // Version string
	Description string         `gorm:"size:255" json:"description"`              // Human-readable description
	Author      string         `gorm:"size:100" json:"author"`                   // Author name
	Category    string         `gorm:"size:20;index" json:"category"`            // Category: layanan|bridging|main|admin
	Enabled     bool           `gorm:"default:false;index" json:"enabled"`       // Whether module is enabled
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for Module model
func (Module) TableName() string {
	return "modules"
}

// ModuleCategory constants
const (
	CategoryLayanan  = "layanan"
	CategoryBridging = "bridging"
	CategoryMain     = "main"
	CategoryAdmin    = "admin"
)

// BeforeCreate hook for Module model
func (m *Module) BeforeCreate(tx *gorm.DB) error {
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Module model
func (m *Module) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now()
	return nil
}

// IsValidCategory checks if the category is valid
func (m *Module) IsValidCategory() bool {
	switch m.Category {
	case CategoryLayanan, CategoryBridging, CategoryMain, CategoryAdmin:
		return true
	default:
		return false
	}
}
