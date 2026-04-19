// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Referral represents BPJS referral (Rujukan) data
// Corresponds to bridging_rujukan_bpjs table
type Referral struct {
	NoRujukan           string         `gorm:"primaryKey;column:no_rujukan;size:40;not null" json:"no_rujukan"`
	NoSep               string         `gorm:"column:no_sep;size:40;index" json:"no_sep"`
	TglRujukan          string         `gorm:"column:tglRujukan;size:10" json:"tglRujukan"`                            // Format: YYYY-MM-DD
	TglRencanaKunjungan string         `gorm:"column:tglRencanaKunjungan;size:10;not null" json:"tglRencanaKunjungan"` // Format: YYYY-MM-DD
	PpkDirujuk          string         `gorm:"column:ppkDirujuk;size:20" json:"ppkDirujuk"`
	NmPpkDirujuk        string         `gorm:"column:nm_ppkDirujuk;size:100" json:"nm_ppkDirujuk"`
	JnsPelayanan        string         `gorm:"column:jnsPelayanan;size:1" json:"jnsPelayanan"` // 1=Inpatient, 2=Outpatient
	Catatan             string         `gorm:"column:catatan;size:200" json:"catatan"`
	DiagRujukan         string         `gorm:"column:diagRujukan;size:10" json:"diagRujukan"`
	NamaDiagRujukan     string         `gorm:"column:nama_diagRujukan;size:400" json:"nama_diagRujukan"`
	TipeRujukan         string         `gorm:"column:tipeRujukan;size:20" json:"tipeRujukan"` // 0. Penuh, 1. Partial, 2. Rujuk Balik
	PoliRujukan         string         `gorm:"column:poliRujukan;size:15" json:"poliRujukan"`
	NamaPoliRujukan     string         `gorm:"column:nama_poliRujukan;size:50" json:"nama_poliRujukan"`
	User                string         `gorm:"column:user;size:25" json:"user"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
	DeletedAt           gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	SEP *SEP `gorm:"foreignKey:NoSep;references:NoSep" json:"sep,omitempty"`
}

// TableName specifies the table name for Referral model
func (Referral) TableName() string {
	return "bridging_rujukan_bpjs"
}

// BeforeCreate hook for Referral model
func (r *Referral) BeforeCreate(tx *gorm.DB) error {
	r.CreatedAt = time.Now()
	r.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Referral model
func (r *Referral) BeforeUpdate(tx *gorm.DB) error {
	r.UpdatedAt = time.Now()
	return nil
}

// ReferralListQuery represents query parameters for listing referrals
type ReferralListQuery struct {
	Page           int    `form:"page,default=1"`
	PerPage        int    `form:"perPage,default=10"`
	Search         string `form:"search"`
	NoSep          string `form:"no_sep"`
	TglRujukanFrom string `form:"tgl_rujukan_from"`
	TglRujukanTo   string `form:"tgl_rujukan_to"`
	JnsPelayanan   string `form:"jnspelayanan"`
	TipeRujukan    string `form:"tipe_rujukan"`
}

// ReferralCreateRequest represents the request body for creating a referral
type ReferralCreateRequest struct {
	NoSep               string `json:"no_sep" binding:"required"`
	TglRujukan          string `json:"tglRujukan"`
	TglRencanaKunjungan string `json:"tglRencanaKunjungan" binding:"required"`
	PpkDirujuk          string `json:"ppkDirujuk"`
	NmPpkDirujuk        string `json:"nm_ppkDirujuk"`
	JnsPelayanan        string `json:"jnsPelayanan" binding:"required"`
	Catatan             string `json:"catatan"`
	DiagRujukan         string `json:"diagRujukan" binding:"required"`
	NamaDiagRujukan     string `json:"nama_diagRujukan"`
	TipeRujukan         string `json:"tipeRujukan" binding:"required"`
	PoliRujukan         string `json:"poliRujukan"`
	NamaPoliRujukan     string `json:"nama_poliRujukan"`
	User                string `json:"user"`
}

// ReferralUpdateRequest represents the request body for updating a referral
type ReferralUpdateRequest struct {
	TglRencanaKunjungan string `json:"tglRencanaKunjungan"`
	Catatan             string `json:"catatan"`
}
