package model

import (
	"time"

	"gorm.io/gorm"
)

// User represents a system user
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Username  string         `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Password  string         `gorm:"size:255;not null" json:"-"` // bcrypt hash, never expose in JSON
	Nama      string         `gorm:"size:100" json:"nama"`
	Email     string         `gorm:"size:100;uniqueIndex" json:"email"`
	NoTelp    string         `gorm:"size:20" json:"no_telp"`
	Jk        string         `gorm:"size:1" json:"jk"`          // Jenis Kelamin: L/P
	DeptID    uint           `gorm:"index" json:"dept_id"`      // Department ID foreign key
	Aktif     bool           `gorm:"default:true" json:"aktif"` // Active status
	LastLogin *time.Time     `json:"last_login"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Department *Department `gorm:"foreignKey:DeptID" json:"department,omitempty"`
}

// TableName specifies the table name for User model
func (User) TableName() string {
	return "users"
}

// BeforeCreate hook for User model
func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.CreatedAt = time.Now()
	u.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for User model
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	u.UpdatedAt = time.Now()
	return nil
}
