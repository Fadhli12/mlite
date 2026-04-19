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
	ErrMedicationNotFound      = errors.New("medication not found")
	ErrMedicationAlreadyExists = errors.New("medication code already exists")
)

// MedicationService provides business logic for medication operations
type MedicationService struct {
	repo          repository.MedicationRepository
	stockRepo     repository.WarehouseStockRepository
	ruleRepo      repository.MedicationRuleRepository
	unitRepo      repository.MedicationUnitRepository
	typeRepo      repository.MedicationTypeRepository
	warehouseRepo repository.WarehouseRepository
}

// NewMedicationService creates a new MedicationService instance
func NewMedicationService(
	repo repository.MedicationRepository,
	stockRepo repository.WarehouseStockRepository,
	ruleRepo repository.MedicationRuleRepository,
	unitRepo repository.MedicationUnitRepository,
	typeRepo repository.MedicationTypeRepository,
	warehouseRepo repository.WarehouseRepository,
) *MedicationService {
	return &MedicationService{
		repo:          repo,
		stockRepo:     stockRepo,
		ruleRepo:      ruleRepo,
		unitRepo:      unitRepo,
		typeRepo:      typeRepo,
		warehouseRepo: warehouseRepo,
	}
}

// CreateMedication creates a new medication
func (s *MedicationService) CreateMedication(ctx context.Context, medication *model.Medication) error {
	// Check if medication code already exists
	exists, err := s.repo.ExistsByKodeBrng(ctx, medication.KodeBrng)
	if err != nil {
		return fmt.Errorf("failed to check medication existence: %w", err)
	}
	if exists {
		return ErrMedicationAlreadyExists
	}

	// Validate required fields
	if medication.NamaBrng == "" {
		return errors.New("medication name is required")
	}

	// Set default values
	if medication.Status == "" {
		medication.Status = "1"
	}

	// Set timestamps
	medication.CreatedAt = time.Now()
	medication.UpdatedAt = time.Now()

	// Create medication
	if err := s.repo.Create(ctx, medication); err != nil {
		return fmt.Errorf("failed to create medication: %w", err)
	}

	return nil
}

// GetMedication retrieves a medication by code
func (s *MedicationService) GetMedication(ctx context.Context, kodeBrng string) (*model.Medication, error) {
	medication, err := s.repo.GetByKodeBrng(ctx, kodeBrng)
	if err != nil {
		return nil, ErrMedicationNotFound
	}
	return medication, nil
}

// UpdateMedication updates medication information
func (s *MedicationService) UpdateMedication(ctx context.Context, medication *model.Medication) error {
	// Check if medication exists
	existingMedication, err := s.repo.GetByKodeBrng(ctx, medication.KodeBrng)
	if err != nil {
		return ErrMedicationNotFound
	}

	// Preserve fields that shouldn't be changed
	medication.CreatedAt = existingMedication.CreatedAt
	medication.UpdatedAt = time.Now()

	// Update medication
	if err := s.repo.Update(ctx, medication); err != nil {
		return fmt.Errorf("failed to update medication: %w", err)
	}

	return nil
}

// DeleteMedication soft-deletes a medication
func (s *MedicationService) DeleteMedication(ctx context.Context, kodeBrng string) error {
	// Check if medication exists
	_, err := s.repo.GetByKodeBrng(ctx, kodeBrng)
	if err != nil {
		return ErrMedicationNotFound
	}

	return s.repo.Delete(ctx, kodeBrng)
}

// ListMedications retrieves medications with pagination and filters
func (s *MedicationService) ListMedications(ctx context.Context, page, perPage int, search, jenis string) ([]model.Medication, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.repo.List(ctx, page, perPage, search, jenis)
}

// SearchMedications searches medications by name or code
func (s *MedicationService) SearchMedications(ctx context.Context, query string, limit int) ([]model.Medication, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.repo.Search(ctx, query, limit)
}

// GetMedicationRules retrieves dosing rules for a visit
func (s *MedicationService) GetMedicationRules(ctx context.Context, noRawat string) ([]model.MedicationRule, error) {
	return s.ruleRepo.GetRulesByNoRawat(ctx, noRawat)
}

// CreateMedicationRule creates a new dosing rule
func (s *MedicationService) CreateMedicationRule(ctx context.Context, rule *model.MedicationRule) error {
	// Validate required fields
	if rule.NoRawat == "" {
		return errors.New("visit number is required")
	}
	if rule.KodeBrng == "" {
		return errors.New("medication code is required")
	}
	if rule.Aturan == "" {
		return errors.New("dosing instruction is required")
	}

	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()

	return s.ruleRepo.CreateRule(ctx, rule)
}

// GetMasterDosingRules retrieves all master dosing templates
func (s *MedicationService) GetMasterDosingRules(ctx context.Context) ([]model.MasterMedicationRule, error) {
	return s.ruleRepo.GetMasterRules(ctx)
}

// SearchMasterDosingRules searches master dosing templates
func (s *MedicationService) SearchMasterDosingRules(ctx context.Context, query string, limit int) ([]model.MasterMedicationRule, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.ruleRepo.SearchMasterRules(ctx, query, limit)
}

// GetMedicationUnits retrieves all medication units
func (s *MedicationService) GetMedicationUnits(ctx context.Context) ([]model.MedicationUnit, error) {
	return s.unitRepo.GetAll(ctx)
}

// GetMedicationTypes retrieves all medication types
func (s *MedicationService) GetMedicationTypes(ctx context.Context) ([]model.MedicationType, error) {
	return s.typeRepo.GetAll(ctx)
}

// GetWarehouses retrieves all warehouses
func (s *MedicationService) GetWarehouses(ctx context.Context) ([]model.Warehouse, error) {
	return s.warehouseRepo.GetAll(ctx)
}

// GetStockByMedication retrieves stock for a medication in a warehouse
func (s *MedicationService) GetStockByMedication(ctx context.Context, kodeBrng, kdBangsal string) (*model.WarehouseStock, error) {
	return s.stockRepo.GetStockByMedication(ctx, kodeBrng, kdBangsal)
}

// ListMedicationStockByWarehouse lists all medications in a warehouse
func (s *MedicationService) ListMedicationStockByWarehouse(ctx context.Context, kdBangsal string, page, perPage int) ([]model.WarehouseStock, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}
	return s.stockRepo.ListStockByWarehouse(ctx, kdBangsal, page, perPage)
}

// RestoreMedication restores a soft-deleted medication
func (s *MedicationService) RestoreMedication(ctx context.Context, kodeBrng string) error {
	return s.repo.Restore(ctx, kodeBrng)
}

// CountMedications counts all medications
func (s *MedicationService) CountMedications(ctx context.Context, search string) (int64, error) {
	return s.repo.Count(ctx, search)
}
