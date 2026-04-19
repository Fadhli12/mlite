// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Payment represents a payment transaction for a patient visit (TBayar)
// This tracks actual payments made against patient debts
type Payment struct {
	ID          uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	NoBayar     string         `gorm:"column:no_bayar;size:30;not null;uniqueIndex" json:"no_bayar"`
	TglBayar    string         `gorm:"column:tgl_bayar;size:10;not null;index" json:"tgl_bayar"` // Format: YYYY-MM-DD
	JamBayar    string         `gorm:"column:jam_bayar;size:8;not null" json:"jam_bayar"`        // Format: HH:MM:SS
	NoRawat     string         `gorm:"column:no_rawat;size:17;not null;index" json:"no_rawat"`
	Metode      string         `gorm:"column:metode;size:20;not null" json:"metode"` // cash, debit, credit, transfer, qris
	JumlahBayar float64        `gorm:"column:jumlah_bayar;type:decimal(15,2);not null" json:"jumlah_bayar"`
	Keterangan  string         `gorm:"column:keterangan;size:255" json:"keterangan"`
	PyNama      string         `gorm:"column:py_nama;size:100" json:"py_nama"`     // Payer name (if different from patient)
	PyAlamat    string         `gorm:"column:py_alamat;size:255" json:"py_alamat"` // Payer address
	PyNoHP      string         `gorm:"column:py_no_hp;size:20" json:"py_no_hp"`    // Payer phone
	Nip         string         `gorm:"column:nip;size:20" json:"nip"`              // Cashier/processor NIP
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	PatientDebt  *PatientDebt  `gorm:"foreignKey:NoRawat;references:NoRawat" json:"patient_debt,omitempty"`
	Registration *Registration `gorm:"foreignKey:NoRawat;references:NoRawat" json:"registration,omitempty"`
}

// TableName specifies the table name for Payment model
func (Payment) TableName() string {
	return "mlite_payment"
}

// BeforeCreate hook for Payment model
func (p *Payment) BeforeCreate(tx *gorm.DB) error {
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Payment model
func (p *Payment) BeforeUpdate(tx *gorm.DB) error {
	p.UpdatedAt = time.Now()
	return nil
}

// PaymentMethod constants
const (
	PaymentMethodCash     = "cash"
	PaymentMethodDebit    = "debit"
	PaymentMethodCredit   = "credit"
	PaymentMethodTransfer = "transfer"
	PaymentMethodQRIS     = "qris"
)

// IsValidMethod checks if the payment method is valid
func IsValidMethod(method string) bool {
	switch method {
	case PaymentMethodCash, PaymentMethodDebit, PaymentMethodCredit, PaymentMethodTransfer, PaymentMethodQRIS:
		return true
	default:
		return false
	}
}

// GenerateNoBayar generates a payment number based on timestamp
func GenerateNoBayar(prefix string) string {
	return prefix + "." + time.Now().Format("02.01.2006.15.04.05")
}
