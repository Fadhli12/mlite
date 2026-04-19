// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Ensure MySQLSettingRepository implements SettingRepository interface
var _ SettingRepository = (*MySQLSettingRepository)(nil)

// MySQLSettingRepository implements SettingRepository for MySQL database
type MySQLSettingRepository struct {
	db *gorm.DB
}

// NewMySQLSettingRepository creates a new MySQL setting repository instance
func NewMySQLSettingRepository(db *gorm.DB) *MySQLSettingRepository {
	return &MySQLSettingRepository{db: db}
}

// Create creates a new setting in the database
func (r *MySQLSettingRepository) Create(ctx context.Context, setting *model.Setting) error {
	if err := r.db.WithContext(ctx).Create(setting).Error; err != nil {
		return fmt.Errorf("failed to create setting: %w", err)
	}
	return nil
}

// GetByID retrieves a setting by ID from the database
func (r *MySQLSettingRepository) GetByID(ctx context.Context, id uint) (*model.Setting, error) {
	var setting model.Setting
	if err := r.db.WithContext(ctx).First(&setting, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("setting not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get setting by ID: %w", err)
	}
	return &setting, nil
}

// GetByKey retrieves a setting by module and key from the database
func (r *MySQLSettingRepository) GetByKey(ctx context.Context, module, key string) (*model.Setting, error) {
	var setting model.Setting
	if err := r.db.WithContext(ctx).Where("module = ? AND key = ?", module, key).First(&setting).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("setting not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get setting by key: %w", err)
	}
	return &setting, nil
}

// GetByModule retrieves all settings for a module from the database
func (r *MySQLSettingRepository) GetByModule(ctx context.Context, module string) ([]model.Setting, error) {
	var settings []model.Setting
	if err := r.db.WithContext(ctx).Where("module = ?", module).Order("key ASC").Find(&settings).Error; err != nil {
		return nil, fmt.Errorf("failed to get settings by module: %w", err)
	}
	return settings, nil
}

// GetAll retrieves all settings from the database
func (r *MySQLSettingRepository) GetAll(ctx context.Context) ([]model.Setting, error) {
	var settings []model.Setting
	if err := r.db.WithContext(ctx).Order("module ASC, key ASC").Find(&settings).Error; err != nil {
		return nil, fmt.Errorf("failed to get all settings: %w", err)
	}
	return settings, nil
}

// Update updates an existing setting in the database
func (r *MySQLSettingRepository) Update(ctx context.Context, setting *model.Setting) error {
	if err := r.db.WithContext(ctx).Save(setting).Error; err != nil {
		return fmt.Errorf("failed to update setting: %w", err)
	}
	return nil
}

// Upsert creates or updates a setting using ON DUPLICATE KEY UPDATE
func (r *MySQLSettingRepository) Upsert(ctx context.Context, setting *model.Setting) error {
	if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "module"}, {Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "type", "options", "updated_at"}),
	}).Create(setting).Error; err != nil {
		return fmt.Errorf("failed to upsert setting: %w", err)
	}
	return nil
}

// UpsertBatch creates or updates multiple settings
func (r *MySQLSettingRepository) UpsertBatch(ctx context.Context, settings []model.Setting) error {
	if len(settings) == 0 {
		return nil
	}

	// Use transaction for batch operations
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range settings {
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "module"}, {Name: "key"}},
				DoUpdates: clause.AssignmentColumns([]string{"value", "type", "options", "updated_at"}),
			}).Create(&settings[i]).Error; err != nil {
				return fmt.Errorf("failed to upsert setting %s.%s: %w", settings[i].Module, settings[i].Key, err)
			}
		}
		return nil
	})
}

// Delete soft-deletes a setting from the database
func (r *MySQLSettingRepository) Delete(ctx context.Context, id uint) error {
	if err := r.db.WithContext(ctx).Delete(&model.Setting{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete setting: %w", err)
	}
	return nil
}

// DeleteByKey soft-deletes a setting by module and key from the database
func (r *MySQLSettingRepository) DeleteByKey(ctx context.Context, module, key string) error {
	if err := r.db.WithContext(ctx).Where("module = ? AND key = ?", module, key).Delete(&model.Setting{}).Error; err != nil {
		return fmt.Errorf("failed to delete setting by key: %w", err)
	}
	return nil
}

// ExistsByKey checks if a setting exists by module and key
func (r *MySQLSettingRepository) ExistsByKey(ctx context.Context, module, key string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Setting{}).Where("module = ? AND key = ?", module, key).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check setting existence: %w", err)
	}
	return count > 0, nil
}
