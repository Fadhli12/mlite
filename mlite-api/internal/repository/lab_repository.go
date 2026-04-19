// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// LabRepository defines the interface for lab request data operations
type LabRepository interface {
	// Create creates a new lab request (permintaan_lab)
	Create(ctx context.Context, request *model.LabRequest) error

	// GetByNoOrder retrieves a lab request by order number
	GetByNoOrder(ctx context.Context, noOrder string) (*model.LabRequest, error)

	// GetByNoRawat retrieves lab requests by visit number (no_rawat)
	GetByNoRawat(ctx context.Context, noRawat string) ([]model.LabRequest, error)

	// GetByNoRawatWithDetails retrieves a lab request with full details by visit number
	GetByNoRawatWithDetails(ctx context.Context, noRawat string) (*model.LabRequestWithDetails, error)

	// Update updates an existing lab request
	Update(ctx context.Context, request *model.LabRequest) error

	// Delete soft-deletes a lab request
	Delete(ctx context.Context, noOrder string) error

	// List retrieves lab requests with pagination and filters
	List(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo, status string) ([]model.LabRequest, int64, error)

	// ExistsByNoOrder checks if a lab request exists
	ExistsByNoOrder(ctx context.Context, noOrder string) (bool, error)

	// Count counts lab requests matching optional filters
	Count(ctx context.Context, noRawat string) (int64, error)

	// CreateExamination creates a new lab examination entry
	CreateExamination(ctx context.Context, exam *model.LabExamination) error

	// GetExaminationsByNoOrder retrieves examinations for a lab request
	GetExaminationsByNoOrder(ctx context.Context, noOrder string) ([]model.LabExamination, error)

	// DeleteExamination deletes a lab examination
	DeleteExamination(ctx context.Context, noOrder, kdJenisPrw string) error
}

// LabResultRepository defines the interface for lab result data operations
type LabResultRepository interface {
	// Create creates a new lab result (periksa_lab)
	Create(ctx context.Context, result *model.LabResult) error

	// GetByNoRawat retrieves lab results by visit number
	GetByNoRawat(ctx context.Context, noRawat string) ([]model.LabResult, error)

	// GetByNoRawatWithDetails retrieves lab results with details by visit number
	GetByNoRawatWithDetails(ctx context.Context, noRawat string) ([]model.LabResultWithDetails, error)

	// GetByID retrieves a single lab result by composite key
	GetByID(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) (*model.LabResult, error)

	// Update updates an existing lab result
	Update(ctx context.Context, result *model.LabResult) error

	// Delete soft-deletes a lab result
	Delete(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) error

	// List retrieves lab results with pagination and filters
	List(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo string) ([]model.LabResult, int64, error)

	// CreateDetail creates a new lab result detail entry
	CreateDetail(ctx context.Context, detail *model.LabResultDetail) error

	// GetDetailsByNoRawat retrieves lab result details by visit number
	GetDetailsByNoRawat(ctx context.Context, noRawat string) ([]model.LabResultDetail, error)

	// GetDetailsByResult retrieves lab result details for a specific result
	GetDetailsByResult(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) ([]model.LabResultDetail, error)

	// UpdateDetail updates a lab result detail
	UpdateDetail(ctx context.Context, detail *model.LabResultDetail) error

	// DeleteDetail deletes a lab result detail
	DeleteDetail(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw, idTemplate string) error
}

// LabServiceTypeRepository defines the interface for lab service type data operations
type LabServiceTypeRepository interface {
	// GetAll retrieves all active lab service types
	GetAll(ctx context.Context) ([]model.LabServiceType, error)

	// GetByKdJenisPrw retrieves a lab service type by code
	GetByKdJenisPrw(ctx context.Context, kdJenisPrw string) (*model.LabServiceType, error)

	// Search searches lab service types by name or code
	Search(ctx context.Context, query string, limit int) ([]model.LabServiceType, error)
}

// LabTemplateRepository defines the interface for lab template data operations
type LabTemplateRepository interface {
	// GetAll retrieves all active lab templates
	GetAll(ctx context.Context) ([]model.LabTemplate, error)

	// GetByIDTemplate retrieves a lab template by ID
	GetByIDTemplate(ctx context.Context, idTemplate string) (*model.LabTemplate, error)

	// GetByKdJenisPrw retrieves lab templates by service type code
	GetByKdJenisPrw(ctx context.Context, kdJenisPrw string) ([]model.LabTemplate, error)

	// Search searches lab templates by examination name
	Search(ctx context.Context, query string, limit int) ([]model.LabTemplate, error)
}
