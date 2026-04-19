// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Patient represents a patient in the system
type Patient struct {
	NoRkmMedis       string         `gorm:"primaryKey;size:15;not null" json:"no_rkm_medis"`
	NmPasien         string         `gorm:"size:100" json:"nm_pasien"`
	NoKTP            string         `gorm:"column:no_ktp;size:20" json:"no_ktp"`
	JK               string         `gorm:"size:1" json:"jk"` // L=Male, P=Female
	TmpLahir         string         `gorm:"column:tmp_lahir;size:100" json:"tmp_lahir"`
	TglLahir         string         `gorm:"column:tgl_lahir;size:10" json:"tgl_lahir"` // Format: YYYY-MM-DD
	NmIbu            string         `gorm:"column:nm_ibu;size:100" json:"nm_ibu"`
	Alamat           string         `gorm:"size:255" json:"alamat"`
	GolDarah         string         `gorm:"column:gol_darah;size:5" json:"gol_darah"`
	Pekerjaan        string         `gorm:"size:50" json:"pekerjaan"`
	SttsNikah        string         `gorm:"column:stts_nikah;size:20" json:"stts_nikah"` // BELUM MENIKAH, MENIKAH, JANDA, DUDHA, JOMBLO
	Agama            string         `gorm:"size:20" json:"agama"`                        // ISLAM, KRISTEN, PROTESTAN, HINDU, BUDHA, KONGHUCU, KEPERCAYAAN
	TglDaftar        string         `gorm:"column:tgl_daftar;size:10" json:"tgl_daftar"` // Format: YYYY-MM-DD
	NoTlp            string         `gorm:"column:no_tlp;size:20" json:"no_tlp"`
	Umur             string         `gorm:"size:20" json:"umur"`     // Age string like "20 Th 5 Bl 3 Hr"
	Pnd              string         `gorm:"size:20" json:"pnd"`      // Education level
	Keluarga         string         `gorm:"size:20" json:"keluarga"` // AYAH, IBU, ISTRI, SUAMI, SAUDARA, ANAK
	NamaKeluarga     string         `gorm:"column:namakeluarga;size:100" json:"nama_keluarga"`
	KdPj             string         `gorm:"column:kd_pj;size:5;index" json:"kd_pj"` // Payer code
	NoPeserta        string         `gorm:"column:no_peserta;size:30" json:"no_peserta"`
	KdKel            string         `gorm:"column:kd_kel;size:10" json:"kd_kel"`
	KdKec            string         `gorm:"column:kd_kec;size:10" json:"kd_kec"`
	KdKab            string         `gorm:"column:kd_kab;size:10" json:"kd_kab"`
	KdProp           string         `gorm:"column:kd_prop;size:10" json:"kd_prop"`
	PekerjaanPJ      string         `gorm:"column:pekerjaanpj;size:50" json:"pekerjaanpj"`
	AlamatPJ         string         `gorm:"column:alamatpj;size:255" json:"alamatpj"`
	KelurahanPJ      string         `gorm:"column:kelurahanpj;size:100" json:"kelurahanpj"`
	KecamatanPJ      string         `gorm:"column:kecamatanpj;size:100" json:"kecamatanpj"`
	KabupatenPJ      string         `gorm:"column:kabupatenpj;size:100" json:"kabupatenpj"`
	PropinsiPJ       string         `gorm:"column:propinsipj;size:100" json:"propinsipj"`
	PerusahaanPasien string         `gorm:"column:perusahaan_pasien;size:100" json:"perusahaan_pasien"`
	SukuBangsa       string         `gorm:"column:suku_bangsa;size:50" json:"suku_bangsa"`
	BahasaPasien     string         `gorm:"column:bahasa_pasien;size:50" json:"bahasa_pasien"`
	CacatFisik       string         `gorm:"column:cacat_fisik;size:50" json:"cacat_fisik"`
	Email            string         `gorm:"size:100" json:"email"`
	NIP              string         `gorm:"column:nip;size:30" json:"nip"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Payer    *Payer    `gorm:"foreignKey:KdPj;references:KdPj" json:"payer,omitempty"`
	Province *Province `gorm:"foreignKey:KdProp;references:KdProp" json:"province,omitempty"`
	Regency  *Regency  `gorm:"foreignKey:KdKab;references:KdKab" json:"regency,omitempty"`
	District *District `gorm:"foreignKey:KdKec;references:KdKec" json:"district,omitempty"`
	Village  *Village  `gorm:"foreignKey:KdKel;references:KdKel" json:"village,omitempty"`
}

// TableName specifies the table name for Patient model
func (Patient) TableName() string {
	return "pasien"
}

// BeforeCreate hook for Patient model
func (p *Patient) BeforeCreate(tx *gorm.DB) error {
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for Patient model
func (p *Patient) BeforeUpdate(tx *gorm.DB) error {
	p.UpdatedAt = time.Now()
	return nil
}
