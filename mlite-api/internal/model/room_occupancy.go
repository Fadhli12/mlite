// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// RoomOccupancy represents inpatient room occupancy (KamarInap)
type RoomOccupancy struct {
	NoRawat       string         `gorm:"primaryKey;size:17;not null" json:"no_rawat"`
	KdKamar       string         `gorm:"size:15;index" json:"kd_kamar"`
	TrfKamar      float64        `gorm:"type:decimal(15,2)" json:"trf_kamar"`                       // Room rate
	Lama          int            `gorm:"default:0" json:"lama"`                                     // Duration in days
	TglMasuk      string         `gorm:"column:tgl_masuk;size:10" json:"tgl_masuk"`                 // Admission date YYYY-MM-DD
	JamMasuk      string         `gorm:"column:jam_masuk;size:8" json:"jam_masuk"`                  // Admission time HH:MM:SS
	TtlBiaya      float64        `gorm:"column:ttl_biaya;type:decimal(15,2)" json:"ttl_biaya"`      // Total cost
	TglKeluar     *string        `gorm:"column:tgl_keluar;size:10" json:"tgl_keluar,omitempty"`     // Discharge date
	JamKeluar     *string        `gorm:"column:jam_keluar;size:8" json:"jam_keluar,omitempty"`      // Discharge time
	DiagnosaAwal  string         `gorm:"column:diagnosa_awal;size:200" json:"diagnosa_awal"`        // Initial diagnosis
	DiagnosaAkhir string         `gorm:"column:diagnosa_akhir;size:200" json:"diagnosa_akhir"`      // Final diagnosis
	SttsPulang    string         `gorm:"column:stts_pulang;size:50;default:'-'" json:"stts_pulang"` // Discharge status
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Room    *Room        `gorm:"foreignKey:KdKamar;references:KdKamar" json:"room,omitempty"`
	Doctors []RoomDoctor `gorm:"foreignKey:NoRawat;references:NoRawat" json:"doctors,omitempty"`
}

// TableName specifies the table name for RoomOccupancy model
func (RoomOccupancy) TableName() string {
	return "kamar_inap"
}

// BeforeCreate hook for RoomOccupancy model
func (ro *RoomOccupancy) BeforeCreate(tx *gorm.DB) error {
	ro.CreatedAt = time.Now()
	ro.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for RoomOccupancy model
func (ro *RoomOccupancy) BeforeUpdate(tx *gorm.DB) error {
	ro.UpdatedAt = time.Now()
	return nil
}

// RoomDoctor represents attending doctor for inpatient (DPJP Ranap)
type RoomDoctor struct {
	NoRawat  string    `gorm:"primaryKey;size:17;not null" json:"no_rawat"`
	KdDokter string    `gorm:"primaryKey;size:20;not null" json:"kd_dokter"`
	AddedAt  time.Time `gorm:"column:added_at;autoCreateTime" json:"added_at"`

	// Relations
	Doctor *Doctor `gorm:"foreignKey:KdDokter;references:KdDokter" json:"doctor,omitempty"`
}

// TableName specifies the table name for RoomDoctor model
func (RoomDoctor) TableName() string {
	return "dpjp_ranap"
}

// Discharge status constants
const (
	StatusPulangSehat                 = "Sehat"
	StatusPulangRujuk                 = "Rujuk"
	StatusPulangAPS                   = "APS"
	StatusPulangMeninggal             = "Meninggal"
	StatusPulangSembuh                = "Sembuh"
	StatusPulangMembaik               = "Membaik"
	StatusPulangPulangPaksa           = "Pulang Paksa"
	StatusPulangPindahKamar           = "Pindah Kamar"
	StatusPulangStatusBelumLengkap    = "Status Belum Lengkap"
	StatusPulangAtasPersetujuanDokter = "Atas Persetujuan Dokter"
	StatusPulangAtasPermintaanSendiri = "Atas Permintaan Sendiri"
	StatusPulangLainLain              = "Lain-lain"
	StatusPulangBelum                 = "-" // Still admitted
)
