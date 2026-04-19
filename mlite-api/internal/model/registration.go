// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Registration (RegPeriksa) represents a patient registration/visit record
type Registration struct {
	NoReg         string         `gorm:"column:no_reg;size:8" json:"no_reg"`
	NoRawat       string         `gorm:"primaryKey;column:no_rawat;size:17;not null" json:"no_rawat"`
	TglRegistrasi string         `gorm:"column:tgl_registrasi;size:10" json:"tgl_registrasi"` // Format: YYYY-MM-DD
	JamReg        string         `gorm:"column:jam_reg;size:8" json:"jam_reg"`                // Format: HH:MM:SS
	KdDokter      string         `gorm:"column:kd_dokter;size:20;index" json:"kd_dokter"`
	NoRkmMedis    string         `gorm:"column:no_rkm_medis;size:15;index" json:"no_rkm_medis"`
	KdPoli        string         `gorm:"column:kd_poli;size:5;index" json:"kd_poli"`
	PJawab        string         `gorm:"column:p_jawab;size:100" json:"p_jawab"`
	AlmtPJ        string         `gorm:"column:almt_pj;size:200" json:"almt_pj"`
	HubunganPJ    string         `gorm:"column:hubunganpj;size:20" json:"hubunganpj"`
	BiayaReg      float64        `gorm:"column:biaya_reg" json:"biaya_reg"`
	Stts          string         `gorm:"column:stts;size:30" json:"stts"`                           // Belum, Sudah, Batal, Berkas Diterima, Dirujuk, Meninggal, Dirawat, Pulang Paksa
	SttsDaftar    string         `gorm:"column:stts_daftar;size:4;not null" json:"stts_daftar"`     // -, Lama, Baru
	StatusLanjut  string         `gorm:"column:status_lanjut;size:5;not null" json:"status_lanjut"` // Ralan, Ranap
	KdPj          string         `gorm:"column:kd_pj;size:3;not null;index" json:"kd_pj"`
	UmurDaftar    int            `gorm:"column:umurdaftar" json:"umurdaftar"`
	Sttsumur      string         `gorm:"column:sttsumur;size:2" json:"sttsumur"`                   // Th, Bl, Hr
	StatusBayar   string         `gorm:"column:status_bayar;size:20;not null" json:"status_bayar"` // Sudah Bayar, Belum Bayar
	StatusPoli    string         `gorm:"column:status_poli;size:4;not null" json:"status_poli"`    // Lama, Baru
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Doctor  *Doctor     `gorm:"foreignKey:KdDokter;references:KdDokter" json:"doctor,omitempty"`
	Patient *Patient    `gorm:"foreignKey:NoRkmMedis;references:NoRkmMedis" json:"patient,omitempty"`
	Poly    *Poliklinik `gorm:"foreignKey:KdPoli;references:KdPoli" json:"poliklinik,omitempty"`
	Payer   *Payer      `gorm:"foreignKey:KdPj;references:KdPj" json:"payer,omitempty"`
}

// TableName specifies the table name for Registration model
func (Registration) TableName() string {
	return "reg_periksa"
}

// BeforeCreate hook for Registration model
func (r *Registration) BeforeCreate(tx *gorm.DB) error {
	r.CreatedAt = time.Now()
	r.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Registration model
func (r *Registration) BeforeUpdate(tx *gorm.DB) error {
	r.UpdatedAt = time.Now()
	return nil
}
