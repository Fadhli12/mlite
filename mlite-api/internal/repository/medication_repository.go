// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// MedicationRepository defines the interface for medication data operations
type MedicationRepository interface {
	// Create creates a new medication
	Create(ctx context.Context, medication *model.Medication) error

	// GetByKodeBrng retrieves a medication by code
	GetByKodeBrng(ctx context.Context, kodeBrng string) (*model.Medication, error)

	// Update updates an existing medication
	Update(ctx context.Context, medication *model.Medication) error

	// Delete soft-deletes a medication
	Delete(ctx context.Context, kodeBrng string) error

	// Restore restores a soft-deleted medication
	Restore(ctx context.Context, kodeBrng string) error

	// List retrieves medications with pagination, search, and filters
	List(ctx context.Context, page, perPage int, search, jenis string) ([]model.Medication, int64, error)

	// ExistsByKodeBrng checks if a medication exists by code
	ExistsByKodeBrng(ctx context.Context, kodeBrng string) (bool, error)

	// Count counts all medications matching optional search criteria
	Count(ctx context.Context, search string) (int64, error)

	// Search searches medications by name or code
	Search(ctx context.Context, query string, limit int) ([]model.Medication, error)
}

// WarehouseStockRepository defines the interface for warehouse stock data operations
type WarehouseStockRepository interface {
	// GetStockByMedication gets stock for a medication in a specific warehouse
	GetStockByMedication(ctx context.Context, kodeBrng, kdBangsal string) (*model.WarehouseStock, error)

	// UpdateStock updates the stock quantity
	UpdateStock(ctx context.Context, kodeBrng, kdBangsal string, quantity float64) error

	// ListStockByWarehouse lists all medications in a warehouse
	ListStockByWarehouse(ctx context.Context, kdBangsal string, page, perPage int) ([]model.WarehouseStock, int64, error)
}

// MedicationRuleRepository defines the interface for medication dosing rules
type MedicationRuleRepository interface {
	// GetRulesByNoRawat retrieves dosing rules for a visit
	GetRulesByNoRawat(ctx context.Context, noRawat string) ([]model.MedicationRule, error)

	// CreateRule creates a new dosing rule
	CreateRule(ctx context.Context, rule *model.MedicationRule) error

	// GetMasterRules retrieves all master dosing templates
	GetMasterRules(ctx context.Context) ([]model.MasterMedicationRule, error)

	// SearchMasterRules searches master dosing templates
	SearchMasterRules(ctx context.Context, query string, limit int) ([]model.MasterMedicationRule, error)
}

// MedicationUnitRepository defines the interface for medication unit operations
type MedicationUnitRepository interface {
	// GetAll retrieves all active medication units
	GetAll(ctx context.Context) ([]model.MedicationUnit, error)

	// GetByKodeSatuan retrieves a medication unit by code
	GetByKodeSatuan(ctx context.Context, kodeSatuan string) (*model.MedicationUnit, error)
}

// MedicationTypeRepository defines the interface for medication type operations
type MedicationTypeRepository interface {
	// GetAll retrieves all active medication types
	GetAll(ctx context.Context) ([]model.MedicationType, error)

	// GetByKodeJenis retrieves a medication type by code
	GetByKodeJenis(ctx context.Context, kodeJenis string) (*model.MedicationType, error)
}

// WarehouseRepository defines the interface for warehouse operations
type WarehouseRepository interface {
	// GetAll retrieves all active warehouses
	GetAll(ctx context.Context) ([]model.Warehouse, error)

	// GetByKdBangsal retrieves a warehouse by code
	GetByKdBangsal(ctx context.Context, kdBangsal string) (*model.Warehouse, error)
}
