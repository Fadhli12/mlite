// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// PatientRepository defines the interface for patient data operations
type PatientRepository interface {
	// Create creates a new patient
	Create(ctx context.Context, patient *model.Patient) error

	// GetByNoRkmMedis retrieves a patient by medical record number
	GetByNoRkmMedis(ctx context.Context, noRkmMedis string) (*model.Patient, error)

	// Update updates an existing patient
	Update(ctx context.Context, patient *model.Patient) error

	// Delete soft-deletes a patient
	Delete(ctx context.Context, noRkmMedis string) error

	// Restore restores a soft-deleted patient
	Restore(ctx context.Context, noRkmMedis string) error

	// HardDelete permanently deletes a patient
	HardDelete(ctx context.Context, noRkmMedis string) error

	// List retrieves patients with pagination, search, and filters
	List(ctx context.Context, page, perPage int, search, kdPj, tglDaftarFrom, tglDaftarTo string) ([]model.Patient, int64, error)

	// ExistsByNoRkmMedis checks if a patient exists by medical record number
	ExistsByNoRkmMedis(ctx context.Context, noRkmMedis string) (bool, error)

	// Count counts all patients matching optional search criteria
	Count(ctx context.Context, search string) (int64, error)

	// GenerateNoRkmMedis generates a new medical record number
	GenerateNoRkmMedis(ctx context.Context) (string, error)
}

// PayerRepository defines the interface for payer data operations
type PayerRepository interface {
	// GetAll retrieves all active payers
	GetAll(ctx context.Context) ([]model.Payer, error)

	// GetByKdPj retrieves a payer by code
	GetByKdPj(ctx context.Context, kdPj string) (*model.Payer, error)
}
