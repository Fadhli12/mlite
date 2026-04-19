// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure MySQLPoliklinikRepository implements PoliklinikRepository interface
var _ PoliklinikRepository = (*MySQLPoliklinikRepository)(nil)

// MySQLPoliklinikRepository implements PoliklinikRepository for MySQL database
type MySQLPoliklinikRepository struct {
	db *gorm.DB
}

// NewMySQLPoliklinikRepository creates a new MySQL poliklinik repository instance
func NewMySQLPoliklinikRepository(db *gorm.DB) *MySQLPoliklinikRepository {
	return &MySQLPoliklinikRepository{db: db}
}

// GetAll retrieves all active polikliniks from the database
func (r *MySQLPoliklinikRepository) GetAll(ctx context.Context) ([]model.Poliklinik, error) {
	var polikliniks []model.Poliklinik
	if err := r.db.WithContext(ctx).Where("status = ?", "1").Find(&polikliniks).Error; err != nil {
		return nil, fmt.Errorf("failed to get polikliniks: %w", err)
	}
	return polikliniks, nil
}

// GetByKdPoli retrieves a poliklinik by code from the database
func (r *MySQLPoliklinikRepository) GetByKdPoli(ctx context.Context, kdPoli string) (*model.Poliklinik, error) {
	var poliklinik model.Poliklinik
	if err := r.db.WithContext(ctx).First(&poliklinik, "kd_poli = ?", kdPoli).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("poliklinik not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get poliklinik: %w", err)
	}
	return &poliklinik, nil
}

// List retrieves polikliniks with pagination and search from the database
func (r *MySQLPoliklinikRepository) List(ctx context.Context, page, perPage int, search string) ([]model.Poliklinik, int64, error) {
	var polikliniks []model.Poliklinik
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Poliklinik{})

	// Apply search filter
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("kd_poli LIKE ? OR nm_poli LIKE ?", searchPattern, searchPattern)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count polikliniks: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("nm_poli ASC").Find(&polikliniks).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list polikliniks: %w", err)
	}

	return polikliniks, total, nil
}
