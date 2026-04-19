// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// RegistrationRepository defines the interface for registration data operations
type RegistrationRepository interface {
	// Create creates a new registration
	Create(ctx context.Context, registration *model.Registration) error

	// GetByNoRawat retrieves a registration by visit number (no_rawat)
	GetByNoRawat(ctx context.Context, noRawat string) (*model.Registration, error)

	// GetByNoReg retrieves registrations by registration number (no_reg)
	GetByNoReg(ctx context.Context, noReg string) ([]model.Registration, error)

	// Update updates an existing registration
	Update(ctx context.Context, registration *model.Registration) error

	// Delete soft-deletes a registration
	Delete(ctx context.Context, noRawat string) error

	// Restore restores a soft-deleted registration
	Restore(ctx context.Context, noRawat string) error

	// HardDelete permanently deletes a registration
	HardDelete(ctx context.Context, noRawat string) error

	// List retrieves registrations with pagination and filters
	List(ctx context.Context, page, perPage int, date, kdPoli, kdDokter string) ([]model.Registration, int64, error)

	// ExistsByNoRawat checks if a registration exists by visit number
	ExistsByNoRawat(ctx context.Context, noRawat string) (bool, error)

	// Count counts all registrations matching optional filter criteria
	Count(ctx context.Context, date, kdPoli string) (int64, error)

	// GenerateNoRawat generates a new visit number
	GenerateNoRawat(ctx context.Context) (string, error)
}

// DoctorRepository defines the interface for doctor data operations
type DoctorRepository interface {
	// GetAll retrieves all active doctors
	GetAll(ctx context.Context) ([]model.Doctor, error)

	// GetByKdDokter retrieves a doctor by code
	GetByKdDokter(ctx context.Context, kdDokter string) (*model.Doctor, error)

	// List retrieves doctors with pagination and search
	List(ctx context.Context, page, perPage int, search string) ([]model.Doctor, int64, error)
}

// PoliklinikRepository defines the interface for polyclinic data operations
type PoliklinikRepository interface {
	// GetAll retrieves all active polyclinics
	GetAll(ctx context.Context) ([]model.Poliklinik, error)

	// GetByKdPoli retrieves a polyclinic by code
	GetByKdPoli(ctx context.Context, kdPoli string) (*model.Poliklinik, error)

	// List retrieves polyclinics with pagination and search
	List(ctx context.Context, page, perPage int, search string) ([]model.Poliklinik, int64, error)
}

// SpecialistRepository defines the interface for specialist data operations
type SpecialistRepository interface {
	// GetAll retrieves all specialists
	GetAll(ctx context.Context) ([]model.Specialist, error)

	// GetByKdSps retrieves a specialist by code
	GetByKdSps(ctx context.Context, kdSps string) (*model.Specialist, error)

	// List retrieves specialists with pagination and search
	List(ctx context.Context, page, perPage int, search string) ([]model.Specialist, int64, error)
}
