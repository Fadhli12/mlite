// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"time"

	"github.com/basoro/mlite-api/internal/model"
)

// AuditRepository defines the interface for audit log data operations
type AuditRepository interface {
	// Create creates a new audit log entry
	Create(ctx context.Context, log *model.ActivityLog) error

	// GetByID retrieves an audit log by ID
	GetByID(ctx context.Context, id uint) (*model.ActivityLog, error)

	// List retrieves audit logs with pagination and filters
	List(ctx context.Context, filter AuditFilter) ([]model.ActivityLog, int64, error)

	// Count counts audit logs matching the filter
	Count(ctx context.Context, filter AuditFilter) (int64, error)

	// DeleteOlderThan deletes audit logs older than the specified duration
	DeleteOlderThan(ctx context.Context, olderThan time.Duration) (int64, error)

	// GetByEntity retrieves audit logs for a specific entity
	GetByEntity(ctx context.Context, entity string, entityID uint) ([]model.ActivityLog, error)

	// GetByUser retrieves audit logs for a specific user
	GetByUser(ctx context.Context, userID uint, limit int) ([]model.ActivityLog, error)
}

// AuditFilter provides filtering options for audit log queries
type AuditFilter struct {
	Page     int
	PerPage  int
	UserID   *uint
	Action   string
	Entity   string
	EntityID *uint
	Module   string
	From     *time.Time
	To       *time.Time
}
