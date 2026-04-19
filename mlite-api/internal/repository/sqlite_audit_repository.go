// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// SQLiteAuditRepository implements AuditRepository for SQLite
type SQLiteAuditRepository struct {
	db *gorm.DB
}

// NewSQLiteAuditRepository creates a new SQLite audit repository
func NewSQLiteAuditRepository(db *gorm.DB) AuditRepository {
	return &SQLiteAuditRepository{db: db}
}

// Create creates a new audit log entry
func (r *SQLiteAuditRepository) Create(ctx context.Context, log *model.ActivityLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

// GetByID retrieves an audit log by ID
func (r *SQLiteAuditRepository) GetByID(ctx context.Context, id uint) (*model.ActivityLog, error) {
	var log model.ActivityLog
	err := r.db.WithContext(ctx).
		Preload("User").
		First(&log, id).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}

// List retrieves audit logs with pagination and filters
func (r *SQLiteAuditRepository) List(ctx context.Context, filter AuditFilter) ([]model.ActivityLog, int64, error) {
	var logs []model.ActivityLog
	var total int64

	query := r.db.WithContext(ctx).Model(&model.ActivityLog{}).Preload("User")

	// Apply filters
	query = r.applyFilters(query, filter)

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > 100 {
		filter.PerPage = 20
	}

	offset := (filter.Page - 1) * filter.PerPage
	err := query.Order("timestamp DESC").
		Offset(offset).
		Limit(filter.PerPage).
		Find(&logs).Error

	return logs, total, err
}

// Count counts audit logs matching the filter
func (r *SQLiteAuditRepository) Count(ctx context.Context, filter AuditFilter) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&model.ActivityLog{})
	query = r.applyFilters(query, filter)
	err := query.Count(&count).Error
	return count, err
}

// DeleteOlderThan deletes audit logs older than the specified duration
func (r *SQLiteAuditRepository) DeleteOlderThan(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)
	result := r.db.WithContext(ctx).
		Where("timestamp < ?", cutoff).
		Delete(&model.ActivityLog{})
	return result.RowsAffected, result.Error
}

// GetByEntity retrieves audit logs for a specific entity
func (r *SQLiteAuditRepository) GetByEntity(ctx context.Context, entity string, entityID uint) ([]model.ActivityLog, error) {
	var logs []model.ActivityLog
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("entity = ? AND entity_id = ?", entity, entityID).
		Order("timestamp DESC").
		Limit(50).
		Find(&logs).Error
	return logs, err
}

// GetByUser retrieves audit logs for a specific user
func (r *SQLiteAuditRepository) GetByUser(ctx context.Context, userID uint, limit int) ([]model.ActivityLog, error) {
	var logs []model.ActivityLog
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("user_id = ?", userID).
		Order("timestamp DESC").
		Limit(limit).
		Find(&logs).Error
	return logs, err
}

// applyFilters applies filter conditions to the query
func (r *SQLiteAuditRepository) applyFilters(query *gorm.DB, filter AuditFilter) *gorm.DB {
	if filter.UserID != nil {
		query = query.Where("user_id = ?", *filter.UserID)
	}
	if filter.Action != "" {
		query = query.Where("action = ?", filter.Action)
	}
	if filter.Entity != "" {
		query = query.Where("entity = ?", filter.Entity)
	}
	if filter.EntityID != nil {
		query = query.Where("entity_id = ?", *filter.EntityID)
	}
	if filter.Module != "" {
		query = query.Where("module = ?", filter.Module)
	}
	if filter.From != nil {
		query = query.Where("timestamp >= ?", *filter.From)
	}
	if filter.To != nil {
		query = query.Where("timestamp <= ?", *filter.To)
	}
	return query
}
