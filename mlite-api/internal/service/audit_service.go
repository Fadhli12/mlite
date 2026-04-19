// Package service provides business logic layer for mLITE API
package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
)

var (
	ErrAuditLogNotFound = errors.New("audit log not found")
)

// AuditService provides business logic for audit logging operations
type AuditService struct {
	repo repository.AuditRepository
}

// NewAuditService creates a new AuditService instance
func NewAuditService(repo repository.AuditRepository) *AuditService {
	return &AuditService{
		repo: repo,
	}
}

// LogActivity logs an activity with the given parameters
func (s *AuditService) LogActivity(ctx context.Context, module, action string, userID *uint, entity string, entityID *uint, changes interface{}) error {
	log := &model.ActivityLog{
		Module: module,
		Action: action,
		Entity: entity,
	}

	// Set user ID if provided
	if userID != nil {
		log.SetUserID(*userID)
	}

	// Set entity ID if provided
	if entityID != nil {
		log.SetEntityID(*entityID)
	}

	// Serialize changes if provided
	if changes != nil {
		changesJSON, err := json.Marshal(changes)
		if err != nil {
			return err
		}
		log.SetChanges(string(changesJSON))
	}

	return s.repo.Create(ctx, log)
}

// LogCreate logs a create action
func (s *AuditService) LogCreate(ctx context.Context, module string, userID *uint, entity string, entityID uint, newData interface{}) error {
	return s.LogActivity(ctx, module, model.ActionCreate, userID, entity, &entityID, map[string]interface{}{
		"new": newData,
	})
}

// LogUpdate logs an update action
func (s *AuditService) LogUpdate(ctx context.Context, module string, userID *uint, entity string, entityID uint, oldData, newData interface{}) error {
	return s.LogActivity(ctx, module, model.ActionUpdate, userID, entity, &entityID, map[string]interface{}{
		"old": oldData,
		"new": newData,
	})
}

// LogDelete logs a delete action
func (s *AuditService) LogDelete(ctx context.Context, module string, userID *uint, entity string, entityID uint, oldData interface{}) error {
	return s.LogActivity(ctx, module, model.ActionDelete, userID, entity, &entityID, map[string]interface{}{
		"old": oldData,
	})
}

// LogLogin logs a login action
func (s *AuditService) LogLogin(ctx context.Context, module string, userID uint, entity string) error {
	return s.LogActivity(ctx, module, model.ActionLogin, &userID, entity, nil, nil)
}

// LogLogout logs a logout action
func (s *AuditService) LogLogout(ctx context.Context, module string, userID uint, entity string) error {
	return s.LogActivity(ctx, module, model.ActionLogout, &userID, entity, nil, nil)
}

// LogExport logs an export action
func (s *AuditService) LogExport(ctx context.Context, module string, userID *uint, entity string, details interface{}) error {
	return s.LogActivity(ctx, module, model.ActionExport, userID, entity, nil, details)
}

// LogImport logs an import action
func (s *AuditService) LogImport(ctx context.Context, module string, userID *uint, entity string, details interface{}) error {
	return s.LogActivity(ctx, module, model.ActionImport, userID, entity, nil, details)
}

// GetByID retrieves an audit log by ID
func (s *AuditService) GetByID(ctx context.Context, id uint) (*model.ActivityLog, error) {
	log, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrAuditLogNotFound
	}
	return log, nil
}

// ListAuditLogs retrieves audit logs with pagination and filters
func (s *AuditService) ListAuditLogs(ctx context.Context, filter repository.AuditFilter) ([]model.ActivityLog, int64, error) {
	// Set defaults
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > 100 {
		filter.PerPage = 20
	}

	return s.repo.List(ctx, filter)
}

// GetAuditLogsByEntity retrieves audit logs for a specific entity
func (s *AuditService) GetAuditLogsByEntity(ctx context.Context, entity string, entityID uint) ([]model.ActivityLog, error) {
	return s.repo.GetByEntity(ctx, entity, entityID)
}

// GetAuditLogsByUser retrieves audit logs for a specific user
func (s *AuditService) GetAuditLogsByUser(ctx context.Context, userID uint, limit int) ([]model.ActivityLog, error) {
	return s.repo.GetByUser(ctx, userID, limit)
}

// CleanupOldLogs deletes audit logs older than the specified duration
func (s *AuditService) CleanupOldLogs(ctx context.Context, retentionPeriod time.Duration) (int64, error) {
	return s.repo.DeleteOlderThan(ctx, retentionPeriod)
}

// CountAuditLogs counts audit logs matching the filter
func (s *AuditService) CountAuditLogs(ctx context.Context, filter repository.AuditFilter) (int64, error) {
	return s.repo.Count(ctx, filter)
}
