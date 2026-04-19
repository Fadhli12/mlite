// Package service provides business logic layer for mLITE API
package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
)

var (
	ErrModuleNotFound      = errors.New("module not found")
	ErrModuleAlreadyExists = errors.New("module already exists")
	ErrModuleDependency    = errors.New("module has unresolved dependencies")
)

// ModuleService provides business logic for module operations
type ModuleService struct {
	repo repository.ModuleRepository
}

// NewModuleService creates a new ModuleService instance
func NewModuleService(repo repository.ModuleRepository) *ModuleService {
	return &ModuleService{
		repo: repo,
	}
}

// Install registers a new module in the system
func (s *ModuleService) Install(ctx context.Context, module *model.Module) error {
	// Validate required fields
	if module.Name == "" {
		return errors.New("module name is required")
	}

	// Set defaults
	if module.Version == "" {
		module.Version = "1.0.0"
	}
	if module.Category == "" {
		module.Category = model.CategoryMain
	}

	// Validate category
	if !module.IsValidCategory() {
		return errors.New("invalid module category")
	}

	// Check if module already exists
	exists, err := s.repo.ExistsByName(ctx, module.Name)
	if err != nil {
		return fmt.Errorf("failed to check module existence: %w", err)
	}
	if exists {
		return ErrModuleAlreadyExists
	}

	return s.repo.Create(ctx, module)
}

// Uninstall removes a module from the system (soft delete)
func (s *ModuleService) Uninstall(ctx context.Context, name string) error {
	module, err := s.repo.GetByName(ctx, name)
	if err != nil {
		return ErrModuleNotFound
	}

	return s.repo.Delete(ctx, module.ID)
}

// Enable enables a module
func (s *ModuleService) Enable(ctx context.Context, name string) error {
	// Check if module exists
	_, err := s.repo.GetByName(ctx, name)
	if err != nil {
		return ErrModuleNotFound
	}

	return s.repo.Enable(ctx, name)
}

// Disable disables a module
func (s *ModuleService) Disable(ctx context.Context, name string) error {
	// Check if module exists
	_, err := s.repo.GetByName(ctx, name)
	if err != nil {
		return ErrModuleNotFound
	}

	return s.repo.Disable(ctx, name)
}

// GetByName retrieves a module by name
func (s *ModuleService) GetByName(ctx context.Context, name string) (*model.Module, error) {
	module, err := s.repo.GetByName(ctx, name)
	if err != nil {
		return nil, ErrModuleNotFound
	}
	return module, nil
}

// GetByID retrieves a module by ID
func (s *ModuleService) GetByID(ctx context.Context, id uint) (*model.Module, error) {
	module, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrModuleNotFound
	}
	return module, nil
}

// List retrieves all modules
func (s *ModuleService) List(ctx context.Context) ([]model.Module, error) {
	return s.repo.List(ctx)
}

// ListByCategory retrieves modules by category
func (s *ModuleService) ListByCategory(ctx context.Context, category string) ([]model.Module, error) {
	return s.repo.ListByCategory(ctx, category)
}

// ListEnabled retrieves all enabled modules
func (s *ModuleService) ListEnabled(ctx context.Context) ([]model.Module, error) {
	return s.repo.ListEnabled(ctx)
}

// Update updates a module's information
func (s *ModuleService) Update(ctx context.Context, module *model.Module) error {
	// Check if module exists
	existing, err := s.repo.GetByID(ctx, module.ID)
	if err != nil {
		return ErrModuleNotFound
	}

	// Preserve fields that shouldn't be changed
	module.Name = existing.Name
	module.CreatedAt = existing.CreatedAt

	// Validate category if provided
	if module.Category != "" && !module.IsValidCategory() {
		return errors.New("invalid module category")
	}

	return s.repo.Update(ctx, module)
}

// Count returns total number of modules
func (s *ModuleService) Count(ctx context.Context) (int64, error) {
	return s.repo.Count(ctx)
}
