// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// MedicationType represents a medication category/type (jenis table)
type MedicationType struct {
	KodeJenis string         `gorm:"primaryKey;column:kode_jenis;size:5;not null" json:"kode_jenis"`
	NamaJenis string         `gorm:"column:jenis;size:30" json:"jenis"`
	Status    string         `gorm:"size:1;default:1" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Medications []Medication `gorm:"foreignKey:KodeJenis;references:KodeJenis" json:"medications,omitempty"`
}

// TableName specifies the table name for MedicationType model
func (MedicationType) TableName() string {
	return "kodejenis"
}

// BeforeCreate hook for MedicationType model
func (m *MedicationType) BeforeCreate(tx *gorm.DB) error {
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for MedicationType model
func (m *MedicationType) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now()
	return nil
}
