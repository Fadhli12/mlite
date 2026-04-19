// Package service provides business logic layer for mLITE API
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
)

// DashboardService provides business logic for dashboard operations
type DashboardService struct {
	repo repository.DashboardRepository
}

// NewDashboardService creates a new DashboardService instance
func NewDashboardService(repo repository.DashboardRepository) *DashboardService {
	return &DashboardService{
		repo: repo,
	}
}

// GetStats retrieves overall dashboard statistics
func (s *DashboardService) GetStats(ctx context.Context) (*repository.DashboardStats, error) {
	stats, err := s.repo.GetStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get dashboard stats: %w", err)
	}

	// Get pending lab requests count
	pendingLabs, err := s.repo.CountPendingLabRequests(ctx)
	if err != nil {
		// Log error but don't fail the request
		pendingLabs = 0
	}
	stats.PendingLabRequests = pendingLabs

	return stats, nil
}

// GetRegistrationTrends retrieves registration trends for a date range
func (s *DashboardService) GetRegistrationTrends(ctx context.Context, dateFrom, dateTo string) ([]repository.RegistrationTrend, error) {
	// Default to last 30 days if not provided
	if dateFrom == "" {
		dateFrom = time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	}
	if dateTo == "" {
		dateTo = time.Now().Format("2006-01-02")
	}

	trends, err := s.repo.GetRegistrationTrends(ctx, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("failed to get registration trends: %w", err)
	}

	return trends, nil
}

// GetPatientStats retrieves patient demographic statistics
func (s *DashboardService) GetPatientStats(ctx context.Context) (*repository.PatientStats, error) {
	stats, err := s.repo.GetPatientStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get patient stats: %w", err)
	}

	return stats, nil
}

// GetRegistrationsByPoliklinik retrieves registration counts per polyclinic
func (s *DashboardService) GetRegistrationsByPoliklinik(ctx context.Context, dateFrom, dateTo string) ([]repository.PoliklinikStats, error) {
	// Default to today if not provided
	if dateFrom == "" {
		dateFrom = time.Now().Format("2006-01-02")
	}
	if dateTo == "" {
		dateTo = time.Now().Format("2006-01-02")
	}

	stats, err := s.repo.GetRegistrationsByPoliklinik(ctx, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("failed to get poliklinik stats: %w", err)
	}

	return stats, nil
}

// GetRegistrationsByDoctor retrieves registration counts per doctor for a date range
func (s *DashboardService) GetRegistrationsByDoctor(ctx context.Context, dateFrom, dateTo string) ([]model.Doctor, error) {
	// Default to today if not provided
	if dateFrom == "" {
		dateFrom = time.Now().Format("2006-01-02")
	}
	if dateTo == "" {
		dateTo = time.Now().Format("2006-01-02")
	}

	doctors, err := s.repo.GetRegistrationsByDoctor(ctx, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("failed to get doctor stats: %w", err)
	}

	return doctors, nil
}

// GetTodayRegistrations retrieves today's registration list with pagination
func (s *DashboardService) GetTodayRegistrations(ctx context.Context, page, perPage int) ([]model.Registration, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	registrations, total, err := s.repo.GetTodayRegistrations(ctx, page, perPage)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get today registrations: %w", err)
	}

	return registrations, total, nil
}
