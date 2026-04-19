// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// SEP (Surat Eligibilitas Peserta) represents BPJS eligibility letter for patient
// Corresponds to bridging_sep table
type SEP struct {
	NoSep          string         `gorm:"primaryKey;column:no_sep;size:40;not null" json:"no_sep"`
	NoRawat        string         `gorm:"column:no_rawat;size:17;index" json:"no_rawat"`
	TglSep         string         `gorm:"column:tglsep;size:10" json:"tglsep"`         // Format: YYYY-MM-DD
	TglRujukan     string         `gorm:"column:tglrujukan;size:10" json:"tglrujukan"` // Format: YYYY-MM-DD
	NoRujukan      string         `gorm:"column:no_rujukan;size:40" json:"no_rujukan"`
	KdPpkRujukan   string         `gorm:"column:kdppkrujukan;size:12" json:"kdppkrujukan"`
	NmPpkRujukan   string         `gorm:"column:nmppkrujukan;size:200" json:"nmppkrujukan"`
	KdPpkPelayanan string         `gorm:"column:kdppkpelayanan;size:12" json:"kdppkpelayanan"`
	NmPpkPelayanan string         `gorm:"column:nmppkpelayanan;size:200" json:"nmppkpelayanan"`
	JnsPelayanan   string         `gorm:"column:jnspelayanan;size:1" json:"jnspelayanan"` // 1=Inpatient, 2=Outpatient
	Catatan        string         `gorm:"column:catatan;size:100" json:"catatan"`
	DiagAwal       string         `gorm:"column:diagawal;size:10" json:"diagawal"`
	NmDiagAwal     string         `gorm:"column:nmdiagnosaawal;size:400" json:"nmdiagnosaawal"`
	KdPoliTujuan   string         `gorm:"column:kdpolitujuan;size:15" json:"kdpolitujuan"`
	NmPoliTujuan   string         `gorm:"column:nmpolitujuan;size:50" json:"nmpolitujuan"`
	KlsRawat       string         `gorm:"column:klsrawat;size:1" json:"klsrawat"` // 1, 2, 3
	KlsNaik        string         `gorm:"column:klsnaik;size:1" json:"klsnaik"`   // '', 1-7
	Pembiayaan     string         `gorm:"column:pembiayaan;size:1" json:"pembiayaan"`
	PjNaikKelas    string         `gorm:"column:pjnaikkelas;size:100" json:"pjnaikkelas"`
	Lakalantas     string         `gorm:"column:lakalantas;size:1" json:"lakalantas"` // 0, 1, 2, 3
	User           string         `gorm:"column:user;size:25" json:"user"`
	Nomr           string         `gorm:"column:nomr;size:15;index" json:"nomr"`
	NamaPasien     string         `gorm:"column:nama_pasien;size:100" json:"nama_pasien"`
	TanggalLahir   string         `gorm:"column:tanggal_lahir;size:10" json:"tanggal_lahir"` // Format: YYYY-MM-DD
	Peserta        string         `gorm:"column:peserta;size:100" json:"peserta"`
	Jkel           string         `gorm:"column:jkel;size:1" json:"jkel"` // L=Male, P=Female
	NoKartu        string         `gorm:"column:no_kartu;size:25;index" json:"no_kartu"`
	TglPulang      *time.Time     `gorm:"column:tglpulang" json:"tglpulang"`
	AsalRujukan    string         `gorm:"column:asal_rujukan;size:20" json:"asal_rujukan"` // 1. Faskes 1, 2. Faskes 2(RS)
	Eksekutif      string         `gorm:"column:eksekutif;size:10" json:"eksekutif"`       // 0. Tidak, 1.Ya
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Registration *Registration `gorm:"foreignKey:NoRawat;references:NoRawat" json:"registration,omitempty"`
	Referrals    []Referral    `gorm:"foreignKey:NoSep;references:NoSep" json:"referrals,omitempty"`
	PRB          *PRB          `gorm:"foreignKey:NoSep;references:NoSep" json:"prb,omitempty"`
}

// TableName specifies the table name for SEP model
func (SEP) TableName() string {
	return "bridging_sep"
}

// BeforeCreate hook for SEP model
func (s *SEP) BeforeCreate(tx *gorm.DB) error {
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for SEP model
func (s *SEP) BeforeUpdate(tx *gorm.DB) error {
	s.UpdatedAt = time.Now()
	return nil
}

// SEPWithDetails represents a SEP with related referral and PRB data
type SEPWithDetails struct {
	SEP
	Referrals []Referral `json:"referrals,omitempty"`
	PRB       *PRB       `json:"prb,omitempty"`
}

// SEPListQuery represents query parameters for listing SEPs
type SEPListQuery struct {
	Page         int    `form:"page,default=1"`
	PerPage      int    `form:"perPage,default=10"`
	Search       string `form:"search"`
	NoRawat      string `form:"no_rawat"`
	NoKartu      string `form:"no_kartu"`
	TglSepFrom   string `form:"tgl_sep_from"`
	TglSepTo     string `form:"tgl_sep_to"`
	JnsPelayanan string `form:"jnspelayanan"`
}

// SEPCreateRequest represents the request body for creating a SEP
type SEPCreateRequest struct {
	NoSep          string `json:"no_sep"` // Auto-generated if empty
	NoRawat        string `json:"no_rawat" binding:"required"`
	TglSep         string `json:"tglsep" binding:"required"`
	TglRujukan     string `json:"tglrujukan"`
	NoRujukan      string `json:"no_rujukan"`
	KdPpkRujukan   string `json:"kdppkrujukan"`
	NmPpkRujukan   string `json:"nmppkrujukan"`
	KdPpkPelayanan string `json:"kdppkpelayanan"`
	NmPpkPelayanan string `json:"nmppkpelayanan"`
	JnsPelayanan   string `json:"jnspelayanan" binding:"required"`
	Catatan        string `json:"catatan"`
	DiagAwal       string `json:"diagawal" binding:"required"`
	NmDiagAwal     string `json:"nmdiagnosaawal"`
	KdPoliTujuan   string `json:"kdpolitujuan"`
	NmPoliTujuan   string `json:"nmpolitujuan"`
	KlsRawat       string `json:"klsrawat"`
	KlsNaik        string `json:"klsnaik"`
	Pembiayaan     string `json:"pembiayaan"`
	PjNaikKelas    string `json:"pjnaikkelas"`
	Lakalantas     string `json:"lakalantas"`
	User           string `json:"user"`
	Nomr           string `json:"nomr"`
	NamaPasien     string `json:"nama_pasien"`
	TanggalLahir   string `json:"tanggal_lahir"`
	Peserta        string `json:"peserta"`
	Jkel           string `json:"jkel"`
	NoKartu        string `json:"no_kartu" binding:"required"`
	AsalRujukan    string `json:"asal_rujukan"`
	Eksekutif      string `json:"eksekutif"`
}

// SEPUpdateRequest represents the request body for updating a SEP
type SEPUpdateRequest struct {
	TglPulang   string `json:"tglpulang"` // Can be updated to close SEP
	Catatan     string `json:"catatan"`
	KlsRawat    string `json:"klsrawat"`
	KlsNaik     string `json:"klsnaik"`
	Pembiayaan  string `json:"pembiayaan"`
	PjNaikKelas string `json:"pjnaikkelas"`
}
