// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Warehouse represents a pharmacy warehouse/storage location (bangsal table)
type Warehouse struct {
	KdBangsal   string         `gorm:"primaryKey;column:kd_bangsal;size:5;not null" json:"kd_bangsal"`
	NmBangsal   string         `gorm:"column:nm_bangsal;size:50" json:"nm_bangsal"`
	KdFasilitas string         `gorm:"column:kd_fasilitas;size:5" json:"kd_fasilitas"`
	Status      string         `gorm:"size:1;default:1" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Stock []WarehouseStock `gorm:"foreignKey:KdBangsal;references:KdBangsal" json:"stock,omitempty"`
}

// TableName specifies the table name for Warehouse model
func (Warehouse) TableName() string {
	return "bangsal"
}

// BeforeCreate hook for Warehouse model
func (w *Warehouse) BeforeCreate(tx *gorm.DB) error {
	w.CreatedAt = time.Now()
	w.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Warehouse model
func (w *Warehouse) BeforeUpdate(tx *gorm.DB) error {
	w.UpdatedAt = time.Now()
	return nil
}

// WarehouseStock represents medication stock in a warehouse (gudangbarang table)
type WarehouseStock struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	KodeBrng  string         `gorm:"column:kode_brng;size:15;not null;index" json:"kode_brng"`
	KdBangsal string         `gorm:"column:kd_bangsal;size:5;not null;index" json:"kd_bangsal"`
	Stok      float64        `gorm:"type:decimal(10,2);default:0" json:"stok"`
	NoBatch   string         `gorm:"column:no_batch;size:20" json:"no_batch"`
	NoFaktur  string         `gorm:"column:no_faktur;size:30" json:"no_faktur"`
	ExpDate   *time.Time     `gorm:"column:exp_date" json:"exp_date"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Medication *Medication `gorm:"foreignKey:KodeBrng;references:KodeBrng" json:"medication,omitempty"`
	Warehouse  *Warehouse  `gorm:"foreignKey:KdBangsal;references:KdBangsal" json:"warehouse,omitempty"`
}

// TableName specifies the table name for WarehouseStock model
func (WarehouseStock) TableName() string {
	return "gudangbarang"
}

// BeforeCreate hook for WarehouseStock model
func (w *WarehouseStock) BeforeCreate(tx *gorm.DB) error {
	w.CreatedAt = time.Now()
	w.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for WarehouseStock model
func (w *WarehouseStock) BeforeUpdate(tx *gorm.DB) error {
	w.UpdatedAt = time.Now()
	return nil
}
