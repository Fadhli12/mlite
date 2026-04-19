// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// RadiologyRepository defines the interface for radiology request data operations
type RadiologyRepository interface {
	// Create creates a new radiology request (permintaan_radiologi)
	Create(ctx context.Context, request *model.RadiologyRequest) error

	// GetByNoOrder retrieves a radiology request by order number
	GetByNoOrder(ctx context.Context, noOrder string) (*model.RadiologyRequest, error)

	// GetByNoRawat retrieves radiology requests by visit number (no_rawat)
	GetByNoRawat(ctx context.Context, noRawat string) ([]model.RadiologyRequest, error)

	// GetByNoRawatWithDetails retrieves a radiology request with full details by visit number
	GetByNoRawatWithDetails(ctx context.Context, noRawat string) (*model.RadiologyRequestWithDetails, error)

	// Update updates an existing radiology request
	Update(ctx context.Context, request *model.RadiologyRequest) error

	// Delete soft-deletes a radiology request
	Delete(ctx context.Context, noOrder string) error

	// List retrieves radiology requests with pagination and filters
	List(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo, status string) ([]model.RadiologyRequest, int64, error)

	// ExistsByNoOrder checks if a radiology request exists
	ExistsByNoOrder(ctx context.Context, noOrder string) (bool, error)

	// Count counts radiology requests matching optional filters
	Count(ctx context.Context, noRawat string) (int64, error)

	// CreateExamItem creates a new radiology examination item entry
	CreateExamItem(ctx context.Context, item *model.RadiologyExamItem) error

	// GetExamItemsByNoOrder retrieves examination items for a radiology request
	GetExamItemsByNoOrder(ctx context.Context, noOrder string) ([]model.RadiologyExamItem, error)

	// DeleteExamItem deletes a radiology examination item
	DeleteExamItem(ctx context.Context, noOrder, kdJenisPrw string) error
}

// RadiologyResultRepository defines the interface for radiology result data operations
type RadiologyResultRepository interface {
	// Create creates a new radiology result (periksa_radiologi)
	Create(ctx context.Context, result *model.RadiologyResult) error

	// GetByNoRawat retrieves radiology results by visit number
	GetByNoRawat(ctx context.Context, noRawat string) ([]model.RadiologyResult, error)

	// GetByNoRawatWithDetails retrieves radiology results with details by visit number
	GetByNoRawatWithDetails(ctx context.Context, noRawat string) ([]model.RadiologyResultWithImages, error)

	// GetByID retrieves a single radiology result by composite key
	GetByID(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) (*model.RadiologyResult, error)

	// Update updates an existing radiology result
	Update(ctx context.Context, result *model.RadiologyResult) error

	// Delete soft-deletes a radiology result
	Delete(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) error

	// List retrieves radiology results with pagination and filters
	List(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo string) ([]model.RadiologyResult, int64, error)

	// CreateFinding creates a new radiology finding (hasil_radiologi)
	CreateFinding(ctx context.Context, finding *model.RadiologyFinding) error

	// GetFindingByNoRawat retrieves radiology findings by visit number
	GetFindingByNoRawat(ctx context.Context, noRawat string) ([]model.RadiologyFinding, error)

	// GetFindingByResult retrieves radiology finding for a specific result
	GetFindingByResult(ctx context.Context, noRawat, tglPeriksa, jam string) (*model.RadiologyFinding, error)

	// UpdateFinding updates a radiology finding
	UpdateFinding(ctx context.Context, finding *model.RadiologyFinding) error

	// DeleteFinding deletes a radiology finding
	DeleteFinding(ctx context.Context, noRawat, tglPeriksa, jam string) error

	// CreateImage creates a new radiology image entry
	CreateImage(ctx context.Context, image *model.RadiologyImage) error

	// GetImagesByNoRawat retrieves radiology images by visit number
	GetImagesByNoRawat(ctx context.Context, noRawat string) ([]model.RadiologyImage, error)

	// GetImagesByResult retrieves radiology images for a specific result
	GetImagesByResult(ctx context.Context, noRawat, tglPeriksa, jam string) ([]model.RadiologyImage, error)

	// DeleteImage deletes a radiology image
	DeleteImage(ctx context.Context, id uint) error
}

// RadiologyServiceTypeRepository defines the interface for radiology service type data operations
type RadiologyServiceTypeRepository interface {
	// GetAll retrieves all active radiology service types
	GetAll(ctx context.Context) ([]model.RadiologyServiceType, error)

	// GetByKdJenisPrw retrieves a radiology service type by code
	GetByKdJenisPrw(ctx context.Context, kdJenisPrw string) (*model.RadiologyServiceType, error)

	// Search searches radiology service types by name or code
	Search(ctx context.Context, query string, limit int) ([]model.RadiologyServiceType, error)
}
