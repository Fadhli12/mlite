// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// LabRequest represents a laboratory test request (permintaan_lab table)
// This is the main lab order/request entity
type LabRequest struct {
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
	Keterangan    string         `gorm:"column:keterangan;size:200" json:"keterangan"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Registration *Registration    `gorm:"foreignKey:NoRawat;references:NoRawat" json:"registration,omitempty"`
	Examinations []LabExamination `gorm:"foreignKey:NoOrder;references:NoOrder" json:"examinations,omitempty"`
}

// TableName specifies the table name for LabRequest model
func (LabRequest) TableName() string {
	return "permintaan_lab"
}

// BeforeCreate hook for LabRequest model
func (l *LabRequest) BeforeCreate(tx *gorm.DB) error {
	l.CreatedAt = time.Now()
	l.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for LabRequest model
func (l *LabRequest) BeforeUpdate(tx *gorm.DB) error {
	l.UpdatedAt = time.Now()
	return nil
}

// LabExamination represents a lab examination type in a request (permintaan_pemeriksaan_lab table)
type LabExamination struct {
	NoOrder    string         `gorm:"primaryKey;column:noorder;size:15;not null" json:"no_order"`
	KdJenisPrw string         `gorm:"primaryKey;column:kd_jenis_prw;size:15;not null" json:"kd_jenis_prw"`
	Status     string         `gorm:"column:status;size:10;not null;default:'Ralan'" json:"status"` // Ralan, Ranap
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	LabServiceType *LabServiceType `gorm:"foreignKey:KdJenisPrw;references:KdJenisPrw" json:"lab_service_type,omitempty"`
}

// TableName specifies the table name for LabExamination model
func (LabExamination) TableName() string {
	return "permintaan_pemeriksaan_lab"
}

// BeforeCreate hook for LabExamination model
func (l *LabExamination) BeforeCreate(tx *gorm.DB) error {
	l.CreatedAt = time.Now()
	l.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for LabExamination model
func (l *LabExamination) BeforeUpdate(tx *gorm.DB) error {
	l.UpdatedAt = time.Now()
	return nil
}

// LabServiceType represents lab service/examination type (jns_perawatan_lab table)
type LabServiceType struct {
	KdJenisPrw           string         `gorm:"primaryKey;column:kd_jenis_prw;size:15;not null" json:"kd_jenis_prw"`
	NmPerawatan          string         `gorm:"column:nm_perawatan;size:80;not null" json:"nm_perawatan"`
	Kategori             string         `gorm:"column:kategori;size:30" json:"kategori"`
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

// TableName specifies the table name for LabServiceType model
func (LabServiceType) TableName() string {
	return "jns_perawatan_lab"
}

// BeforeCreate hook for LabServiceType model
func (l *LabServiceType) BeforeCreate(tx *gorm.DB) error {
	l.CreatedAt = time.Now()
	l.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for LabServiceType model
func (l *LabServiceType) BeforeUpdate(tx *gorm.DB) error {
	l.UpdatedAt = time.Now()
	return nil
}

// LabTemplate represents lab examination template (template_laboratorium table)
type LabTemplate struct {
	IDTemplate    string `gorm:"primaryKey;column:id_template;size:15;not null" json:"id_template"`
	KdJenisPrw    string `gorm:"column:kd_jenis_prw;size:15;not null;index" json:"kd_jenis_prw"`
	NmPemeriksaan string `gorm:"column:nm_pemeriksaan;size:100;not null" json:"nm_pemeriksaan"`
	Satuan        string `gorm:"column:satuan;size:20" json:"satuan"`
	// Reference ranges
	NilaiRujukanLD string `gorm:"column:nilai_rujukan_ld;size:200" json:"nilai_rujukan_ld"` // Laki-laki/Dewasa
	NilaiRujukanLP string `gorm:"column:nilai_rujukan_lp;size:200" json:"nilai_rujukan_lp"` // Laki-laki/Perempuan
	NilaiRujukanPD string `gorm:"column:nilai_rujukan_pd;size:200" json:"nilai_rujukan_pd"` // Perempuan/Dewasa
	NilaiRujukanPR string `gorm:"column:nilai_rujukan_pr;size:200" json:"nilai_rujukan_pr"` // Perempuan/Rawat
	NilaiRujukanAS string `gorm:"column:nilai_rujukan_as;size:200" json:"nilai_rujukan_as"` // Anak/Segment
	// Pricing fields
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
}

// TableName specifies the table name for LabTemplate model
func (LabTemplate) TableName() string {
	return "template_laboratorium"
}

// BeforeCreate hook for LabTemplate model
func (l *LabTemplate) BeforeCreate(tx *gorm.DB) error {
	l.CreatedAt = time.Now()
	l.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for LabTemplate model
func (l *LabTemplate) BeforeUpdate(tx *gorm.DB) error {
	l.UpdatedAt = time.Now()
	return nil
}

// LabRequestWithDetails represents a lab request with all related data
type LabRequestWithDetails struct {
	LabRequest
	Patient      *Patient                    `json:"patient,omitempty"`
	Doctor       *Doctor                     `json:"doctor,omitempty"`
	Examinations []LabExaminationWithDetails `json:"examinations,omitempty"`
	Results      []LabResultDetail           `json:"results,omitempty"`
}

// LabExaminationWithDetails represents a lab examination with service type details
type LabExaminationWithDetails struct {
	LabExamination
	LabServiceType *LabServiceType `json:"lab_service_type,omitempty"`
}
