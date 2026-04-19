// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure SQLiteMedicationRepository implements MedicationRepository interface
var _ MedicationRepository = (*SQLiteMedicationRepository)(nil)

// SQLiteMedicationRepository implements MedicationRepository for SQLite database
type SQLiteMedicationRepository struct {
	db *gorm.DB
}

// NewSQLiteMedicationRepository creates a new SQLite medication repository instance
func NewSQLiteMedicationRepository(db *gorm.DB) *SQLiteMedicationRepository {
	return &SQLiteMedicationRepository{db: db}
}

// Create creates a new medication in the database
func (r *SQLiteMedicationRepository) Create(ctx context.Context, medication *model.Medication) error {
	if err := r.db.WithContext(ctx).Create(medication).Error; err != nil {
		return fmt.Errorf("failed to create medication: %w", err)
	}
	return nil
}

// GetByKodeBrng retrieves a medication by code from the database
func (r *SQLiteMedicationRepository) GetByKodeBrng(ctx context.Context, kodeBrng string) (*model.Medication, error) {
	var medication model.Medication
	if err := r.db.WithContext(ctx).
		Preload("MedicationUnit").
		Preload("MedicationType").
		Preload("WarehouseStock").
		First(&medication, "kode_brng = ?", kodeBrng).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("medication not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get medication: %w", err)
	}
	return &medication, nil
}

// Update updates an existing medication in the database
func (r *SQLiteMedicationRepository) Update(ctx context.Context, medication *model.Medication) error {
	if err := r.db.WithContext(ctx).Save(medication).Error; err != nil {
		return fmt.Errorf("failed to update medication: %w", err)
	}
	return nil
}

// Delete soft-deletes a medication from the database
func (r *SQLiteMedicationRepository) Delete(ctx context.Context, kodeBrng string) error {
	if err := r.db.WithContext(ctx).Where("kode_brng = ?", kodeBrng).Delete(&model.Medication{}).Error; err != nil {
		return fmt.Errorf("failed to delete medication: %w", err)
	}
	return nil
}

// Restore restores a soft-deleted medication
func (r *SQLiteMedicationRepository) Restore(ctx context.Context, kodeBrng string) error {
	if err := r.db.WithContext(ctx).Model(&model.Medication{}).Unscoped().Where("kode_brng = ?", kodeBrng).Update("deleted_at", nil).Error; err != nil {
		return fmt.Errorf("failed to restore medication: %w", err)
	}
	return nil
}

// List retrieves medications with pagination, search, and filters
func (r *SQLiteMedicationRepository) List(ctx context.Context, page, perPage int, search, jenis string) ([]model.Medication, int64, error) {
	var medications []model.Medication
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Medication{}).
		Preload("MedicationUnit").
		Preload("MedicationType")

	// Apply search filter
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("kode_brng LIKE ? OR nama_brng LIKE ?", searchPattern, searchPattern)
	}

	// Apply type filter
	if jenis != "" {
		query = query.Where("kode_jenis = ? OR jenis = ?", jenis, jenis)
	}

	// Only active medications
	query = query.Where("status = ?", "1")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count medications: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("nama_brng ASC").Find(&medications).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list medications: %w", err)
	}

	return medications, total, nil
}

// ExistsByKodeBrng checks if a medication exists by code
func (r *SQLiteMedicationRepository) ExistsByKodeBrng(ctx context.Context, kodeBrng string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Medication{}).Where("kode_brng = ?", kodeBrng).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check medication existence: %w", err)
	}
	return count > 0, nil
}

// Count counts all medications matching optional search criteria
func (r *SQLiteMedicationRepository) Count(ctx context.Context, search string) (int64, error) {
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Medication{}).Where("status = ?", "1")

	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("kode_brng LIKE ? OR nama_brng LIKE ?", searchPattern, searchPattern)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count medications: %w", err)
	}

	return total, nil
}

// Search searches medications by name or code
func (r *SQLiteMedicationRepository) Search(ctx context.Context, query string, limit int) ([]model.Medication, error) {
	var medications []model.Medication

	if limit <= 0 {
		limit = 10
	}

	searchPattern := "%" + query + "%"
	if err := r.db.WithContext(ctx).
		Where("status = ?", "1").
		Where("kode_brng LIKE ? OR nama_brng LIKE ?", searchPattern, searchPattern).
		Limit(limit).
		Order("nama_brng ASC").
		Find(&medications).Error; err != nil {
		return nil, fmt.Errorf("failed to search medications: %w", err)
	}

	return medications, nil
}

// Ensure SQLiteWarehouseStockRepository implements WarehouseStockRepository interface
var _ WarehouseStockRepository = (*SQLiteWarehouseStockRepository)(nil)

// SQLiteWarehouseStockRepository implements WarehouseStockRepository for SQLite database
type SQLiteWarehouseStockRepository struct {
	db *gorm.DB
}

// NewSQLiteWarehouseStockRepository creates a new SQLite warehouse stock repository instance
func NewSQLiteWarehouseStockRepository(db *gorm.DB) *SQLiteWarehouseStockRepository {
	return &SQLiteWarehouseStockRepository{db: db}
}

// GetStockByMedication gets stock for a medication in a specific warehouse
func (r *SQLiteWarehouseStockRepository) GetStockByMedication(ctx context.Context, kodeBrng, kdBangsal string) (*model.WarehouseStock, error) {
	var stock model.WarehouseStock
	if err := r.db.WithContext(ctx).
		Preload("Medication").
		Preload("Warehouse").
		Where("kode_brng = ? AND kd_bangsal = ?", kodeBrng, kdBangsal).
		First(&stock).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("stock not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get stock: %w", err)
	}
	return &stock, nil
}

// UpdateStock updates the stock quantity
func (r *SQLiteWarehouseStockRepository) UpdateStock(ctx context.Context, kodeBrng, kdBangsal string, quantity float64) error {
	if err := r.db.WithContext(ctx).
		Model(&model.WarehouseStock{}).
		Where("kode_brng = ? AND kd_bangsal = ?", kodeBrng, kdBangsal).
		Update("stok", quantity).Error; err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}
	return nil
}

// ListStockByWarehouse lists all medications in a warehouse
func (r *SQLiteWarehouseStockRepository) ListStockByWarehouse(ctx context.Context, kdBangsal string, page, perPage int) ([]model.WarehouseStock, int64, error) {
	var stocks []model.WarehouseStock
	var total int64

	query := r.db.WithContext(ctx).Model(&model.WarehouseStock{}).
		Preload("Medication").
		Where("kd_bangsal = ?", kdBangsal).
		Where("stok > ?", 0)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count stock: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("kode_brng ASC").Find(&stocks).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list stock: %w", err)
	}

	return stocks, total, nil
}

// Ensure SQLiteMedicationRuleRepository implements MedicationRuleRepository interface
var _ MedicationRuleRepository = (*SQLiteMedicationRuleRepository)(nil)

// SQLiteMedicationRuleRepository implements MedicationRuleRepository for SQLite database
type SQLiteMedicationRuleRepository struct {
	db *gorm.DB
}

// NewSQLiteMedicationRuleRepository creates a new SQLite medication rule repository instance
func NewSQLiteMedicationRuleRepository(db *gorm.DB) *SQLiteMedicationRuleRepository {
	return &SQLiteMedicationRuleRepository{db: db}
}

// GetRulesByNoRawat retrieves dosing rules for a visit
func (r *SQLiteMedicationRuleRepository) GetRulesByNoRawat(ctx context.Context, noRawat string) ([]model.MedicationRule, error) {
	var rules []model.MedicationRule
	if err := r.db.WithContext(ctx).
		Preload("Medication").
		Where("no_rawat = ?", noRawat).
		Order("tgl_perawatan DESC, jam DESC").
		Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("failed to get medication rules: %w", err)
	}
	return rules, nil
}

// CreateRule creates a new dosing rule
func (r *SQLiteMedicationRuleRepository) CreateRule(ctx context.Context, rule *model.MedicationRule) error {
	if err := r.db.WithContext(ctx).Create(rule).Error; err != nil {
		return fmt.Errorf("failed to create medication rule: %w", err)
	}
	return nil
}

// GetMasterRules retrieves all master dosing templates
func (r *SQLiteMedicationRuleRepository) GetMasterRules(ctx context.Context) ([]model.MasterMedicationRule, error) {
	var rules []model.MasterMedicationRule
	if err := r.db.WithContext(ctx).Order("aturan ASC").Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("failed to get master rules: %w", err)
	}
	return rules, nil
}

// SearchMasterRules searches master dosing templates
func (r *SQLiteMedicationRuleRepository) SearchMasterRules(ctx context.Context, query string, limit int) ([]model.MasterMedicationRule, error) {
	var rules []model.MasterMedicationRule

	if limit <= 0 {
		limit = 10
	}

	searchPattern := "%" + query + "%"
	if err := r.db.WithContext(ctx).
		Where("aturan LIKE ?", searchPattern).
		Limit(limit).
		Order("aturan ASC").
		Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("failed to search master rules: %w", err)
	}
	return rules, nil
}

// Ensure SQLiteMedicationUnitRepository implements MedicationUnitRepository interface
var _ MedicationUnitRepository = (*SQLiteMedicationUnitRepository)(nil)

// SQLiteMedicationUnitRepository implements MedicationUnitRepository for SQLite database
type SQLiteMedicationUnitRepository struct {
	db *gorm.DB
}

// NewSQLiteMedicationUnitRepository creates a new SQLite medication unit repository instance
func NewSQLiteMedicationUnitRepository(db *gorm.DB) *SQLiteMedicationUnitRepository {
	return &SQLiteMedicationUnitRepository{db: db}
}

// GetAll retrieves all active medication units
func (r *SQLiteMedicationUnitRepository) GetAll(ctx context.Context) ([]model.MedicationUnit, error) {
	var units []model.MedicationUnit
	if err := r.db.WithContext(ctx).Where("status = ?", "1").Order("satuan ASC").Find(&units).Error; err != nil {
		return nil, fmt.Errorf("failed to get medication units: %w", err)
	}
	return units, nil
}

// GetByKodeSatuan retrieves a medication unit by code
func (r *SQLiteMedicationUnitRepository) GetByKodeSatuan(ctx context.Context, kodeSatuan string) (*model.MedicationUnit, error) {
	var unit model.MedicationUnit
	if err := r.db.WithContext(ctx).Where("kode_sat = ?", kodeSatuan).First(&unit).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("medication unit not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get medication unit: %w", err)
	}
	return &unit, nil
}

// Ensure SQLiteMedicationTypeRepository implements MedicationTypeRepository interface
var _ MedicationTypeRepository = (*SQLiteMedicationTypeRepository)(nil)

// SQLiteMedicationTypeRepository implements MedicationTypeRepository for SQLite database
type SQLiteMedicationTypeRepository struct {
	db *gorm.DB
}

// NewSQLiteMedicationTypeRepository creates a new SQLite medication type repository instance
func NewSQLiteMedicationTypeRepository(db *gorm.DB) *SQLiteMedicationTypeRepository {
	return &SQLiteMedicationTypeRepository{db: db}
}

// GetAll retrieves all active medication types
func (r *SQLiteMedicationTypeRepository) GetAll(ctx context.Context) ([]model.MedicationType, error) {
	var types []model.MedicationType
	if err := r.db.WithContext(ctx).Where("status = ?", "1").Order("jenis ASC").Find(&types).Error; err != nil {
		return nil, fmt.Errorf("failed to get medication types: %w", err)
	}
	return types, nil
}

// GetByKodeJenis retrieves a medication type by code
func (r *SQLiteMedicationTypeRepository) GetByKodeJenis(ctx context.Context, kodeJenis string) (*model.MedicationType, error) {
	var typ model.MedicationType
	if err := r.db.WithContext(ctx).Where("kode_jenis = ?", kodeJenis).First(&typ).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("medication type not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get medication type: %w", err)
	}
	return &typ, nil
}

// Ensure SQLiteWarehouseRepository implements WarehouseRepository interface
var _ WarehouseRepository = (*SQLiteWarehouseRepository)(nil)

// SQLiteWarehouseRepository implements WarehouseRepository for SQLite database
type SQLiteWarehouseRepository struct {
	db *gorm.DB
}

// NewSQLiteWarehouseRepository creates a new SQLite warehouse repository instance
func NewSQLiteWarehouseRepository(db *gorm.DB) *SQLiteWarehouseRepository {
	return &SQLiteWarehouseRepository{db: db}
}

// GetAll retrieves all active warehouses
func (r *SQLiteWarehouseRepository) GetAll(ctx context.Context) ([]model.Warehouse, error) {
	var warehouses []model.Warehouse
	if err := r.db.WithContext(ctx).Where("status = ?", "1").Order("nm_bangsal ASC").Find(&warehouses).Error; err != nil {
		return nil, fmt.Errorf("failed to get warehouses: %w", err)
	}
	return warehouses, nil
}

// GetByKdBangsal retrieves a warehouse by code
func (r *SQLiteWarehouseRepository) GetByKdBangsal(ctx context.Context, kdBangsal string) (*model.Warehouse, error) {
	var warehouse model.Warehouse
	if err := r.db.WithContext(ctx).Where("kd_bangsal = ?", kdBangsal).First(&warehouse).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("warehouse not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get warehouse: %w", err)
	}
	return &warehouse, nil
}
