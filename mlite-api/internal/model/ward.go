// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Ward represents a hospital ward (Bangsal)
type Ward struct {
	KdBangsal string         `gorm:"primaryKey;size:5;not null" json:"kd_bangsal"`
	NmBangsal string         `gorm:"column:nm_bangsal;size:30" json:"nm_bangsal"`
	Status    string         `gorm:"size:1;default:1" json:"status"` // '0' = inactive, '1' = active
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Rooms []Room `gorm:"foreignKey:KdBangsal;references:KdBangsal" json:"rooms,omitempty"`
}

// TableName specifies the table name for Ward model
func (Ward) TableName() string {
	return "bangsal"
}

// BeforeCreate hook for Ward model
func (w *Ward) BeforeCreate(tx *gorm.DB) error {
	w.CreatedAt = time.Now()
	w.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Ward model
func (w *Ward) BeforeUpdate(tx *gorm.DB) error {
	w.UpdatedAt = time.Now()
	return nil
}
