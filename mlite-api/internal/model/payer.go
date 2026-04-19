// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// Payer represents a payment guarantor/penjamin
type Payer struct {
	KdPj      string         `gorm:"primaryKey;size:5;not null" json:"kd_pj"`
	NmPj      string         `gorm:"column:nm_pj;size:100" json:"nm_pj"`
	Status    string         `gorm:"size:1;default:1" json:"status"` // 1=active, 0=inactive
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for Payer model
func (Payer) TableName() string {
	return "penjab"
}

// Province represents a province (propinsi)
type Province struct {
	KdProp    string         `gorm:"primaryKey;size:10;not null" json:"kd_prop"`
	NmProp    string         `gorm:"column:nm_prop;size:100" json:"nm_prop"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for Province model
func (Province) TableName() string {
	return "propinsi"
}

// Regency represents a regency/city (kabupaten)
type Regency struct {
	KdKab     string         `gorm:"primaryKey;size:10;not null" json:"kd_kab"`
	NmKab     string         `gorm:"column:nm_kab;size:100" json:"nm_kab"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for Regency model
func (Regency) TableName() string {
	return "kabupaten"
}

// District represents a district (kecamatan)
type District struct {
	KdKec     string         `gorm:"primaryKey;size:10;not null" json:"kd_kec"`
	NmKec     string         `gorm:"column:nm_kec;size:100" json:"nm_kec"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for District model
func (District) TableName() string {
	return "kecamatan"
}

// Village represents a village (kelurahan)
type Village struct {
	KdKel     string         `gorm:"primaryKey;size:10;not null" json:"kd_kel"`
	NmKel     string         `gorm:"column:nm_kel;size:100" json:"nm_kel"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name for Village model
func (Village) TableName() string {
	return "kelurahan"
}
