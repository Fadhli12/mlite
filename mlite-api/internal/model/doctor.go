// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Doctor (Dokter) represents a doctor in the system
type Doctor struct {
	KdDokter     string         `gorm:"primaryKey;column:kd_dokter;size:20;not null" json:"kd_dokter"`
	NmDokter     string         `gorm:"column:nm_dokter;size:50" json:"nm_dokter"`
	JK           string         `gorm:"column:jk;size:1" json:"jk"` // L=Male, P=Female
	TmpLahir     string         `gorm:"column:tmp_lahir;size:20" json:"tmp_lahir"`
	TglLahir     string         `gorm:"column:tgl_lahir;size:10" json:"tgl_lahir"` // Format: YYYY-MM-DD
	GolDrh       string         `gorm:"column:gol_drh;size:2" json:"gol_drh"`      // A, B, O, AB, -
	Agama        string         `gorm:"column:agama;size:12" json:"agama"`
	AlmtTgl      string         `gorm:"column:almt_tgl;size:60" json:"almt_tgl"`
	NoTelp       string         `gorm:"column:no_telp;size:13" json:"no_telp"`
	SttsNikah    string         `gorm:"column:stts_nikah;size:20" json:"stts_nikah"` // BELUM MENIKAH, MENIKAH, JANDA, DUDHA, JOMBLO
	KdSps        string         `gorm:"column:kd_sps;size:5;index" json:"kd_sps"`
	Alumni       string         `gorm:"column:alumni;size:60" json:"alumni"`
	NoIjnPraktek string         `gorm:"column:no_ijn_praktek;size:120" json:"no_ijn_praktek"`
	Status       string         `gorm:"column:status;size:1;not null" json:"status"` // 0=inactive, 1=active
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Specialist *Specialist `gorm:"foreignKey:KdSps;references:KdSps" json:"specialist,omitempty"`
}

// TableName specifies the table name for Doctor model
func (Doctor) TableName() string {
	return "dokter"
}

// BeforeCreate hook for Doctor model
func (d *Doctor) BeforeCreate(tx *gorm.DB) error {
	d.CreatedAt = time.Now()
	d.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Doctor model
func (d *Doctor) BeforeUpdate(tx *gorm.DB) error {
	d.UpdatedAt = time.Now()
	return nil
}
