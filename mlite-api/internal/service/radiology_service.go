// Package service provides business logic layer for mLITE API
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
)

var (
	ErrRadiologyRequestNotFound      = errors.New("radiology request not found")
	ErrRadiologyRequestAlreadyExists = errors.New("radiology request already exists")
	ErrRadiologyResultNotFound       = errors.New("radiology result not found")
	ErrRadiologyServiceTypeNotFound  = errors.New("radiology service type not found")
)

// RadiologyService provides business logic for radiology operations
type RadiologyService struct {
	repo            repository.RadiologyRepository
	resultRepo      repository.RadiologyResultRepository
	serviceTypeRepo repository.RadiologyServiceTypeRepository
}

// NewRadiologyService creates a new RadiologyService instance
func NewRadiologyService(
	repo repository.RadiologyRepository,
	resultRepo repository.RadiologyResultRepository,
	serviceTypeRepo repository.RadiologyServiceTypeRepository,
) *RadiologyService {
	return &RadiologyService{
		repo:            repo,
		resultRepo:      resultRepo,
		serviceTypeRepo: serviceTypeRepo,
	}
}

// CreateRadiologyRequest creates a new radiology request
func (s *RadiologyService) CreateRadiologyRequest(ctx context.Context, request *model.RadiologyRequest, examItems []model.RadiologyExamItem) error {
	// Validate required fields
	if request.NoOrder == "" {
		return errors.New("no_order is required")
	}
	if request.NoRawat == "" {
		return errors.New("no_rawat is required")
	}
	if request.TglPermintaan == "" {
		return errors.New("tgl_permintaan is required")
	}
	if request.JamPermintaan == "" {
		return errors.New("jam_permintaan is required")
	}
	if request.DokterPerujuk == "" {
		return errors.New("dokter_perujuk is required")
	}

	// Check if request already exists
	exists, err := s.repo.ExistsByNoOrder(ctx, request.NoOrder)
	if err != nil {
		return fmt.Errorf("failed to check request existence: %w", err)
	}
	if exists {
		return ErrRadiologyRequestAlreadyExists
	}

	// Set timestamps
	request.CreatedAt = time.Now()
	request.UpdatedAt = time.Now()

	// Set default status if not set
	if request.Status == "" {
		request.Status = "Belum"
	}

	// Create request
	if err := s.repo.Create(ctx, request); err != nil {
		return fmt.Errorf("failed to create radiology request: %w", err)
	}

	// Create exam items if provided
	for i := range examItems {
		examItems[i].CreatedAt = time.Now()
		examItems[i].UpdatedAt = time.Now()
		if examItems[i].Status == "" {
			examItems[i].Status = "Ralan"
		}
		if err := s.repo.CreateExamItem(ctx, &examItems[i]); err != nil {
			return fmt.Errorf("failed to create radiology exam item: %w", err)
		}
	}

	return nil
}

// GetRadiologyRequest retrieves a radiology request by order number
func (s *RadiologyService) GetRadiologyRequest(ctx context.Context, noOrder string) (*model.RadiologyRequest, error) {
	request, err := s.repo.GetByNoOrder(ctx, noOrder)
	if err != nil {
		return nil, ErrRadiologyRequestNotFound
	}
	return request, nil
}

// GetRadiologyRequestByNoRawat retrieves radiology requests by visit number
func (s *RadiologyService) GetRadiologyRequestByNoRawat(ctx context.Context, noRawat string) ([]model.RadiologyRequest, error) {
	requests, err := s.repo.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, err
	}
	return requests, nil
}

// GetRadiologyRequestWithDetails retrieves radiology request with full details
func (s *RadiologyService) GetRadiologyRequestWithDetails(ctx context.Context, noRawat string) (*model.RadiologyRequestWithDetails, error) {
	details, err := s.repo.GetByNoRawatWithDetails(ctx, noRawat)
	if err != nil {
		return nil, ErrRadiologyRequestNotFound
	}
	return details, nil
}

// UpdateRadiologyRequest updates an existing radiology request
func (s *RadiologyService) UpdateRadiologyRequest(ctx context.Context, request *model.RadiologyRequest) error {
	// Check if request exists
	existing, err := s.repo.GetByNoOrder(ctx, request.NoOrder)
	if err != nil {
		return ErrRadiologyRequestNotFound
	}

	// Preserve fields that shouldn't be changed
	request.CreatedAt = existing.CreatedAt
	request.UpdatedAt = time.Now()

	// Update request
	if err := s.repo.Update(ctx, request); err != nil {
		return fmt.Errorf("failed to update radiology request: %w", err)
	}

	return nil
}

// DeleteRadiologyRequest deletes a radiology request
func (s *RadiologyService) DeleteRadiologyRequest(ctx context.Context, noOrder string) error {
	// Check if request exists
	_, err := s.repo.GetByNoOrder(ctx, noOrder)
	if err != nil {
		return ErrRadiologyRequestNotFound
	}

	return s.repo.Delete(ctx, noOrder)
}

// ListRadiologyRequests retrieves radiology requests with pagination and filters
func (s *RadiologyService) ListRadiologyRequests(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo, status string) ([]model.RadiologyRequest, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.repo.List(ctx, page, perPage, noRawat, tglFrom, tglTo, status)
}

// CountRadiologyRequests counts radiology requests
func (s *RadiologyService) CountRadiologyRequests(ctx context.Context, noRawat string) (int64, error) {
	return s.repo.Count(ctx, noRawat)
}

// CreateRadiologyResult creates a new radiology result with images and finding
func (s *RadiologyService) CreateRadiologyResult(ctx context.Context, result *model.RadiologyResult, finding *model.RadiologyFinding, images []model.RadiologyImage) error {
	// Validate required fields
	if result.NoRawat == "" {
		return errors.New("no_rawat is required")
	}
	if result.TglPeriksa == "" {
		return errors.New("tgl_periksa is required")
	}
	if result.Jam == "" {
		return errors.New("jam is required")
	}
	if result.KdJenisPrw == "" {
		return errors.New("kd_jenis_prw is required")
	}

	// Verify service type exists
	_, err := s.serviceTypeRepo.GetByKdJenisPrw(ctx, result.KdJenisPrw)
	if err != nil {
		return fmt.Errorf("invalid radiology service type: %w", err)
	}

	// Set timestamps
	result.CreatedAt = time.Now()
	result.UpdatedAt = time.Now()

	// Create result
	if err := s.resultRepo.Create(ctx, result); err != nil {
		return fmt.Errorf("failed to create radiology result: %w", err)
	}

	// Create finding if provided
	if finding != nil && finding.Hasil != "" {
		finding.NoRawat = result.NoRawat
		finding.TglPeriksa = result.TglPeriksa
		finding.Jam = result.Jam
		finding.CreatedAt = time.Now()
		finding.UpdatedAt = time.Now()
		if err := s.resultRepo.CreateFinding(ctx, finding); err != nil {
			return fmt.Errorf("failed to create radiology finding: %w", err)
		}
	}

	// Create images if provided
	for i := range images {
		images[i].NoRawat = result.NoRawat
		images[i].TglPeriksa = result.TglPeriksa
		images[i].Jam = result.Jam
		images[i].CreatedAt = time.Now()
		images[i].UpdatedAt = time.Now()
		if err := s.resultRepo.CreateImage(ctx, &images[i]); err != nil {
			return fmt.Errorf("failed to create radiology image: %w", err)
		}
	}

	return nil
}

// GetRadiologyResultsByNoRawat retrieves radiology results by visit number
func (s *RadiologyService) GetRadiologyResultsByNoRawat(ctx context.Context, noRawat string) ([]model.RadiologyResult, error) {
	results, err := s.resultRepo.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, err
	}
	return results, nil
}

// GetRadiologyResultsWithDetails retrieves radiology results with full details
func (s *RadiologyService) GetRadiologyResultsWithDetails(ctx context.Context, noRawat string) ([]model.RadiologyResultWithImages, error) {
	results, err := s.resultRepo.GetByNoRawatWithDetails(ctx, noRawat)
	if err != nil {
		return nil, err
	}
	return results, nil
}

// GetRadiologyResultByID retrieves a single radiology result by composite key
func (s *RadiologyService) GetRadiologyResultByID(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) (*model.RadiologyResult, error) {
	result, err := s.resultRepo.GetByID(ctx, noRawat, tglPeriksa, jam, kdJenisPrw)
	if err != nil {
		return nil, ErrRadiologyResultNotFound
	}
	return result, nil
}

// UpdateRadiologyResult updates an existing radiology result
func (s *RadiologyService) UpdateRadiologyResult(ctx context.Context, result *model.RadiologyResult) error {
	// Check if result exists
	existing, err := s.resultRepo.GetByID(ctx, result.NoRawat, result.TglPeriksa, result.Jam, result.KdJenisPrw)
	if err != nil {
		return ErrRadiologyResultNotFound
	}

	// Preserve fields that shouldn't be changed
	result.CreatedAt = existing.CreatedAt
	result.UpdatedAt = time.Now()

	// Update result
	if err := s.resultRepo.Update(ctx, result); err != nil {
		return fmt.Errorf("failed to update radiology result: %w", err)
	}

	return nil
}

// DeleteRadiologyResult deletes a radiology result
func (s *RadiologyService) DeleteRadiologyResult(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) error {
	// Check if result exists
	_, err := s.resultRepo.GetByID(ctx, noRawat, tglPeriksa, jam, kdJenisPrw)
	if err != nil {
		return ErrRadiologyResultNotFound
	}

	return s.resultRepo.Delete(ctx, noRawat, tglPeriksa, jam, kdJenisPrw)
}

// ListRadiologyResults retrieves radiology results with pagination and filters
func (s *RadiologyService) ListRadiologyResults(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo string) ([]model.RadiologyResult, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.resultRepo.List(ctx, page, perPage, noRawat, tglFrom, tglTo)
}

// UpdateRadiologyFinding updates a radiology finding
func (s *RadiologyService) UpdateRadiologyFinding(ctx context.Context, finding *model.RadiologyFinding) error {
	finding.UpdatedAt = time.Now()
	if err := s.resultRepo.UpdateFinding(ctx, finding); err != nil {
		return fmt.Errorf("failed to update radiology finding: %w", err)
	}
	return nil
}

// GetRadiologyFinding retrieves a radiology finding
func (s *RadiologyService) GetRadiologyFinding(ctx context.Context, noRawat, tglPeriksa, jam string) (*model.RadiologyFinding, error) {
	return s.resultRepo.GetFindingByResult(ctx, noRawat, tglPeriksa, jam)
}

// CreateRadiologyImage creates a new radiology image
func (s *RadiologyService) CreateRadiologyImage(ctx context.Context, image *model.RadiologyImage) error {
	image.CreatedAt = time.Now()
	image.UpdatedAt = time.Now()
	if err := s.resultRepo.CreateImage(ctx, image); err != nil {
		return fmt.Errorf("failed to create radiology image: %w", err)
	}
	return nil
}

// GetRadiologyImages retrieves radiology images for a specific result
func (s *RadiologyService) GetRadiologyImages(ctx context.Context, noRawat, tglPeriksa, jam string) ([]model.RadiologyImage, error) {
	return s.resultRepo.GetImagesByResult(ctx, noRawat, tglPeriksa, jam)
}

// DeleteRadiologyImage deletes a radiology image
func (s *RadiologyService) DeleteRadiologyImage(ctx context.Context, id uint) error {
	return s.resultRepo.DeleteImage(ctx, id)
}

// GetAllRadiologyServiceTypes retrieves all active radiology service types
func (s *RadiologyService) GetAllRadiologyServiceTypes(ctx context.Context) ([]model.RadiologyServiceType, error) {
	return s.serviceTypeRepo.GetAll(ctx)
}

// GetRadiologyServiceTypeByCode retrieves a radiology service type by code
func (s *RadiologyService) GetRadiologyServiceTypeByCode(ctx context.Context, kdJenisPrw string) (*model.RadiologyServiceType, error) {
	serviceType, err := s.serviceTypeRepo.GetByKdJenisPrw(ctx, kdJenisPrw)
	if err != nil {
		return nil, ErrRadiologyServiceTypeNotFound
	}
	return serviceType, nil
}

// SearchRadiologyServiceTypes searches radiology service types by name or code
func (s *RadiologyService) SearchRadiologyServiceTypes(ctx context.Context, query string, limit int) ([]model.RadiologyServiceType, error) {
	if query == "" {
		return nil, errors.New("search query is required")
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	return s.serviceTypeRepo.Search(ctx, query, limit)
}
