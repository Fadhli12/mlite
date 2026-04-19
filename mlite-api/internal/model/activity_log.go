package model

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

// ActivityLog represents a system activity log entry
type ActivityLog struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Module    string         `gorm:"size:50;index;not null" json:"module"` // Module that performed the action
	Action    string         `gorm:"size:50;not null" json:"action"`       // Action performed: create|update|delete|login|etc
	UserID    sql.NullInt64  `gorm:"index" json:"user_id"`                 // User who performed the action (nullable for system)
	Entity    string         `gorm:"size:50;not null" json:"entity"`       // Entity type affected: user|patient|etc
	EntityID  sql.NullInt64  `json:"entity_id"`                            // Entity ID affected
	Changes   sql.NullString `gorm:"type:text" json:"changes"`             // JSON of changes made
	Timestamp time.Time      `gorm:"index;not null" json:"timestamp"`      // When the action occurred
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName specifies the table name for ActivityLog model
func (ActivityLog) TableName() string {
	return "activity_logs"
}

// Action constants
const (
	ActionCreate = "create"
	ActionUpdate = "update"
	ActionDelete = "delete"
	ActionLogin  = "login"
	ActionLogout = "logout"
	ActionView   = "view"
	ActionExport = "export"
	ActionImport = "import"
)

// BeforeCreate hook for ActivityLog model
func (a *ActivityLog) BeforeCreate(tx *gorm.DB) error {
	a.CreatedAt = time.Now()
	a.UpdatedAt = time.Now()
	if a.Timestamp.IsZero() {
		a.Timestamp = time.Now()
	}
	return nil
}

// BeforeUpdate hook for ActivityLog model
func (a *ActivityLog) BeforeUpdate(tx *gorm.DB) error {
	a.UpdatedAt = time.Now()
	return nil
}

// SetUserID sets the UserID from a uint
func (a *ActivityLog) SetUserID(id uint) {
	a.UserID = sql.NullInt64{Int64: int64(id), Valid: true}
}

// SetEntityID sets the EntityID from a uint
func (a *ActivityLog) SetEntityID(id uint) {
	a.EntityID = sql.NullInt64{Int64: int64(id), Valid: true}
}

// SetChanges sets the Changes from a string
func (a *ActivityLog) SetChanges(changes string) {
	a.Changes = sql.NullString{String: changes, Valid: true}
}
