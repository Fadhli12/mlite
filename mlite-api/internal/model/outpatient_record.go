// Package model provides database models for mLITE API
package model

import (
	"time"

	"gorm.io/gorm"
)

// OutpatientRecord represents an outpatient examination record (pemeriksaan_ralan table)
// This is the SOAP (Subjective, Objective, Assessment, Plan) record for outpatient care
type OutpatientRecord struct {
	NoRawat      string         `gorm:"primaryKey;column:no_rawat;size:17;not null" json:"no_rawat"`
	TglPerawatan string         `gorm:"primaryKey;column:tgl_perawatan;size:10;not null" json:"tgl_perawatan"` // Format: YYYY-MM-DD
	JamRawat     string         `gorm:"primaryKey;column:jam_rawat;size:8;not null" json:"jam_rawat"`          // Format: HH:MM:SS
	SuhuTubuh    string         `gorm:"column:suhu_tubuh;size:5" json:"suhu_tubuh"`                            // Temperature in Celsius
	Tensi        string         `gorm:"column:tensi;size:8;not null" json:"tensi"`                             // Blood pressure (e.g., "120/80")
	Nadi         string         `gorm:"column:nadi;size:3" json:"nadi"`                                        // Pulse rate
	Respirasi    string         `gorm:"column:respirasi;size:3" json:"respirasi"`                              // Respiratory rate
	Tinggi       string         `gorm:"column:tinggi;size:5" json:"tinggi"`                                    // Height in cm
	Berat        string         `gorm:"column:berat;size:5" json:"berat"`                                      // Weight in kg
	Spo2         string         `gorm:"column:spo2;size:3;not null" json:"spo2"`                               // Oxygen saturation
	GCS          string         `gorm:"column:gcs;size:10" json:"gcs"`                                         // Glasgow Coma Scale
	Kesadaran    string         `gorm:"column:kesadaran;size:20;not null" json:"kesadaran"`                    // Compos Mentis, Somnolence, Sopor, Coma
	Keluhan      string         `gorm:"column:keluhan;size:2000" json:"keluhan"`                               // Subjective - Chief complaint
	Pemeriksaan  string         `gorm:"column:pemeriksaan;size:2000" json:"pemeriksaan"`                       // Objective - Physical examination
	Alergi       string         `gorm:"column:alergi;size:50" json:"alergi"`
	LingkarPerut string         `gorm:"column:lingkar_perut;size:5" json:"lingkar_perut"`
	RTL          string         `gorm:"column:rtl;size:2000;not null" json:"rtl"` // Assessment - Diagnosis/Plan
	Penilaian    string         `gorm:"column:penilaian;size:2000;not null" json:"penilaian"`
	Instruksi    string         `gorm:"column:instruksi;size:2000;not null" json:"instruksi"` // Plan - Instructions
	Evaluasi     string         `gorm:"column:evaluasi;size:2000;not null" json:"evaluasi"`   // Evaluation
	NIP          string         `gorm:"column:nip;size:20;not null;index" json:"nip"`         // Staff ID
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Registration *Registration `gorm:"foreignKey:NoRawat;references:NoRawat" json:"registration,omitempty"`
}

// TableName specifies the table name for OutpatientRecord model
func (OutpatientRecord) TableName() string {
	return "pemeriksaan_ralan"
}

// BeforeCreate hook for OutpatientRecord model
func (o *OutpatientRecord) BeforeCreate(tx *gorm.DB) error {
	o.CreatedAt = time.Now()
	o.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate hook for OutpatientRecord model
func (o *OutpatientRecord) BeforeUpdate(tx *gorm.DB) error {
	o.UpdatedAt = time.Now()
	return nil
}

// OutpatientRecordWithDetails represents an outpatient record with related data
type OutpatientRecordWithDetails struct {
	OutpatientRecord
	Diagnoses  []DiagnosisWithDisease `json:"diagnoses,omitempty"`
	Procedures []ProcedureWithICD9    `json:"procedures,omitempty"`
}

// DiagnosisWithDisease represents a diagnosis with disease details
type DiagnosisWithDisease struct {
	Diagnosis
	Penyakit *Disease `json:"penyakit,omitempty"`
}

// ProcedureWithICD9 represents a procedure with ICD-9 details
type ProcedureWithICD9 struct {
	Procedure
	ICD9 *ICD9 `json:"icd9,omitempty"`
}
