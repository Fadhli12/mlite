// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// MedicationUnit represents a medication unit of measurement (satuan table)
type MedicationUnit struct {
	KodeSatuan string         `gorm:"primaryKey;column:kode_sat;size:5;not null" json:"kode_sat"`
	NamaSatuan string         `gorm:"column:satuan;size:20" json:"satuan"`
	Status     string         `gorm:"size:1;default:1" json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Medications []Medication `gorm:"foreignKey:KodeSatuan;references:KodeSatuan" json:"medications,omitempty"`
}

// TableName specifies the table name for MedicationUnit model
func (MedicationUnit) TableName() string {
	return "kodesatuan"
}

// BeforeCreate hook for MedicationUnit model
func (m *MedicationUnit) BeforeCreate(tx *gorm.DB) error {
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for MedicationUnit model
func (m *MedicationUnit) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now()
	return nil
}
