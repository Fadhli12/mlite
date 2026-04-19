package model

import (
	"time"

	"gorm.io/gorm"
)

// Department represents an organizational department
type Department struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	KdDept    string         `gorm:"size:10;uniqueIndex;not null" json:"kd_dept"` // Department code
	NamaDept  string         `gorm:"size:100;not null" json:"nama_dept"`          // Department name
	Status    bool           `gorm:"default:true" json:"status"`                  // Active status
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Users []User `gorm:"foreignKey:DeptID" json:"users,omitempty"`
}

// TableName specifies the table name for Department model
func (Department) TableName() string {
	return "departments"
}

// BeforeCreate hook for Department model
func (d *Department) BeforeCreate(tx *gorm.DB) error {
	d.CreatedAt = time.Now()
	d.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Department model
func (d *Department) BeforeUpdate(tx *gorm.DB) error {
	d.UpdatedAt = time.Now()
	return nil
}
