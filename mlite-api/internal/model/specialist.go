// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Specialist (Spesialis) represents a medical specialist type
type Specialist struct {
	KdSps     string         `gorm:"primaryKey;column:kd_sps;size:5;not null" json:"kd_sps"`
	NmSps     string         `gorm:"column:nm_sps;size:30" json:"nm_sps"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for Specialist model
func (Specialist) TableName() string {
	return "spesialis"
}

// BeforeCreate hook for Specialist model
func (s *Specialist) BeforeCreate(tx *gorm.DB) error {
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Specialist model
func (s *Specialist) BeforeUpdate(tx *gorm.DB) error {
	s.UpdatedAt = time.Now()
	return nil
}
