// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// PatientDebt represents a patient debt/billing record (Piutang)
// This tracks amounts owed by patients for medical services
type PatientDebt struct {
	ID            uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	NoRawat       string         `gorm:"column:no_rawat;size:17;not null;uniqueIndex:idx_debt_rawat;index" json:"no_rawat"`
	NoRkmMedis    string         `gorm:"column:no_rkm_medis;size:15;not null;index" json:"no_rkm_medis"`
	TglBilling    string         `gorm:"column:tgl_billing;size:10;not null;index" json:"tgl_billing"` // Format: YYYY-MM-DD
	JamBilling    string         `gorm:"column:jam_billing;size:8;not null" json:"jam_billing"`        // Format: HH:MM:SS
	KdBilling     string         `gorm:"column:kd_billing;size:30;not null;uniqueIndex" json:"kd_billing"`
	JumlahTagihan float64        `gorm:"column:jumlah_tagihan;type:decimal(15,2);not null" json:"jumlah_tagihan"`
	JumlahBayar   float64        `gorm:"column:jumlah_bayar;type:decimal(15,2);default:0" json:"jumlah_bayar"`
	JumlahHutang  float64        `gorm:"column:jumlah_hutang;type:decimal(15,2);default:0" json:"jumlah_hutang"`
	Status        string         `gorm:"column:status;size:20;not null;default:'Belum';index" json:"status"` // Belum, Sebagian, Lunas
	TglDatang     string         `gorm:"column:tgl_datang;size:10" json:"tgl_datang"`                        // When patient arrived
	TglPulang     string         `gorm:"column:tgl_pulang;size:10" json:"tgl_pulang"`                        // When patient left
	Catatan       string         `gorm:"column:catatan;size:255" json:"catatan"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Patient      *Patient      `gorm:"foreignKey:NoRkmMedis;references:NoRkmMedis" json:"patient,omitempty"`
	Registration *Registration `gorm:"foreignKey:NoRawat;references:NoRawat" json:"registration,omitempty"`
}

// TableName specifies the table name for PatientDebt model
func (PatientDebt) TableName() string {
	return "mlite_patient_debt"
}

// BeforeCreate hook for PatientDebt model
func (d *PatientDebt) BeforeCreate(tx *gorm.DB) error {
	d.CreatedAt = time.Now()
	d.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for PatientDebt model
func (d *PatientDebt) BeforeUpdate(tx *gorm.DB) error {
	d.UpdatedAt = time.Now()
	return nil
}

// CalculateOutstanding calculates the remaining debt amount
func (d *PatientDebt) CalculateOutstanding() float64 {
	return d.JumlahTagihan - d.JumlahBayar
}

// UpdateStatus updates the debt status based on payment progress
func (d *PatientDebt) UpdateStatus() {
	outstanding := d.CalculateOutstanding()
	if outstanding <= 0 {
		d.Status = "Lunas"
		d.JumlahHutang = 0
	} else if d.JumlahBayar > 0 {
		d.Status = "Sebagian"
		d.JumlahHutang = outstanding
	} else {
		d.Status = "Belum"
		d.JumlahHutang = d.JumlahTagihan
	}
}
