// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// ModuleRepository defines the interface for module data operations
type ModuleRepository interface {
	// Create creates a new module
	Create(ctx context.Context, module *model.Module) error

	// GetByID retrieves a module by ID
	GetByID(ctx context.Context, id uint) (*model.Module, error)

	// GetByName retrieves a module by name
	GetByName(ctx context.Context, name string) (*model.Module, error)

	// Update updates an existing module
	Update(ctx context.Context, module *model.Module) error

	// Delete soft-deletes a module
	Delete(ctx context.Context, id uint) error

	// List retrieves all modules
	List(ctx context.Context) ([]model.Module, error)

	// ListByCategory retrieves modules by category
	ListByCategory(ctx context.Context, category string) ([]model.Module, error)

	// ListEnabled retrieves all enabled modules
	ListEnabled(ctx context.Context) ([]model.Module, error)

	// Enable enables a module by name
	Enable(ctx context.Context, name string) error

	// Disable disables a module by name
	Disable(ctx context.Context, name string) error

	// ExistsByName checks if a module exists by name
	ExistsByName(ctx context.Context, name string) (bool, error)

	// Count counts all modules
	Count(ctx context.Context) (int64, error)
}
