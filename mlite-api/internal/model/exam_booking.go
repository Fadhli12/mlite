// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// ExamBooking (BookingPeriksa) represents a patient exam booking record
type ExamBooking struct {
	NoBooking      string         `gorm:"column:no_booking;size:17;primaryKey;not null" json:"no_booking"`
	Tanggal        string         `gorm:"column:tanggal;size:10" json:"tanggal"` // Format: YYYY-MM-DD
	Nama           string         `gorm:"column:nama;size:40" json:"nama"`
	Alamat         string         `gorm:"column:alamat;size:200" json:"alamat"`
	NoTelp         string         `gorm:"column:no_telp;size:40" json:"no_telp"`
	Email          string         `gorm:"column:email;size:50" json:"email"`
	KdPoli         string         `gorm:"column:kd_poli;size:5;index" json:"kd_poli"`
	TambahanPesan  string         `gorm:"column:tambahan_pesan;size:400" json:"tambahan_pesan"`
	Status         string         `gorm:"column:status;size:20;not null;default:'Belum Dibalas'" json:"status"` // Diterima, Ditolak, Belum Dibalas
	TanggalBooking time.Time      `gorm:"column:tanggal_booking;not null" json:"tanggal_booking"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Poli *Poliklinik `gorm:"foreignKey:KdPoli;references:KdPoli" json:"poliklinik,omitempty"`
}

// TableName specifies the table name for ExamBooking model
func (ExamBooking) TableName() string {
	return "booking_periksa"
}

// BeforeCreate hook for ExamBooking model
func (e *ExamBooking) BeforeCreate(tx *gorm.DB) error {
	e.CreatedAt = time.Now()
	e.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for ExamBooking model
func (e *ExamBooking) BeforeUpdate(tx *gorm.DB) error {
	e.UpdatedAt = time.Now()
	return nil
}

// ExamBookingBalasan represents a response to exam booking
type ExamBookingBalasan struct {
	NoBooking string    `gorm:"column:no_booking;size:17;primaryKey;not null" json:"no_booking"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relations
	Booking *ExamBooking `gorm:"foreignKey:NoBooking;references:NoBooking" json:"booking,omitempty"`
}

// TableName specifies the table name for ExamBookingBalasan model
func (ExamBookingBalasan) TableName() string {
	return "booking_periksa_balasan"
}

// ExamBookingDiterima represents accepted exam booking
type ExamBookingDiterima struct {
	NoBooking  string         `gorm:"column:no_booking;size:17;primaryKey;not null" json:"no_booking"`
	NoRkmMedis string         `gorm:"column:no_rkm_medis;size:15" json:"no_rkm_medis"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Booking *ExamBooking `gorm:"foreignKey:NoBooking;references:NoBooking" json:"booking,omitempty"`
	Patient *Patient     `gorm:"foreignKey:NoRkmMedis;references:NoRkmMedis" json:"patient,omitempty"`
}

// TableName specifies the table name for ExamBookingDiterima model
func (ExamBookingDiterima) TableName() string {
	return "booking_periksa_diterima"
}
