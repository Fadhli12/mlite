// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure MySQLMedicationRepository implements MedicationRepository interface
var _ MedicationRepository = (*MySQLMedicationRepository)(nil)

// MySQLMedicationRepository implements MedicationRepository for MySQL database
type MySQLMedicationRepository struct {
	db *gorm.DB
}

// NewMySQLMedicationRepository creates a new MySQL medication repository instance
func NewMySQLMedicationRepository(db *gorm.DB) *MySQLMedicationRepository {
	return &MySQLMedicationRepository{db: db}
}

// Create creates a new medication in the database
func (r *MySQLMedicationRepository) Create(ctx context.Context, medication *model.Medication) error {
	if err := r.db.WithContext(ctx).Create(medication).Error; err != nil {
		return fmt.Errorf("failed to create medication: %w", err)
	}
	return nil
}

// GetByKodeBrng retrieves a medication by code from the database
func (r *MySQLMedicationRepository) GetByKodeBrng(ctx context.Context, kodeBrng string) (*model.Medication, error) {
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
func (r *MySQLMedicationRepository) Update(ctx context.Context, medication *model.Medication) error {
	if err := r.db.WithContext(ctx).Save(medication).Error; err != nil {
		return fmt.Errorf("failed to update medication: %w", err)
	}
	return nil
}

// Delete soft-deletes a medication from the database
func (r *MySQLMedicationRepository) Delete(ctx context.Context, kodeBrng string) error {
	if err := r.db.WithContext(ctx).Where("kode_brng = ?", kodeBrng).Delete(&model.Medication{}).Error; err != nil {
		return fmt.Errorf("failed to delete medication: %w", err)
	}
	return nil
}

// Restore restores a soft-deleted medication
func (r *MySQLMedicationRepository) Restore(ctx context.Context, kodeBrng string) error {
	if err := r.db.WithContext(ctx).Model(&model.Medication{}).Unscoped().Where("kode_brng = ?", kodeBrng).Update("deleted_at", nil).Error; err != nil {
		return fmt.Errorf("failed to restore medication: %w", err)
	}
	return nil
}

// List retrieves medications with pagination, search, and filters
func (r *MySQLMedicationRepository) List(ctx context.Context, page, perPage int, search, jenis string) ([]model.Medication, int64, error) {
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
func (r *MySQLMedicationRepository) ExistsByKodeBrng(ctx context.Context, kodeBrng string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Medication{}).Where("kode_brng = ?", kodeBrng).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check medication existence: %w", err)
	}
	return count > 0, nil
}

// Count counts all medications matching optional search criteria
func (r *MySQLMedicationRepository) Count(ctx context.Context, search string) (int64, error) {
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
func (r *MySQLMedicationRepository) Search(ctx context.Context, query string, limit int) ([]model.Medication, error) {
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

// Ensure MySQLWarehouseStockRepository implements WarehouseStockRepository interface
var _ WarehouseStockRepository = (*MySQLWarehouseStockRepository)(nil)

// MySQLWarehouseStockRepository implements WarehouseStockRepository for MySQL database
type MySQLWarehouseStockRepository struct {
	db *gorm.DB
}

// NewMySQLWarehouseStockRepository creates a new MySQL warehouse stock repository instance
func NewMySQLWarehouseStockRepository(db *gorm.DB) *MySQLWarehouseStockRepository {
	return &MySQLWarehouseStockRepository{db: db}
}

// GetStockByMedication gets stock for a medication in a specific warehouse
func (r *MySQLWarehouseStockRepository) GetStockByMedication(ctx context.Context, kodeBrng, kdBangsal string) (*model.WarehouseStock, error) {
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
func (r *MySQLWarehouseStockRepository) UpdateStock(ctx context.Context, kodeBrng, kdBangsal string, quantity float64) error {
	if err := r.db.WithContext(ctx).
		Model(&model.WarehouseStock{}).
		Where("kode_brng = ? AND kd_bangsal = ?", kodeBrng, kdBangsal).
		Update("stok", quantity).Error; err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}
	return nil
}

// ListStockByWarehouse lists all medications in a warehouse
func (r *MySQLWarehouseStockRepository) ListStockByWarehouse(ctx context.Context, kdBangsal string, page, perPage int) ([]model.WarehouseStock, int64, error) {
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

// Ensure MySQLMedicationRuleRepository implements MedicationRuleRepository interface
var _ MedicationRuleRepository = (*MySQLMedicationRuleRepository)(nil)

// MySQLMedicationRuleRepository implements MedicationRuleRepository for MySQL database
type MySQLMedicationRuleRepository struct {
	db *gorm.DB
}

// NewMySQLMedicationRuleRepository creates a new MySQL medication rule repository instance
func NewMySQLMedicationRuleRepository(db *gorm.DB) *MySQLMedicationRuleRepository {
	return &MySQLMedicationRuleRepository{db: db}
}

// GetRulesByNoRawat retrieves dosing rules for a visit
func (r *MySQLMedicationRuleRepository) GetRulesByNoRawat(ctx context.Context, noRawat string) ([]model.MedicationRule, error) {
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
func (r *MySQLMedicationRuleRepository) CreateRule(ctx context.Context, rule *model.MedicationRule) error {
	if err := r.db.WithContext(ctx).Create(rule).Error; err != nil {
		return fmt.Errorf("failed to create medication rule: %w", err)
	}
	return nil
}

// GetMasterRules retrieves all master dosing templates
func (r *MySQLMedicationRuleRepository) GetMasterRules(ctx context.Context) ([]model.MasterMedicationRule, error) {
	var rules []model.MasterMedicationRule
	if err := r.db.WithContext(ctx).Order("aturan ASC").Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("failed to get master rules: %w", err)
	}
	return rules, nil
}

// SearchMasterRules searches master dosing templates
func (r *MySQLMedicationRuleRepository) SearchMasterRules(ctx context.Context, query string, limit int) ([]model.MasterMedicationRule, error) {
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

// Ensure MySQLMedicationUnitRepository implements MedicationUnitRepository interface
var _ MedicationUnitRepository = (*MySQLMedicationUnitRepository)(nil)

// MySQLMedicationUnitRepository implements MedicationUnitRepository for MySQL database
type MySQLMedicationUnitRepository struct {
	db *gorm.DB
}

// NewMySQLMedicationUnitRepository creates a new MySQL medication unit repository instance
func NewMySQLMedicationUnitRepository(db *gorm.DB) *MySQLMedicationUnitRepository {
	return &MySQLMedicationUnitRepository{db: db}
}

// GetAll retrieves all active medication units
func (r *MySQLMedicationUnitRepository) GetAll(ctx context.Context) ([]model.MedicationUnit, error) {
	var units []model.MedicationUnit
	if err := r.db.WithContext(ctx).Where("status = ?", "1").Order("satuan ASC").Find(&units).Error; err != nil {
		return nil, fmt.Errorf("failed to get medication units: %w", err)
	}
	return units, nil
}

// GetByKodeSatuan retrieves a medication unit by code
func (r *MySQLMedicationUnitRepository) GetByKodeSatuan(ctx context.Context, kodeSatuan string) (*model.MedicationUnit, error) {
	var unit model.MedicationUnit
	if err := r.db.WithContext(ctx).Where("kode_sat = ?", kodeSatuan).First(&unit).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("medication unit not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get medication unit: %w", err)
	}
	return &unit, nil
}

// Ensure MySQLMedicationTypeRepository implements MedicationTypeRepository interface
var _ MedicationTypeRepository = (*MySQLMedicationTypeRepository)(nil)

// MySQLMedicationTypeRepository implements MedicationTypeRepository for MySQL database
type MySQLMedicationTypeRepository struct {
	db *gorm.DB
}

// NewMySQLMedicationTypeRepository creates a new MySQL medication type repository instance
func NewMySQLMedicationTypeRepository(db *gorm.DB) *MySQLMedicationTypeRepository {
	return &MySQLMedicationTypeRepository{db: db}
}

// GetAll retrieves all active medication types
func (r *MySQLMedicationTypeRepository) GetAll(ctx context.Context) ([]model.MedicationType, error) {
	var types []model.MedicationType
	if err := r.db.WithContext(ctx).Where("status = ?", "1").Order("jenis ASC").Find(&types).Error; err != nil {
		return nil, fmt.Errorf("failed to get medication types: %w", err)
	}
	return types, nil
}

// GetByKodeJenis retrieves a medication type by code
func (r *MySQLMedicationTypeRepository) GetByKodeJenis(ctx context.Context, kodeJenis string) (*model.MedicationType, error) {
	var typ model.MedicationType
	if err := r.db.WithContext(ctx).Where("kode_jenis = ?", kodeJenis).First(&typ).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("medication type not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get medication type: %w", err)
	}
	return &typ, nil
}

// Ensure MySQLWarehouseRepository implements WarehouseRepository interface
var _ WarehouseRepository = (*MySQLWarehouseRepository)(nil)

// MySQLWarehouseRepository implements WarehouseRepository for MySQL database
type MySQLWarehouseRepository struct {
	db *gorm.DB
}

// NewMySQLWarehouseRepository creates a new MySQL warehouse repository instance
func NewMySQLWarehouseRepository(db *gorm.DB) *MySQLWarehouseRepository {
	return &MySQLWarehouseRepository{db: db}
}

// GetAll retrieves all active warehouses
func (r *MySQLWarehouseRepository) GetAll(ctx context.Context) ([]model.Warehouse, error) {
	var warehouses []model.Warehouse
	if err := r.db.WithContext(ctx).Where("status = ?", "1").Order("nm_bangsal ASC").Find(&warehouses).Error; err != nil {
		return nil, fmt.Errorf("failed to get warehouses: %w", err)
	}
	return warehouses, nil
}

// GetByKdBangsal retrieves a warehouse by code
func (r *MySQLWarehouseRepository) GetByKdBangsal(ctx context.Context, kdBangsal string) (*model.Warehouse, error) {
	var warehouse model.Warehouse
	if err := r.db.WithContext(ctx).Where("kd_bangsal = ?", kdBangsal).First(&warehouse).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("warehouse not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get warehouse: %w", err)
	}
	return &warehouse, nil
}
