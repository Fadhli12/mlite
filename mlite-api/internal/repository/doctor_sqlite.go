// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure SQLiteDoctorRepository implements DoctorRepository interface
var _ DoctorRepository = (*SQLiteDoctorRepository)(nil)

// SQLiteDoctorRepository implements DoctorRepository for SQLite database
type SQLiteDoctorRepository struct {
	db *gorm.DB
}

// NewSQLiteDoctorRepository creates a new SQLite doctor repository instance
func NewSQLiteDoctorRepository(db *gorm.DB) *SQLiteDoctorRepository {
	return &SQLiteDoctorRepository{db: db}
}

// GetAll retrieves all active doctors from the database
func (r *SQLiteDoctorRepository) GetAll(ctx context.Context) ([]model.Doctor, error) {
	var doctors []model.Doctor
	if err := r.db.WithContext(ctx).Preload("Specialist").Where("status = ?", "1").Find(&doctors).Error; err != nil {
		return nil, fmt.Errorf("failed to get doctors: %w", err)
	}
	return doctors, nil
}

// GetByKdDokter retrieves a doctor by code from the database
func (r *SQLiteDoctorRepository) GetByKdDokter(ctx context.Context, kdDokter string) (*model.Doctor, error) {
	var doctor model.Doctor
	if err := r.db.WithContext(ctx).Preload("Specialist").First(&doctor, "kd_dokter = ?", kdDokter).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("doctor not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get doctor: %w", err)
	}
	return &doctor, nil
}

// List retrieves doctors with pagination and search from the database
func (r *SQLiteDoctorRepository) List(ctx context.Context, page, perPage int, search string) ([]model.Doctor, int64, error) {
	var doctors []model.Doctor
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Doctor{}).Preload("Specialist")

	// Apply search filter
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("kd_dokter LIKE ? OR nm_dokter LIKE ?", searchPattern, searchPattern)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count doctors: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("nm_dokter ASC").Find(&doctors).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list doctors: %w", err)
	}

	return doctors, total, nil
}
