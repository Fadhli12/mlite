// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Medication represents a medication/drug in the pharmacy system (databarang table)
type Medication struct {
	KodeBrng    string         `gorm:"primaryKey;size:15;not null" json:"kode_brng"`
	NamaBrng    string         `gorm:"size:100;not null" json:"nama_brng"`
	Satuan      string         `gorm:"column:satuan;size:10" json:"satuan"`
	Jenis       string         `gorm:"column:jenis;size:20" json:"jenis"`
	KodeSatuan  string         `gorm:"column:kode_sat;size:5" json:"kode_sat"`
	KodeJenis   string         `gorm:"column:kode_jenis;size:5" json:"kode_jenis"`
	Dasar       float64        `gorm:"type:decimal(12,2)" json:"dasar"`                // Base price
	HBeli       float64        `gorm:"column:h_beli;type:decimal(12,2)" json:"h_beli"` // Purchase price
	Ralan       float64        `gorm:"type:decimal(12,2)" json:"ralan"`                // Outpatient price
	Ranap       float64        `gorm:"type:decimal(12,2)" json:"ranap"`                // Inpatient price
	Kapasitas   float64        `gorm:"type:decimal(10,2)" json:"kapasitas"`            // Capacity for compounding
	ExpDate     *time.Time     `gorm:"column:exp_date" json:"exp_date"`                // Expiration date (if applicable)
	Status      string         `gorm:"size:1;default:1" json:"status"`                 // 1=active, 0=inactive
	Distributor string         `gorm:"size:100" json:"distributor"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	MedicationUnit *MedicationUnit  `gorm:"foreignKey:KodeSatuan;references:KodeSatuan" json:"medication_unit,omitempty"`
	MedicationType *MedicationType  `gorm:"foreignKey:KodeJenis;references:KodeJenis" json:"medication_type,omitempty"`
	WarehouseStock []WarehouseStock `gorm:"foreignKey:KodeBrng;references:KodeBrng" json:"warehouse_stock,omitempty"`
}

// TableName specifies the table name for Medication model
func (Medication) TableName() string {
	return "databarang"
}

// BeforeCreate hook for Medication model
func (m *Medication) BeforeCreate(tx *gorm.DB) error {
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Medication model
func (m *Medication) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now()
	return nil
}
