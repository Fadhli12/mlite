// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// RadiologyRequest represents a radiology test request (permintaan_radiologi table)
// This is the main radiology order/request entity
type RadiologyRequest struct {
	NoOrder       string         `gorm:"primaryKey;column:noorder;size:15;not null" json:"no_order"`
	NoRawat       string         `gorm:"column:no_rawat;size:17;not null;index" json:"no_rawat"`
	TglPermintaan string         `gorm:"column:tgl_permintaan;size:10;not null" json:"tgl_permintaan"` // Format: YYYY-MM-DD
	JamPermintaan string         `gorm:"column:jam_permintaan;size:8;not null" json:"jam_permintaan"`  // Format: HH:MM:SS
	TglSampel     string         `gorm:"column:tgl_sampel;size:10" json:"tgl_sampel"`
	JamSampel     string         `gorm:"column:jam_sampel;size:8" json:"jam_sampel"`
	TglHasil      string         `gorm:"column:tgl_hasil;size:10" json:"tgl_hasil"`
	JamHasil      string         `gorm:"column:jam_hasil;size:8" json:"jam_hasil"`
	DokterPerujuk string         `gorm:"column:dokter_perujuk;size:20;not null;index" json:"dokter_perujuk"`
	NIP           string         `gorm:"column:nip;size:20;index" json:"nip"`
	Status        string         `gorm:"column:status;size:10;not null;default:'Belum'" json:"status"` // Belum, Siap, Selesai
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Registration *Registration       `gorm:"foreignKey:NoRawat;references:NoRawat" json:"registration,omitempty"`
	Examinations []RadiologyExamItem `gorm:"foreignKey:NoOrder;references:NoOrder" json:"examinations,omitempty"`
}

// TableName specifies the table name for RadiologyRequest model
func (RadiologyRequest) TableName() string {
	return "permintaan_radiologi"
}

// BeforeCreate hook for RadiologyRequest model
func (r *RadiologyRequest) BeforeCreate(tx *gorm.DB) error {
	r.CreatedAt = time.Now()
	r.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for RadiologyRequest model
func (r *RadiologyRequest) BeforeUpdate(tx *gorm.DB) error {
	r.UpdatedAt = time.Now()
	return nil
}

// RadiologyExamItem represents a radiology examination item in a request (permintaan_pemeriksaan_radiologi table)
type RadiologyExamItem struct {
	NoOrder    string         `gorm:"primaryKey;column:noorder;size:15;not null" json:"no_order"`
	KdJenisPrw string         `gorm:"primaryKey;column:kd_jenis_prw;size:15;not null" json:"kd_jenis_prw"`
	Status     string         `gorm:"column:status;size:10;not null;default:'Ralan'" json:"status"` // Ralan, Ranap
	SttsBayar  string         `gorm:"column:stts_bayar;size:30" json:"stts_bayar"`
	KdPj       string         `gorm:"column:kd_pj;size:5;index" json:"kd_pj"`
	Class      string         `gorm:"column:class;size:10" json:"class"` // Renamed from 'kelas' (reserved in SQLite)
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	RadiologyServiceType *RadiologyServiceType `gorm:"foreignKey:KdJenisPrw;references:KdJenisPrw" json:"radiology_service_type,omitempty"`
}

// TableName specifies the table name for RadiologyExamItem model
func (RadiologyExamItem) TableName() string {
	return "permintaan_pemeriksaan_radiologi"
}

// BeforeCreate hook for RadiologyExamItem model
func (r *RadiologyExamItem) BeforeCreate(tx *gorm.DB) error {
	r.CreatedAt = time.Now()
	r.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for RadiologyExamItem model
func (r *RadiologyExamItem) BeforeUpdate(tx *gorm.DB) error {
	r.UpdatedAt = time.Now()
	return nil
}

// RadiologyServiceType represents radiology service/examination type (jns_perawatan_radiologi table)
type RadiologyServiceType struct {
	KdJenisPrw           string         `gorm:"primaryKey;column:kd_jenis_prw;size:15;not null" json:"kd_jenis_prw"`
	NmPerawatan          string         `gorm:"column:nm_perawatan;size:80;not null" json:"nm_perawatan"`
	BagianRS             float64        `gorm:"column:bagian_rs" json:"bagian_rs"`
	BHP                  float64        `gorm:"column:bhp" json:"bhp"`
	TarifPerujuk         float64        `gorm:"column:tarif_perujuk" json:"tarif_perujuk"`
	TarifTindakanDokter  float64        `gorm:"column:tarif_tindakan_dokter" json:"tarif_tindakan_dokter"`
	TarifTindakanPetugas float64        `gorm:"column:tarif_tindakan_petugas" json:"tarif_tindakan_petugas"`
	KSO                  float64        `gorm:"column:kso" json:"kso"`
	Menejemen            float64        `gorm:"column:menejemen" json:"menejemen"`
	TotalByr             float64        `gorm:"column:total_byr" json:"total_byr"`
	Status               string         `gorm:"column:status;size:1;default:'1'" json:"status"` // 1=Active, 0=Inactive
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for RadiologyServiceType model
func (RadiologyServiceType) TableName() string {
	return "jns_perawatan_radiologi"
}

// BeforeCreate hook for RadiologyServiceType model
func (r *RadiologyServiceType) BeforeCreate(tx *gorm.DB) error {
	r.CreatedAt = time.Now()
	r.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for RadiologyServiceType model
func (r *RadiologyServiceType) BeforeUpdate(tx *gorm.DB) error {
	r.UpdatedAt = time.Now()
	return nil
}

// RadiologyRequestWithDetails represents a radiology request with all related data
type RadiologyRequestWithDetails struct {
	RadiologyRequest
	Patient      *Patient                       `json:"patient,omitempty"`
	Doctor       *Doctor                        `json:"doctor,omitempty"`
	Examinations []RadiologyExamItemWithDetails `json:"examinations,omitempty"`
	Results      []RadiologyResultWithImages    `json:"results,omitempty"`
}

// RadiologyExamItemWithDetails represents a radiology examination with service type details
type RadiologyExamItemWithDetails struct {
	RadiologyExamItem
	RadiologyServiceType *RadiologyServiceType `json:"radiology_service_type,omitempty"`
}
