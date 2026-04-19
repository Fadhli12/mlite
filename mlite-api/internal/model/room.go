// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Room represents a hospital room (Kamar)
type Room struct {
	KdKamar    string         `gorm:"primaryKey;size:15;not null" json:"kd_kamar"`
	KdBangsal  string         `gorm:"column:kd_bangsal;size:5;index" json:"kd_bangsal"`
	NmKamar    string         `gorm:"column:nm_kamar;size:30" json:"nm_kamar"`
	Kelas      string         `gorm:"size:10" json:"kelas"`                                 // Room class (I, II, III, VIP, etc.)
	Kapasitas  int            `gorm:"default:1" json:"kapasitas"`                           // Room capacity
	Status     string         `gorm:"size:10;default:'KOSONG'" json:"status"`               // 'KOSONG' = empty, 'ISI' = occupied
	StatusData string         `gorm:"column:statusdata;size:1;default:1" json:"statusdata"` // '0' = inactive, '1' = active
	TrfKamar   float64        `gorm:"type:decimal(15,2)" json:"trf_kamar"`                  // Room rate/tariff
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Ward        *Ward           `gorm:"foreignKey:KdBangsal;references:KdBangsal" json:"ward,omitempty"`
	Occupancies []RoomOccupancy `gorm:"foreignKey:KdKamar;references:KdKamar" json:"occupancies,omitempty"`
}

// TableName specifies the table name for Room model
func (Room) TableName() string {
	return "kamar"
}

// BeforeCreate hook for Room model
func (r *Room) BeforeCreate(tx *gorm.DB) error {
	r.CreatedAt = time.Now()
	r.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Room model
func (r *Room) BeforeUpdate(tx *gorm.DB) error {
	r.UpdatedAt = time.Now()
	return nil
}
