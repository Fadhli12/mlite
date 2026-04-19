// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// LabResult represents a lab examination billing record (periksa_lab table)
// This tracks the examination order and billing information
type LabResult struct {
	NoRawat              string         `gorm:"primaryKey;column:no_rawat;size:17;not null" json:"no_rawat"`
	TglPeriksa           string         `gorm:"primaryKey;column:tgl_periksa;size:10;not null" json:"tgl_periksa"` // Format: YYYY-MM-DD
	Jam                  string         `gorm:"primaryKey;column:jam;size:8;not null" json:"jam"`                  // Format: HH:MM:SS
	KdJenisPrw           string         `gorm:"primaryKey;column:kd_jenis_prw;size:15;not null" json:"kd_jenis_prw"`
	NIP                  string         `gorm:"column:nip;size:20;index" json:"nip"`
	DokterPerujuk        string         `gorm:"column:dokter_perujuk;size:20;index" json:"dokter_perujuk"`
	KdDokter             string         `gorm:"column:kd_dokter;size:20;index" json:"kd_dokter"`
	BagianRS             float64        `gorm:"column:bagian_rs" json:"bagian_rs"`
	BHP                  float64        `gorm:"column:bhp" json:"bhp"`
	TarifPerujuk         float64        `gorm:"column:tarif_perujuk" json:"tarif_perujuk"`
	TarifTindakanDokter  float64        `gorm:"column:tarif_tindakan_dokter" json:"tarif_tindakan_dokter"`
	TarifTindakanPetugas float64        `gorm:"column:tarif_tindakan_petugas" json:"tarif_tindakan_petugas"`
	KSO                  float64        `gorm:"column:kso" json:"kso"`
	Menejemen            float64        `gorm:"column:menejemen" json:"menejemen"`
	Biaya                float64        `gorm:"column:biaya" json:"biaya"`
	Status               string         `gorm:"column:status;size:10;not null;default:'Ralan'" json:"status"` // Ralan, Ranap
	Kategori             string         `gorm:"column:kategori;size:5" json:"kategori"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	LabServiceType *LabServiceType `gorm:"foreignKey:KdJenisPrw;references:KdJenisPrw" json:"lab_service_type,omitempty"`
}

// TableName specifies the table name for LabResult model
func (LabResult) TableName() string {
	return "periksa_lab"
}

// BeforeCreate hook for LabResult model
func (l *LabResult) BeforeCreate(tx *gorm.DB) error {
	l.CreatedAt = time.Now()
	l.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for LabResult model
func (l *LabResult) BeforeUpdate(tx *gorm.DB) error {
	l.UpdatedAt = time.Now()
	return nil
}

// LabResultDetail represents individual lab test result values (detail_periksa_lab table)
// This contains the actual test values for each parameter
type LabResultDetail struct {
	NoRawat       string         `gorm:"primaryKey;column:no_rawat;size:17;not null" json:"no_rawat"`
	KdJenisPrw    string         `gorm:"primaryKey;column:kd_jenis_prw;size:15;not null" json:"kd_jenis_prw"`
	TglPeriksa    string         `gorm:"primaryKey;column:tgl_periksa;size:10;not null" json:"tgl_periksa"` // Format: YYYY-MM-DD
	Jam           string         `gorm:"primaryKey;column:jam;size:8;not null" json:"jam"`                  // Format: HH:MM:SS
	IDTemplate    string         `gorm:"primaryKey;column:id_template;size:15;not null" json:"id_template"`
	Nilai         string         `gorm:"column:nilai;size:30" json:"nilai"`                  // Actual test value
	NilaiRujukan  string         `gorm:"column:nilai_rujukan;size:200" json:"nilai_rujukan"` // Reference range
	Keterangan    string         `gorm:"column:keterangan;size:200" json:"keterangan"`       // Additional notes
	BagianRS      float64        `gorm:"column:bagian_rs" json:"bagian_rs"`
	BHP           float64        `gorm:"column:bhp" json:"bhp"`
	BagianPerujuk float64        `gorm:"column:bagian_perujuk" json:"bagian_perujuk"`
	BagianDokter  float64        `gorm:"column:bagian_dokter" json:"bagian_dokter"`
	BagianLaborat float64        `gorm:"column:bagian_laborat" json:"bagian_laborat"`
	KSO           float64        `gorm:"column:kso" json:"kso"`
	Menejemen     float64        `gorm:"column:menejemen" json:"menejemen"`
	BiayaItem     float64        `gorm:"column:biaya_item" json:"biaya_item"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Template *LabTemplate `gorm:"foreignKey:IDTemplate;references:IDTemplate" json:"template,omitempty"`
}

// TableName specifies the table name for LabResultDetail model
func (LabResultDetail) TableName() string {
	return "detail_periksa_lab"
}

// BeforeCreate hook for LabResultDetail model
func (l *LabResultDetail) BeforeCreate(tx *gorm.DB) error {
	l.CreatedAt = time.Now()
	l.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for LabResultDetail model
func (l *LabResultDetail) BeforeUpdate(tx *gorm.DB) error {
	l.UpdatedAt = time.Now()
	return nil
}

// LabResultWithDetails represents a lab result with all related details
type LabResultWithDetails struct {
	LabResult
	Details []LabResultDetailWithTemplate `json:"details,omitempty"`
}

// LabResultDetailWithTemplate represents a lab result detail with template info
type LabResultDetailWithTemplate struct {
	LabResultDetail
	Template *LabTemplate `json:"template,omitempty"`
}
