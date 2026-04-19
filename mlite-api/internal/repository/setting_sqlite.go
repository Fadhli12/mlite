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

// Ensure SQLiteSettingRepository implements SettingRepository interface
var _ SettingRepository = (*SQLiteSettingRepository)(nil)

// SQLiteSettingRepository implements SettingRepository for SQLite database
type SQLiteSettingRepository struct {
	db *gorm.DB
}

// NewSQLiteSettingRepository creates a new SQLite setting repository instance
func NewSQLiteSettingRepository(db *gorm.DB) *SQLiteSettingRepository {
	return &SQLiteSettingRepository{db: db}
}

// Create creates a new setting in the database
func (r *SQLiteSettingRepository) Create(ctx context.Context, setting *model.Setting) error {
	setting.CreatedAt = time.Now()
	setting.UpdatedAt = time.Now()
	if err := r.db.WithContext(ctx).Create(setting).Error; err != nil {
		return fmt.Errorf("failed to create setting: %w", err)
	}
	return nil
}

// GetByID retrieves a setting by ID from the database
func (r *SQLiteSettingRepository) GetByID(ctx context.Context, id uint) (*model.Setting, error) {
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
func (r *SQLiteSettingRepository) GetByKey(ctx context.Context, module, key string) (*model.Setting, error) {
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
func (r *SQLiteSettingRepository) GetByModule(ctx context.Context, module string) ([]model.Setting, error) {
	var settings []model.Setting
	if err := r.db.WithContext(ctx).Where("module = ?", module).Order("key ASC").Find(&settings).Error; err != nil {
		return nil, fmt.Errorf("failed to get settings by module: %w", err)
	}
	return settings, nil
}

// GetAll retrieves all settings from the database
func (r *SQLiteSettingRepository) GetAll(ctx context.Context) ([]model.Setting, error) {
	var settings []model.Setting
	if err := r.db.WithContext(ctx).Order("module ASC, key ASC").Find(&settings).Error; err != nil {
		return nil, fmt.Errorf("failed to get all settings: %w", err)
	}
	return settings, nil
}

// Update updates an existing setting in the database
func (r *SQLiteSettingRepository) Update(ctx context.Context, setting *model.Setting) error {
	setting.UpdatedAt = time.Now()
	if err := r.db.WithContext(ctx).Save(setting).Error; err != nil {
		return fmt.Errorf("failed to update setting: %w", err)
	}
	return nil
}

// Upsert creates or updates a setting
func (r *SQLiteSettingRepository) Upsert(ctx context.Context, setting *model.Setting) error {
	// SQLite uses INSERT OR REPLACE
	exists, err := r.ExistsByKey(ctx, setting.Module, setting.Key)
	if err != nil {
		return fmt.Errorf("failed to check setting existence: %w", err)
	}

	if exists {
		// Update existing
		existing, err := r.GetByKey(ctx, setting.Module, setting.Key)
		if err != nil {
			return fmt.Errorf("failed to get existing setting: %w", err)
		}
		setting.ID = existing.ID
		setting.CreatedAt = existing.CreatedAt
		return r.Update(ctx, setting)
	}

	// Create new
	return r.Create(ctx, setting)
}

// UpsertBatch creates or updates multiple settings
func (r *SQLiteSettingRepository) UpsertBatch(ctx context.Context, settings []model.Setting) error {
	if len(settings) == 0 {
		return nil
	}

	// Use transaction for batch operations
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range settings {
			exists, err := func() (bool, error) {
				var count int64
				if err := tx.Model(&model.Setting{}).Where("module = ? AND key = ?", settings[i].Module, settings[i].Key).Count(&count).Error; err != nil {
					return false, err
				}
				return count > 0, nil
			}()
			if err != nil {
				return fmt.Errorf("failed to check setting existence: %w", err)
			}

			settings[i].UpdatedAt = time.Now()
			if exists {
				// Update existing
				var existing model.Setting
				if err := tx.Where("module = ? AND key = ?", settings[i].Module, settings[i].Key).First(&existing).Error; err != nil {
					return fmt.Errorf("failed to get existing setting: %w", err)
				}
				settings[i].ID = existing.ID
				settings[i].CreatedAt = existing.CreatedAt
				if err := tx.Save(&settings[i]).Error; err != nil {
					return fmt.Errorf("failed to update setting %s.%s: %w", settings[i].Module, settings[i].Key, err)
				}
			} else {
				// Create new
				settings[i].CreatedAt = time.Now()
				if err := tx.Create(&settings[i]).Error; err != nil {
					return fmt.Errorf("failed to create setting %s.%s: %w", settings[i].Module, settings[i].Key, err)
				}
			}
		}
		return nil
	})
}

// Delete soft-deletes a setting from the database
func (r *SQLiteSettingRepository) Delete(ctx context.Context, id uint) error {
	if err := r.db.WithContext(ctx).Delete(&model.Setting{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete setting: %w", err)
	}
	return nil
}

// DeleteByKey soft-deletes a setting by module and key from the database
func (r *SQLiteSettingRepository) DeleteByKey(ctx context.Context, module, key string) error {
	if err := r.db.WithContext(ctx).Where("module = ? AND key = ?", module, key).Delete(&model.Setting{}).Error; err != nil {
		return fmt.Errorf("failed to delete setting by key: %w", err)
	}
	return nil
}

// ExistsByKey checks if a setting exists by module and key
func (r *SQLiteSettingRepository) ExistsByKey(ctx context.Context, module, key string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Setting{}).Where("module = ? AND key = ?", module, key).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check setting existence: %w", err)
	}
	return count > 0, nil
}
