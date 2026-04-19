// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// OperationBooking (BookingOperasi) represents a surgery operation booking
type OperationBooking struct {
	NoRawat    string         `gorm:"column:no_rawat;size:17;index" json:"no_rawat"`
	KodePaket  string         `gorm:"column:kode_paket;size:15;index" json:"kode_paket"`
	Tanggal    string         `gorm:"column:tanggal;size:10" json:"tanggal"`        // Format: YYYY-MM-DD
	JamMulai   string         `gorm:"column:jam_mulai;size:8" json:"jam_mulai"`     // Format: HH:MM:SS
	JamSelesai string         `gorm:"column:jam_selesai;size:8" json:"jam_selesai"` // Format: HH:MM:SS
	Status     string         `gorm:"column:status;size:20" json:"status"`          // Menunggu, Proses Operasi, Selesai
	KdDokter   string         `gorm:"column:kd_dokter;size:20;index" json:"kd_dokter"`
	KdRuangOK  string         `gorm:"column:kd_ruang_ok;size:3;not null;index" json:"kd_ruang_ok"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations - defined via foreign key references
	// Registration *Registration - optional relation
	// Doctor *Doctor - optional relation
}

// TableName specifies the table name for OperationBooking model
func (OperationBooking) TableName() string {
	return "booking_operasi"
}

// BeforeCreate hook for OperationBooking model
func (o *OperationBooking) BeforeCreate(tx *gorm.DB) error {
	o.CreatedAt = time.Now()
	o.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for OperationBooking model
func (o *OperationBooking) BeforeUpdate(tx *gorm.DB) error {
	o.UpdatedAt = time.Now()
	return nil
}
