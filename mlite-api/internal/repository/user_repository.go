// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *model.User) error

	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id uint) (*model.User, error)

	// GetByUsername retrieves a user by username
	GetByUsername(ctx context.Context, username string) (*model.User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*model.User, error)

	// Update updates an existing user
	Update(ctx context.Context, user *model.User) error

	// Delete soft-deletes a user
	Delete(ctx context.Context, id uint) error

	// Restore restores a soft-deleted user
	Restore(ctx context.Context, id uint) error

	// HardDelete permanently deletes a user
	HardDelete(ctx context.Context, id uint) error

	// List retrieves users with pagination and search
	List(ctx context.Context, page, perPage int, search string) ([]model.User, int64, error)

	// Count counts all users matching optional search criteria
	Count(ctx context.Context, search string) (int64, error)

	// UpdateLastLogin updates the last login timestamp
	UpdateLastLogin(ctx context.Context, id uint) error

	// ExistsByUsername checks if a user exists by username
	ExistsByUsername(ctx context.Context, username string) (bool, error)

	// ExistsByEmail checks if a user exists by email
	ExistsByEmail(ctx context.Context, email string) (bool, error)

	// ExistsByUsernameExcludeID checks if a user exists by username excluding a specific ID
	ExistsByUsernameExcludeID(ctx context.Context, username string, excludeID uint) (bool, error)

	// ExistsByEmailExcludeID checks if a user exists by email excluding a specific ID
	ExistsByEmailExcludeID(ctx context.Context, email string, excludeID uint) (bool, error)
}
