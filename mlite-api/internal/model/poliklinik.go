// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Poliklinik represents a polyclinic department in the hospital
type Poliklinik struct {
	KdPoli         string         `gorm:"primaryKey;column:kd_poli;size:5;not null" json:"kd_poli"`
	NmPoli         string         `gorm:"column:nm_poli;size:50" json:"nm_poli"`
	Registrasi     float64        `gorm:"column:registrasi" json:"registrasi"`
	RegistrasiLama float64        `gorm:"column:registrasilama" json:"registrasilama"`
	Status         string         `gorm:"column:status;size:1;not null" json:"status"` // 0=inactive, 1=active
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for Poliklinik model
func (Poliklinik) TableName() string {
	return "poliklinik"
}

// BeforeCreate hook for Poliklinik model
func (p *Poliklinik) BeforeCreate(tx *gorm.DB) error {
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Poliklinik model
func (p *Poliklinik) BeforeUpdate(tx *gorm.DB) error {
	p.UpdatedAt = time.Now()
	return nil
}
