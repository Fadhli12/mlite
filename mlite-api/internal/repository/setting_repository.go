// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// SettingRepository defines the interface for setting data operations
type SettingRepository interface {
	// Create creates a new setting
	Create(ctx context.Context, setting *model.Setting) error

	// GetByID retrieves a setting by ID
	GetByID(ctx context.Context, id uint) (*model.Setting, error)

	// GetByKey retrieves a setting by module and key
	GetByKey(ctx context.Context, module, key string) (*model.Setting, error)

	// GetByModule retrieves all settings for a module
	GetByModule(ctx context.Context, module string) ([]model.Setting, error)

	// GetAll retrieves all settings
	GetAll(ctx context.Context) ([]model.Setting, error)

	// Update updates an existing setting
	Update(ctx context.Context, setting *model.Setting) error

	// Upsert creates or updates a setting
	Upsert(ctx context.Context, setting *model.Setting) error

	// UpsertBatch creates or updates multiple settings
	UpsertBatch(ctx context.Context, settings []model.Setting) error

	// Delete soft-deletes a setting
	Delete(ctx context.Context, id uint) error

	// DeleteByKey soft-deletes a setting by module and key
	DeleteByKey(ctx context.Context, module, key string) error

	// ExistsByKey checks if a setting exists by module and key
	ExistsByKey(ctx context.Context, module, key string) (bool, error)
}
