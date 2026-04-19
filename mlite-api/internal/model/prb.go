// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// PRB (Program Rujuk Balik) represents BPJS referral back program data
// Corresponds to bpjs_prb table
type PRB struct {
	NoSep     string         `gorm:"primaryKey;column:no_sep;size:40;not null" json:"no_sep"`
	PRB       string         `gorm:"column:prb;size:50" json:"prb"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	SEP *SEP `gorm:"foreignKey:NoSep;references:NoSep" json:"sep,omitempty"`
}

// TableName specifies the table name for PRB model
func (PRB) TableName() string {
	return "bpjs_prb"
}

// BeforeCreate hook for PRB model
func (p *PRB) BeforeCreate(tx *gorm.DB) error {
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for PRB model
func (p *PRB) BeforeUpdate(tx *gorm.DB) error {
	p.UpdatedAt = time.Now()
	return nil
}

// PRBCreateRequest represents the request body for creating/updating PRB
type PRBCreateRequest struct {
	NoSep string `json:"no_sep" binding:"required"`
	PRB   string `json:"prb" binding:"required"`
}

// PRBUpdateRequest represents the request body for updating PRB
type PRBUpdateRequest struct {
	PRB string `json:"prb" binding:"required"`
}
