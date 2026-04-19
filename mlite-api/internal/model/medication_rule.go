// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// MedicationRule represents dosing instructions for a medication prescription (aturan_pakai table)
type MedicationRule struct {
	TglPerawatan string         `gorm:"column:tgl_perawatan;type:date;primaryKey" json:"tgl_perawatan"`
	Jam          string         `gorm:"column:jam;type:time;primaryKey" json:"jam"`
	NoRawat      string         `gorm:"column:no_rawat;size:17;primaryKey" json:"no_rawat"`
	KodeBrng     string         `gorm:"column:kode_brng;size:15;primaryKey" json:"kode_brng"`
	Aturan       string         `gorm:"column:aturan;size:50" json:"aturan"` // Dosing instruction like "3 x 1"
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Medication *Medication `gorm:"foreignKey:KodeBrng;references:KodeBrng" json:"medication,omitempty"`
}

// TableName specifies the table name for MedicationRule model
func (MedicationRule) TableName() string {
	return "aturan_pakai"
}

// BeforeCreate hook for MedicationRule model
func (m *MedicationRule) BeforeCreate(tx *gorm.DB) error {
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for MedicationRule model
func (m *MedicationRule) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now()
	return nil
}

// MasterMedicationRule represents master dosing templates (master_aturan_pakai table)
type MasterMedicationRule struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Aturan    string         `gorm:"column:aturan;size:50;uniqueIndex" json:"aturan"` // Common dosing like "3 x 1", "1 x 1"
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for MasterMedicationRule model
func (MasterMedicationRule) TableName() string {
	return "master_aturan_pakai"
}

// BeforeCreate hook for MasterMedicationRule model
func (m *MasterMedicationRule) BeforeCreate(tx *gorm.DB) error {
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for MasterMedicationRule model
func (m *MasterMedicationRule) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now()
	return nil
}
