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

// Ensure SQLiteModuleRepository implements ModuleRepository interface
var _ ModuleRepository = (*SQLiteModuleRepository)(nil)

// SQLiteModuleRepository implements ModuleRepository for SQLite database
type SQLiteModuleRepository struct {
	db *gorm.DB
}

// NewSQLiteModuleRepository creates a new SQLite module repository instance
func NewSQLiteModuleRepository(db *gorm.DB) *SQLiteModuleRepository {
	return &SQLiteModuleRepository{db: db}
}

// Create creates a new module in the database
func (r *SQLiteModuleRepository) Create(ctx context.Context, module *model.Module) error {
	module.CreatedAt = time.Now()
	module.UpdatedAt = time.Now()
	if err := r.db.WithContext(ctx).Create(module).Error; err != nil {
		return fmt.Errorf("failed to create module: %w", err)
	}
	return nil
}

// GetByID retrieves a module by ID from the database
func (r *SQLiteModuleRepository) GetByID(ctx context.Context, id uint) (*model.Module, error) {
	var module model.Module
	if err := r.db.WithContext(ctx).First(&module, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("module not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get module by ID: %w", err)
	}
	return &module, nil
}

// GetByName retrieves a module by name from the database
func (r *SQLiteModuleRepository) GetByName(ctx context.Context, name string) (*model.Module, error) {
	var module model.Module
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&module).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("module not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get module by name: %w", err)
	}
	return &module, nil
}

// Update updates an existing module in the database
func (r *SQLiteModuleRepository) Update(ctx context.Context, module *model.Module) error {
	module.UpdatedAt = time.Now()
	if err := r.db.WithContext(ctx).Save(module).Error; err != nil {
		return fmt.Errorf("failed to update module: %w", err)
	}
	return nil
}

// Delete soft-deletes a module from the database
func (r *SQLiteModuleRepository) Delete(ctx context.Context, id uint) error {
	if err := r.db.WithContext(ctx).Delete(&model.Module{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete module: %w", err)
	}
	return nil
}

// List retrieves all modules from the database
func (r *SQLiteModuleRepository) List(ctx context.Context) ([]model.Module, error) {
	var modules []model.Module
	if err := r.db.WithContext(ctx).Order("name ASC").Find(&modules).Error; err != nil {
		return nil, fmt.Errorf("failed to list modules: %w", err)
	}
	return modules, nil
}

// ListByCategory retrieves modules by category from the database
func (r *SQLiteModuleRepository) ListByCategory(ctx context.Context, category string) ([]model.Module, error) {
	var modules []model.Module
	if err := r.db.WithContext(ctx).Where("category = ?", category).Order("name ASC").Find(&modules).Error; err != nil {
		return nil, fmt.Errorf("failed to list modules by category: %w", err)
	}
	return modules, nil
}

// ListEnabled retrieves all enabled modules from the database
func (r *SQLiteModuleRepository) ListEnabled(ctx context.Context) ([]model.Module, error) {
	var modules []model.Module
	if err := r.db.WithContext(ctx).Where("enabled = ?", true).Order("name ASC").Find(&modules).Error; err != nil {
		return nil, fmt.Errorf("failed to list enabled modules: %w", err)
	}
	return modules, nil
}

// Enable enables a module by name
func (r *SQLiteModuleRepository) Enable(ctx context.Context, name string) error {
	result := r.db.WithContext(ctx).Model(&model.Module{}).Where("name = ?", name).Updates(map[string]interface{}{
		"enabled":    true,
		"updated_at": time.Now(),
	})
	if result.Error != nil {
		return fmt.Errorf("failed to enable module: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Disable disables a module by name
func (r *SQLiteModuleRepository) Disable(ctx context.Context, name string) error {
	result := r.db.WithContext(ctx).Model(&model.Module{}).Where("name = ?", name).Updates(map[string]interface{}{
		"enabled":    false,
		"updated_at": time.Now(),
	})
	if result.Error != nil {
		return fmt.Errorf("failed to disable module: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// ExistsByName checks if a module exists by name
func (r *SQLiteModuleRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Module{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check module existence: %w", err)
	}
	return count > 0, nil
}

// Count counts all modules
func (r *SQLiteModuleRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Module{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count modules: %w", err)
	}
	return count, nil
}
