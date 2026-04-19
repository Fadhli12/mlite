// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure SQLiteSpecialistRepository implements SpecialistRepository interface
var _ SpecialistRepository = (*SQLiteSpecialistRepository)(nil)

// SQLiteSpecialistRepository implements SpecialistRepository for SQLite database
type SQLiteSpecialistRepository struct {
	db *gorm.DB
}

// NewSQLiteSpecialistRepository creates a new SQLite specialist repository instance
func NewSQLiteSpecialistRepository(db *gorm.DB) *SQLiteSpecialistRepository {
	return &SQLiteSpecialistRepository{db: db}
}

// GetAll retrieves all specialists from the database
func (r *SQLiteSpecialistRepository) GetAll(ctx context.Context) ([]model.Specialist, error) {
	var specialists []model.Specialist
	if err := r.db.WithContext(ctx).Find(&specialists).Error; err != nil {
		return nil, fmt.Errorf("failed to get specialists: %w", err)
	}
	return specialists, nil
}

// GetByKdSps retrieves a specialist by code from the database
func (r *SQLiteSpecialistRepository) GetByKdSps(ctx context.Context, kdSps string) (*model.Specialist, error) {
	var specialist model.Specialist
	if err := r.db.WithContext(ctx).First(&specialist, "kd_sps = ?", kdSps).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("specialist not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get specialist: %w", err)
	}
	return &specialist, nil
}

// List retrieves specialists with pagination and search from the database
func (r *SQLiteSpecialistRepository) List(ctx context.Context, page, perPage int, search string) ([]model.Specialist, int64, error) {
	var specialists []model.Specialist
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Specialist{})

	// Apply search filter
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("kd_sps LIKE ? OR nm_sps LIKE ?", searchPattern, searchPattern)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count specialists: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("nm_sps ASC").Find(&specialists).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list specialists: %w", err)
	}

	return specialists, total, nil
}
