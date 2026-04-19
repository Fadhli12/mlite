// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure MySQLRegistrationRepository implements RegistrationRepository interface
var _ RegistrationRepository = (*MySQLRegistrationRepository)(nil)

// MySQLRegistrationRepository implements RegistrationRepository for MySQL database
type MySQLRegistrationRepository struct {
	db *gorm.DB
}

// NewMySQLRegistrationRepository creates a new MySQL registration repository instance
func NewMySQLRegistrationRepository(db *gorm.DB) *MySQLRegistrationRepository {
	return &MySQLRegistrationRepository{db: db}
}

// Create creates a new registration in the database
func (r *MySQLRegistrationRepository) Create(ctx context.Context, registration *model.Registration) error {
	if err := r.db.WithContext(ctx).Create(registration).Error; err != nil {
		return fmt.Errorf("failed to create registration: %w", err)
	}
	return nil
}

// GetByNoRawat retrieves a registration by visit number from the database
func (r *MySQLRegistrationRepository) GetByNoRawat(ctx context.Context, noRawat string) (*model.Registration, error) {
	var registration model.Registration
	if err := r.db.WithContext(ctx).
		Preload("Doctor").
		Preload("Doctor.Specialist").
		Preload("Patient").
		Preload("Poly").
		Preload("Payer").
		First(&registration, "no_rawat = ?", noRawat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("registration not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get registration: %w", err)
	}
	return &registration, nil
}

// GetByNoReg retrieves registrations by registration number from the database
func (r *MySQLRegistrationRepository) GetByNoReg(ctx context.Context, noReg string) ([]model.Registration, error) {
	var registrations []model.Registration
	if err := r.db.WithContext(ctx).
		Preload("Doctor").
		Preload("Doctor.Specialist").
		Preload("Patient").
		Preload("Poly").
		Preload("Payer").
		Where("no_reg = ?", noReg).
		Find(&registrations).Error; err != nil {
		return nil, fmt.Errorf("failed to get registrations: %w", err)
	}
	return registrations, nil
}

// Update updates an existing registration in the database
func (r *MySQLRegistrationRepository) Update(ctx context.Context, registration *model.Registration) error {
	if err := r.db.WithContext(ctx).Save(registration).Error; err != nil {
		return fmt.Errorf("failed to update registration: %w", err)
	}
	return nil
}

// Delete soft-deletes a registration from the database
func (r *MySQLRegistrationRepository) Delete(ctx context.Context, noRawat string) error {
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Delete(&model.Registration{}).Error; err != nil {
		return fmt.Errorf("failed to delete registration: %w", err)
	}
	return nil
}

// Restore restores a soft-deleted registration
func (r *MySQLRegistrationRepository) Restore(ctx context.Context, noRawat string) error {
	if err := r.db.WithContext(ctx).Model(&model.Registration{}).Unscoped().Where("no_rawat = ?", noRawat).Update("deleted_at", nil).Error; err != nil {
		return fmt.Errorf("failed to restore registration: %w", err)
	}
	return nil
}

// HardDelete permanently deletes a registration from the database
func (r *MySQLRegistrationRepository) HardDelete(ctx context.Context, noRawat string) error {
	if err := r.db.WithContext(ctx).Unscoped().Where("no_rawat = ?", noRawat).Delete(&model.Registration{}).Error; err != nil {
		return fmt.Errorf("failed to hard delete registration: %w", err)
	}
	return nil
}

// List retrieves registrations with pagination and filters
func (r *MySQLRegistrationRepository) List(ctx context.Context, page, perPage int, date, kdPoli, kdDokter string) ([]model.Registration, int64, error) {
	var registrations []model.Registration
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Registration{}).
		Preload("Doctor").
		Preload("Doctor.Specialist").
		Preload("Patient").
		Preload("Poly").
		Preload("Payer")

	// Apply date filter
	if date != "" {
		query = query.Where("tgl_registrasi = ?", date)
	}

	// Apply polyclinic filter
	if kdPoli != "" {
		query = query.Where("kd_poli = ?", kdPoli)
	}

	// Apply doctor filter
	if kdDokter != "" {
		query = query.Where("kd_dokter = ?", kdDokter)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count registrations: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("tgl_registrasi DESC, jam_reg DESC").Find(&registrations).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list registrations: %w", err)
	}

	return registrations, total, nil
}

// ExistsByNoRawat checks if a registration exists by visit number
func (r *MySQLRegistrationRepository) ExistsByNoRawat(ctx context.Context, noRawat string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Registration{}).Where("no_rawat = ?", noRawat).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check registration existence: %w", err)
	}
	return count > 0, nil
}

// Count counts all registrations matching optional filter criteria
func (r *MySQLRegistrationRepository) Count(ctx context.Context, date, kdPoli string) (int64, error) {
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Registration{})

	if date != "" {
		query = query.Where("tgl_registrasi = ?", date)
	}

	if kdPoli != "" {
		query = query.Where("kd_poli = ?", kdPoli)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count registrations: %w", err)
	}

	return total, nil
}

// GenerateNoRawat generates a new visit number
func (r *MySQLRegistrationRepository) GenerateNoRawat(ctx context.Context) (string, error) {
	// Format: YYYY/MM/DD/XXXX where XXXX is sequence
	today := time.Now()
	prefix := today.Format("2006/01/02/")

	var maxNoRawat string
	var count int64

	// Count registrations for today
	if err := r.db.WithContext(ctx).Model(&model.Registration{}).
		Where("no_rawat LIKE ?", prefix+"%").
		Count(&count).Error; err != nil {
		// If error, start from 0001
		return prefix + "0001", nil
	}

	// Get the current max no_rawat for today
	if err := r.db.WithContext(ctx).Raw(
		"SELECT no_rawat FROM reg_periksa WHERE no_rawat LIKE ? ORDER BY no_rawat DESC LIMIT 1",
		prefix+"%").Scan(&maxNoRawat).Error; err != nil {
		return prefix + "0001", nil
	}

	if maxNoRawat == "" {
		return prefix + "0001", nil
	}

	// Extract sequence number and increment
	seq := count + 1
	return fmt.Sprintf("%s%04d", prefix, seq), nil
}
