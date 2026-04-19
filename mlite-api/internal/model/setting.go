package model

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

// Setting represents a module configuration setting
type Setting struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Module    string         `gorm:"size:50;index;not null" json:"module"` // Module name this setting belongs to
	Key       string         `gorm:"size:100;not null" json:"key"`         // Setting key
	Value     string         `gorm:"type:text" json:"value"`               // Setting value (stored as string)
	Type      string         `gorm:"size:20;default:'text'" json:"type"`   // Value type: text|number|boolean|select|json
	Options   sql.NullString `gorm:"type:text" json:"options"`             // JSON options for select types
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for Setting model
func (Setting) TableName() string {
	return "settings"
}

// SettingType constants
const (
	SettingTypeText    = "text"
	SettingTypeNumber  = "number"
	SettingTypeBoolean = "boolean"
	SettingTypeSelect  = "select"
	SettingTypeJSON    = "json"
)

// BeforeCreate hook for Setting model
func (s *Setting) BeforeCreate(tx *gorm.DB) error {
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Setting model
func (s *Setting) BeforeUpdate(tx *gorm.DB) error {
	s.UpdatedAt = time.Now()
	return nil
}

// IsValidType checks if the type is valid
func (s *Setting) IsValidType() bool {
	switch s.Type {
	case SettingTypeText, SettingTypeNumber, SettingTypeBoolean, SettingTypeSelect, SettingTypeJSON:
		return true
	default:
		return false
	}
}

// GetBoolValue returns the boolean value if Type is boolean
func (s *Setting) GetBoolValue() bool {
	return s.Value == "true" || s.Value == "1" || s.Value == "yes"
}

// GetStringValue returns the string value (converting from other types if needed)
func (s *Setting) GetStringValue() string {
	return s.Value
}
