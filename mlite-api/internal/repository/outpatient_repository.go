// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// OutpatientRepository defines the interface for outpatient record data operations
type OutpatientRepository interface {
	// Create creates a new outpatient record (pemeriksaan_ralan)
	Create(ctx context.Context, record *model.OutpatientRecord) error

	// GetByNoRawat retrieves outpatient records by visit number (no_rawat)
	GetByNoRawat(ctx context.Context, noRawat string) ([]model.OutpatientRecord, error)

	// GetByNoRawatWithDetails retrieves outpatient records with diagnoses and procedures
	GetByNoRawatWithDetails(ctx context.Context, noRawat string) (*model.OutpatientRecordWithDetails, error)

	// GetByID retrieves a single outpatient record by composite key
	GetByID(ctx context.Context, noRawat, tglPerawatan, jamRawat string) (*model.OutpatientRecord, error)

	// Update updates an existing outpatient record
	Update(ctx context.Context, record *model.OutpatientRecord) error

	// Delete soft-deletes an outpatient record
	Delete(ctx context.Context, noRawat, tglPerawatan, jamRawat string) error

	// Restore restores a soft-deleted outpatient record
	Restore(ctx context.Context, noRawat, tglPerawatan, jamRawat string) error

	// HardDelete permanently deletes an outpatient record
	HardDelete(ctx context.Context, noRawat, tglPerawatan, jamRawat string) error

	// List retrieves outpatient records with pagination and filters
	List(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo string) ([]model.OutpatientRecord, int64, error)

	// ExistsByID checks if an outpatient record exists
	ExistsByID(ctx context.Context, noRawat, tglPerawatan, jamRawat string) (bool, error)

	// Count counts all outpatient records matching optional filters
	Count(ctx context.Context, noRawat string) (int64, error)
}

// DiagnosisRepository defines the interface for diagnosis data operations
type DiagnosisRepository interface {
	// Create creates a new diagnosis for a patient visit
	Create(ctx context.Context, diagnosis *model.Diagnosis) error

	// GetByNoRawat retrieves all diagnoses for a visit
	GetByNoRawat(ctx context.Context, noRawat string) ([]model.Diagnosis, error)

	// GetByNoRawatWithDetails retrieves diagnoses with disease details
	GetByNoRawatWithDetails(ctx context.Context, noRawat string) ([]model.Diagnosis, error)

	// Update updates an existing diagnosis
	Update(ctx context.Context, diagnosis *model.Diagnosis) error

	// Delete soft-deletes a diagnosis
	Delete(ctx context.Context, noRawat, kdPenyakit string) error

	// HardDelete permanently deletes a diagnosis
	HardDelete(ctx context.Context, noRawat, kdPenyakit string) error

	// Exists checks if a diagnosis exists
	Exists(ctx context.Context, noRawat, kdPenyakit string) (bool, error)

	// GetPrimaryDiagnosis retrieves the primary (prioritas=1) diagnosis for a visit
	GetPrimaryDiagnosis(ctx context.Context, noRawat string) (*model.Diagnosis, error)
}

// ProcedureRepository defines the interface for procedure data operations
type ProcedureRepository interface {
	// Create creates a new procedure for a patient visit
	Create(ctx context.Context, procedure *model.Procedure) error

	// GetByNoRawat retrieves all procedures for a visit
	GetByNoRawat(ctx context.Context, noRawat string) ([]model.Procedure, error)

	// Update updates an existing procedure
	Update(ctx context.Context, procedure *model.Procedure) error

	// Delete soft-deletes a procedure
	Delete(ctx context.Context, noRawat, kode string) error

	// HardDelete permanently deletes a procedure
	HardDelete(ctx context.Context, noRawat, kode string) error

	// Exists checks if a procedure exists
	Exists(ctx context.Context, noRawat, kode string) (bool, error)
}

// DiseaseRepository defines the interface for disease (ICD-10) data operations
type DiseaseRepository interface {
	// GetAll retrieves all active diseases
	GetAll(ctx context.Context) ([]model.Disease, error)

	// GetByKdPenyakit retrieves a disease by code
	GetByKdPenyakit(ctx context.Context, kdPenyakit string) (*model.Disease, error)

	// Search searches diseases by name or code
	Search(ctx context.Context, query string, limit int) ([]model.Disease, error)
}
