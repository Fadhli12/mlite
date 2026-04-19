// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure SQLitePatientRepository implements PatientRepository interface
var _ PatientRepository = (*SQLitePatientRepository)(nil)

// SQLitePatientRepository implements PatientRepository for SQLite database
type SQLitePatientRepository struct {
	db *gorm.DB
}

// NewSQLitePatientRepository creates a new SQLite patient repository instance
func NewSQLitePatientRepository(db *gorm.DB) *SQLitePatientRepository {
	return &SQLitePatientRepository{db: db}
}

// Create creates a new patient in the database
func (r *SQLitePatientRepository) Create(ctx context.Context, patient *model.Patient) error {
	if err := r.db.WithContext(ctx).Create(patient).Error; err != nil {
		return fmt.Errorf("failed to create patient: %w", err)
	}
	return nil
}

// GetByNoRkmMedis retrieves a patient by medical record number from the database
func (r *SQLitePatientRepository) GetByNoRkmMedis(ctx context.Context, noRkmMedis string) (*model.Patient, error) {
	var patient model.Patient
	if err := r.db.WithContext(ctx).Preload("Payer").First(&patient, "no_rkm_medis = ?", noRkmMedis).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("patient not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get patient: %w", err)
	}
	return &patient, nil
}

// Update updates an existing patient in the database
func (r *SQLitePatientRepository) Update(ctx context.Context, patient *model.Patient) error {
	if err := r.db.WithContext(ctx).Save(patient).Error; err != nil {
		return fmt.Errorf("failed to update patient: %w", err)
	}
	return nil
}

// Delete soft-deletes a patient from the database
func (r *SQLitePatientRepository) Delete(ctx context.Context, noRkmMedis string) error {
	if err := r.db.WithContext(ctx).Where("no_rkm_medis = ?", noRkmMedis).Delete(&model.Patient{}).Error; err != nil {
		return fmt.Errorf("failed to delete patient: %w", err)
	}
	return nil
}

// Restore restores a soft-deleted patient
func (r *SQLitePatientRepository) Restore(ctx context.Context, noRkmMedis string) error {
	if err := r.db.WithContext(ctx).Model(&model.Patient{}).Unscoped().Where("no_rkm_medis = ?", noRkmMedis).Update("deleted_at", nil).Error; err != nil {
		return fmt.Errorf("failed to restore patient: %w", err)
	}
	return nil
}

// HardDelete permanently deletes a patient from the database
func (r *SQLitePatientRepository) HardDelete(ctx context.Context, noRkmMedis string) error {
	if err := r.db.WithContext(ctx).Unscoped().Where("no_rkm_medis = ?", noRkmMedis).Delete(&model.Patient{}).Error; err != nil {
		return fmt.Errorf("failed to hard delete patient: %w", err)
	}
	return nil
}

// List retrieves patients with pagination, search, and filters
func (r *SQLitePatientRepository) List(ctx context.Context, page, perPage int, search, kdPj, tglDaftarFrom, tglDaftarTo string) ([]model.Patient, int64, error) {
	var patients []model.Patient
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Patient{}).Preload("Payer")

	// Apply search filter
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("no_rkm_medis LIKE ? OR nm_pasien LIKE ? OR no_ktp LIKE ? OR alamat LIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern)
	}

	// Apply payer filter
	if kdPj != "" {
		query = query.Where("kd_pj = ?", kdPj)
	}

	// Apply date range filter
	if tglDaftarFrom != "" {
		query = query.Where("tgl_daftar >= ?", tglDaftarFrom)
	}
	if tglDaftarTo != "" {
		query = query.Where("tgl_daftar <= ?", tglDaftarTo)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count patients: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("no_rkm_medis ASC").Find(&patients).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list patients: %w", err)
	}

	return patients, total, nil
}

// ExistsByNoRkmMedis checks if a patient exists by medical record number
func (r *SQLitePatientRepository) ExistsByNoRkmMedis(ctx context.Context, noRkmMedis string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Patient{}).Where("no_rkm_medis = ?", noRkmMedis).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check patient existence: %w", err)
	}
	return count > 0, nil
}

// Count counts all patients matching optional search criteria
func (r *SQLitePatientRepository) Count(ctx context.Context, search string) (int64, error) {
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Patient{})

	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("no_rkm_medis LIKE ? OR nm_pasien LIKE ? OR no_ktp LIKE ?",
			searchPattern, searchPattern, searchPattern)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count patients: %w", err)
	}

	return total, nil
}

// GenerateNoRkmMedis generates a new medical record number
func (r *SQLitePatientRepository) GenerateNoRkmMedis(ctx context.Context) (string, error) {
	var maxNoRkmMedis string

	// Get the current max no_rkm_medis from the sequence table
	if err := r.db.WithContext(ctx).Raw("SELECT no_rkm_medis FROM set_no_rkm_medis LIMIT 1").Scan(&maxNoRkmMedis).Error; err != nil {
		// If table doesn't exist or is empty, start from "000001"
		return "000001", nil
	}

	// Increment the number
	if maxNoRkmMedis == "" {
		return "000001", nil
	}

	// Parse and increment
	var num int
	_, err := fmt.Sscanf(maxNoRkmMedis, "%d", &num)
	if err != nil {
		return "000001", nil
	}
	num++
	return fmt.Sprintf("%06d", num), nil
}
