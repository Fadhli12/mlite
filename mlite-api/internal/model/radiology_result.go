// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// RadiologyResult represents a radiology examination billing record (periksa_radiologi table)
// This tracks the examination order and billing information
type RadiologyResult struct {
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
	Proyeksi             string         `gorm:"column:proyeksi;size:100" json:"proyeksi"`
	KV                   string         `gorm:"column:kV;size:20" json:"kv"` // Renamed from 'kV' to 'KV' for Go convention
	MAS                  string         `gorm:"column:mAS;size:20" json:"mas"`
	FFD                  string         `gorm:"column:FFD;size:20" json:"ffd"`
	BSF                  string         `gorm:"column:BSF;size:20" json:"bsf"`
	Inak                 string         `gorm:"column:inak;size:20" json:"inak"`
	JmlPenyinaran        string         `gorm:"column:jml_penyinaran;size:20" json:"jml_penyinaran"`
	Dosis                string         `gorm:"column:dosis;size:20" json:"dosis"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	RadiologyServiceType *RadiologyServiceType `gorm:"foreignKey:KdJenisPrw;references:KdJenisPrw" json:"radiology_service_type,omitempty"`
}

// TableName specifies the table name for RadiologyResult model
func (RadiologyResult) TableName() string {
	return "periksa_radiologi"
}

// BeforeCreate hook for RadiologyResult model
func (r *RadiologyResult) BeforeCreate(tx *gorm.DB) error {
	r.CreatedAt = time.Now()
	r.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for RadiologyResult model
func (r *RadiologyResult) BeforeUpdate(tx *gorm.DB) error {
	r.UpdatedAt = time.Now()
	return nil
}

// RadiologyFinding represents radiology findings/results (hasil_radiologi table)
// This contains the radiologist's report and conclusions
type RadiologyFinding struct {
	ID         uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	NoRawat    string         `gorm:"column:no_rawat;size:17;not null;index" json:"no_rawat"`
	TglPeriksa string         `gorm:"column:tgl_periksa;size:10;not null;index" json:"tgl_periksa"` // Format: YYYY-MM-DD
	Jam        string         `gorm:"column:jam;size:8;not null;index" json:"jam"`                  // Format: HH:MM:SS
	Hasil      string         `gorm:"column:hasil;type:text" json:"hasil"`                          // Radiologist's findings/conclusions
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for RadiologyFinding model
func (RadiologyFinding) TableName() string {
	return "hasil_radiologi"
}

// BeforeCreate hook for RadiologyFinding model
func (r *RadiologyFinding) BeforeCreate(tx *gorm.DB) error {
	r.CreatedAt = time.Now()
	r.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for RadiologyFinding model
func (r *RadiologyFinding) BeforeUpdate(tx *gorm.DB) error {
	r.UpdatedAt = time.Now()
	return nil
}

// RadiologyImage represents radiology images (gambar_radiologi table)
// This stores the paths to X-ray, CT scan, MRI images, etc.
type RadiologyImage struct {
	ID         uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	NoRawat    string         `gorm:"column:no_rawat;size:17;not null;index" json:"no_rawat"`
	TglPeriksa string         `gorm:"column:tgl_periksa;size:10;not null;index" json:"tgl_periksa"` // Format: YYYY-MM-DD
	Jam        string         `gorm:"column:jam;size:8;not null;index" json:"jam"`                  // Format: HH:MM:SS
	Gambar     string         `gorm:"column:gambar;size:200;not null" json:"gambar"`                // Image file path/URL
	Keterangan string         `gorm:"column:keterangan;size:200" json:"keterangan"`                 // Image description
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for RadiologyImage model
func (RadiologyImage) TableName() string {
	return "gambar_radiologi"
}

// BeforeCreate hook for RadiologyImage model
func (r *RadiologyImage) BeforeCreate(tx *gorm.DB) error {
	r.CreatedAt = time.Now()
	r.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for RadiologyImage model
func (r *RadiologyImage) BeforeUpdate(tx *gorm.DB) error {
	r.UpdatedAt = time.Now()
	return nil
}

// RadiologyResultWithImages represents a radiology result with images and findings
type RadiologyResultWithImages struct {
	RadiologyResult
	Finding *RadiologyFinding `json:"finding,omitempty"`
	Images  []RadiologyImage  `json:"images,omitempty"`
}

// RadiologyResultWithDetails represents a radiology result with all related details
type RadiologyResultWithDetails struct {
	RadiologyResult
	Details []RadiologyImage `json:"details,omitempty"`
}
