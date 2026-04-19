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
	ErrLabRequestNotFound      = errors.New("lab request not found")
	ErrLabRequestAlreadyExists = errors.New("lab request already exists")
	ErrLabResultNotFound       = errors.New("lab result not found")
	ErrLabServiceTypeNotFound  = errors.New("lab service type not found")
	ErrLabTemplateNotFound     = errors.New("lab template not found")
)

// LabService provides business logic for laboratory operations
type LabService struct {
	repo            repository.LabRepository
	resultRepo      repository.LabResultRepository
	serviceTypeRepo repository.LabServiceTypeRepository
	templateRepo    repository.LabTemplateRepository
}

// NewLabService creates a new LabService instance
func NewLabService(
	repo repository.LabRepository,
	resultRepo repository.LabResultRepository,
	serviceTypeRepo repository.LabServiceTypeRepository,
	templateRepo repository.LabTemplateRepository,
) *LabService {
	return &LabService{
		repo:            repo,
		resultRepo:      resultRepo,
		serviceTypeRepo: serviceTypeRepo,
		templateRepo:    templateRepo,
	}
}

// CreateLabRequest creates a new lab request
func (s *LabService) CreateLabRequest(ctx context.Context, request *model.LabRequest, examinations []model.LabExamination) error {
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
		return ErrLabRequestAlreadyExists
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
		return fmt.Errorf("failed to create lab request: %w", err)
	}

	// Create examinations if provided
	for i := range examinations {
		examinations[i].CreatedAt = time.Now()
		examinations[i].UpdatedAt = time.Now()
		if examinations[i].Status == "" {
			examinations[i].Status = "Ralan"
		}
		if err := s.repo.CreateExamination(ctx, &examinations[i]); err != nil {
			return fmt.Errorf("failed to create lab examination: %w", err)
		}
	}

	return nil
}

// GetLabRequest retrieves a lab request by order number
func (s *LabService) GetLabRequest(ctx context.Context, noOrder string) (*model.LabRequest, error) {
	request, err := s.repo.GetByNoOrder(ctx, noOrder)
	if err != nil {
		return nil, ErrLabRequestNotFound
	}
	return request, nil
}

// GetLabRequestByNoRawat retrieves lab requests by visit number
func (s *LabService) GetLabRequestByNoRawat(ctx context.Context, noRawat string) ([]model.LabRequest, error) {
	requests, err := s.repo.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, err
	}
	return requests, nil
}

// GetLabRequestWithDetails retrieves lab request with full details
func (s *LabService) GetLabRequestWithDetails(ctx context.Context, noRawat string) (*model.LabRequestWithDetails, error) {
	details, err := s.repo.GetByNoRawatWithDetails(ctx, noRawat)
	if err != nil {
		return nil, ErrLabRequestNotFound
	}
	return details, nil
}

// UpdateLabRequest updates an existing lab request
func (s *LabService) UpdateLabRequest(ctx context.Context, request *model.LabRequest) error {
	// Check if request exists
	existing, err := s.repo.GetByNoOrder(ctx, request.NoOrder)
	if err != nil {
		return ErrLabRequestNotFound
	}

	// Preserve fields that shouldn't be changed
	request.CreatedAt = existing.CreatedAt
	request.UpdatedAt = time.Now()

	// Update request
	if err := s.repo.Update(ctx, request); err != nil {
		return fmt.Errorf("failed to update lab request: %w", err)
	}

	return nil
}

// DeleteLabRequest deletes a lab request
func (s *LabService) DeleteLabRequest(ctx context.Context, noOrder string) error {
	// Check if request exists
	_, err := s.repo.GetByNoOrder(ctx, noOrder)
	if err != nil {
		return ErrLabRequestNotFound
	}

	return s.repo.Delete(ctx, noOrder)
}

// ListLabRequests retrieves lab requests with pagination and filters
func (s *LabService) ListLabRequests(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo, status string) ([]model.LabRequest, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.repo.List(ctx, page, perPage, noRawat, tglFrom, tglTo, status)
}

// CountLabRequests counts lab requests
func (s *LabService) CountLabRequests(ctx context.Context, noRawat string) (int64, error) {
	return s.repo.Count(ctx, noRawat)
}

// CreateLabResult creates a new lab result with details
func (s *LabService) CreateLabResult(ctx context.Context, result *model.LabResult, details []model.LabResultDetail) error {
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
		return fmt.Errorf("invalid lab service type: %w", err)
	}

	// Set timestamps
	result.CreatedAt = time.Now()
	result.UpdatedAt = time.Now()

	// Create result
	if err := s.resultRepo.Create(ctx, result); err != nil {
		return fmt.Errorf("failed to create lab result: %w", err)
	}

	// Create details if provided
	for i := range details {
		details[i].CreatedAt = time.Now()
		details[i].UpdatedAt = time.Now()
		if err := s.resultRepo.CreateDetail(ctx, &details[i]); err != nil {
			return fmt.Errorf("failed to create lab result detail: %w", err)
		}
	}

	return nil
}

// GetLabResultsByNoRawat retrieves lab results by visit number
func (s *LabService) GetLabResultsByNoRawat(ctx context.Context, noRawat string) ([]model.LabResult, error) {
	results, err := s.resultRepo.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, err
	}
	return results, nil
}

// GetLabResultsWithDetails retrieves lab results with full details
func (s *LabService) GetLabResultsWithDetails(ctx context.Context, noRawat string) ([]model.LabResultWithDetails, error) {
	results, err := s.resultRepo.GetByNoRawatWithDetails(ctx, noRawat)
	if err != nil {
		return nil, err
	}
	return results, nil
}

// GetLabResultByID retrieves a single lab result by composite key
func (s *LabService) GetLabResultByID(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) (*model.LabResult, error) {
	result, err := s.resultRepo.GetByID(ctx, noRawat, tglPeriksa, jam, kdJenisPrw)
	if err != nil {
		return nil, ErrLabResultNotFound
	}
	return result, nil
}

// UpdateLabResult updates an existing lab result
func (s *LabService) UpdateLabResult(ctx context.Context, result *model.LabResult) error {
	// Check if result exists
	existing, err := s.resultRepo.GetByID(ctx, result.NoRawat, result.TglPeriksa, result.Jam, result.KdJenisPrw)
	if err != nil {
		return ErrLabResultNotFound
	}

	// Preserve fields that shouldn't be changed
	result.CreatedAt = existing.CreatedAt
	result.UpdatedAt = time.Now()

	// Update result
	if err := s.resultRepo.Update(ctx, result); err != nil {
		return fmt.Errorf("failed to update lab result: %w", err)
	}

	return nil
}

// DeleteLabResult deletes a lab result
func (s *LabService) DeleteLabResult(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) error {
	// Check if result exists
	_, err := s.resultRepo.GetByID(ctx, noRawat, tglPeriksa, jam, kdJenisPrw)
	if err != nil {
		return ErrLabResultNotFound
	}

	return s.resultRepo.Delete(ctx, noRawat, tglPeriksa, jam, kdJenisPrw)
}

// ListLabResults retrieves lab results with pagination and filters
func (s *LabService) ListLabResults(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo string) ([]model.LabResult, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.resultRepo.List(ctx, page, perPage, noRawat, tglFrom, tglTo)
}

// UpdateLabResultDetail updates a single lab result detail (nilai/keterangan)
func (s *LabService) UpdateLabResultDetail(ctx context.Context, detail *model.LabResultDetail) error {
	detail.UpdatedAt = time.Now()
	if err := s.resultRepo.UpdateDetail(ctx, detail); err != nil {
		return fmt.Errorf("failed to update lab result detail: %w", err)
	}
	return nil
}

// GetLabResultDetails retrieves lab result details for a specific result
func (s *LabService) GetLabResultDetails(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) ([]model.LabResultDetail, error) {
	return s.resultRepo.GetDetailsByResult(ctx, noRawat, tglPeriksa, jam, kdJenisPrw)
}

// GetAllLabServiceTypes retrieves all active lab service types
func (s *LabService) GetAllLabServiceTypes(ctx context.Context) ([]model.LabServiceType, error) {
	return s.serviceTypeRepo.GetAll(ctx)
}

// GetLabServiceTypeByCode retrieves a lab service type by code
func (s *LabService) GetLabServiceTypeByCode(ctx context.Context, kdJenisPrw string) (*model.LabServiceType, error) {
	serviceType, err := s.serviceTypeRepo.GetByKdJenisPrw(ctx, kdJenisPrw)
	if err != nil {
		return nil, ErrLabServiceTypeNotFound
	}
	return serviceType, nil
}

// SearchLabServiceTypes searches lab service types by name or code
func (s *LabService) SearchLabServiceTypes(ctx context.Context, query string, limit int) ([]model.LabServiceType, error) {
	if query == "" {
		return nil, errors.New("search query is required")
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	return s.serviceTypeRepo.Search(ctx, query, limit)
}

// GetLabTemplatesByServiceType retrieves lab templates by service type code
func (s *LabService) GetLabTemplatesByServiceType(ctx context.Context, kdJenisPrw string) ([]model.LabTemplate, error) {
	return s.templateRepo.GetByKdJenisPrw(ctx, kdJenisPrw)
}

// GetLabTemplateByID retrieves a lab template by ID
func (s *LabService) GetLabTemplateByID(ctx context.Context, idTemplate string) (*model.LabTemplate, error) {
	template, err := s.templateRepo.GetByIDTemplate(ctx, idTemplate)
	if err != nil {
		return nil, ErrLabTemplateNotFound
	}
	return template, nil
}

// SearchLabTemplates searches lab templates by examination name
func (s *LabService) SearchLabTemplates(ctx context.Context, query string, limit int) ([]model.LabTemplate, error) {
	if query == "" {
		return nil, errors.New("search query is required")
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	return s.templateRepo.Search(ctx, query, limit)
}
