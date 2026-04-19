// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Diagnosis represents a patient diagnosis entry (diagnosa_pasien table)
type Diagnosis struct {
	NoRawat    string         `gorm:"primaryKey;column:no_rawat;size:17;not null" json:"no_rawat"`
	KdPenyakit string         `gorm:"primaryKey;column:kd_penyakit;size:10;not null" json:"kd_penyakit"`
	Prioritas  int            `gorm:"column:prioritas;not null;default:1" json:"prioritas"`
	Status     string         `gorm:"column:status;size:10;not null;default:'Ralan'" json:"status"` // Ralan, Ranap
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Penyakit *Disease `gorm:"foreignKey:KdPenyakit;references:KdPenyakit" json:"penyakit,omitempty"`
}

// TableName specifies the table name for Diagnosis model
func (Diagnosis) TableName() string {
	return "diagnosa_pasien"
}

// BeforeCreate hook for Diagnosis model
func (d *Diagnosis) BeforeCreate(tx *gorm.DB) error {
	d.CreatedAt = time.Now()
	d.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Diagnosis model
func (d *Diagnosis) BeforeUpdate(tx *gorm.DB) error {
	d.UpdatedAt = time.Now()
	return nil
}

// Disease represents ICD-10 disease/illness (penyakit table)
type Disease struct {
	KdPenyakit string         `gorm:"primaryKey;column:kd_penyakit;size:10;not null" json:"kd_penyakit"`
	NmPenyakit string         `gorm:"column:nm_penyakit;size:100" json:"nm_penyakit"`
	Keterangan string         `gorm:"column:keterangan;size:200" json:"keterangan"`
	KdCiri     string         `gorm:"column:kd_ciri;size:2" json:"kd_ciri"`
	Status     string         `gorm:"column:status;size:1" json:"status"` // 1=Active, 0=Inactive
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for Disease model
func (Disease) TableName() string {
	return "penyakit"
}

// BeforeCreate hook for Disease model
func (d *Disease) BeforeCreate(tx *gorm.DB) error {
	d.CreatedAt = time.Now()
	d.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Disease model
func (d *Disease) BeforeUpdate(tx *gorm.DB) error {
	d.UpdatedAt = time.Now()
	return nil
}

// Procedure represents a patient procedure entry (prosedur_pasien table)
type Procedure struct {
	NoRawat   string         `gorm:"primaryKey;column:no_rawat;size:17;not null" json:"no_rawat"`
	Kode      string         `gorm:"primaryKey;column:kode;size:10;not null" json:"kode"` // ICD-9 code
	Prioritas int            `gorm:"column:prioritas;not null;default:1" json:"prioritas"`
	Status    string         `gorm:"column:status;size:10;not null;default:'Ralan'" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	ICD9 *ICD9 `gorm:"foreignKey:Kode;references:Kode" json:"icd9,omitempty"`
}

// TableName specifies the table name for Procedure model
func (Procedure) TableName() string {
	return "prosedur_pasien"
}

// BeforeCreate hook for Procedure model
func (p *Procedure) BeforeCreate(tx *gorm.DB) error {
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Procedure model
func (p *Procedure) BeforeUpdate(tx *gorm.DB) error {
	p.UpdatedAt = time.Now()
	return nil
}

// ICD9 represents ICD-9 procedure codes
type ICD9 struct {
	Kode             string         `gorm:"primaryKey;column:kode;size:10;not null" json:"kode"`
	DeskripsiSingkat string         `gorm:"column:deskripsi_singkat;size:200" json:"deskripsi_singkat"`
	DeskripsiPanjang string         `gorm:"column:deskripsi_panjang;size:500" json:"deskripsi_panjang"`
	Status           string         `gorm:"column:status;size:1" json:"status"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for ICD9 model
func (ICD9) TableName() string {
	return "icd9"
}

// BeforeCreate hook for ICD9 model
func (i *ICD9) BeforeCreate(tx *gorm.DB) error {
	i.CreatedAt = time.Now()
	i.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for ICD9 model
func (i *ICD9) BeforeUpdate(tx *gorm.DB) error {
	i.UpdatedAt = time.Now()
	return nil
}
