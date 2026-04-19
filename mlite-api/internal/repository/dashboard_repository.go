// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// DashboardStats represents overall dashboard statistics
type DashboardStats struct {
	TotalPatients          int64 `json:"total_patients"`
	NewPatientsToday       int64 `json:"new_patients_today"`
	NewPatientsThisMonth   int64 `json:"new_patients_this_month"`
	TotalRegistrations     int64 `json:"total_registrations"`
	RegistrationsToday     int64 `json:"registrations_today"`
	RegistrationsThisWeek  int64 `json:"registrations_this_week"`
	RegistrationsThisMonth int64 `json:"registrations_this_month"`
	OutpatientsToday       int64 `json:"outpatients_today"`
	InpatientsToday        int64 `json:"inpatients_today"`
	TotalDoctors           int64 `json:"total_doctors"`
	TotalPolikliniks       int64 `json:"total_polikliniks"`
	LabRequestsToday       int64 `json:"lab_requests_today"`
	PendingLabRequests     int64 `json:"pending_lab_requests"`
}

// RegistrationTrend represents registration trends over time
type RegistrationTrend struct {
	Date       string `json:"date"`
	Count      int64  `json:"count"`
	Outpatient int64  `json:"outpatient"`
	Inpatient  int64  `json:"inpatient"`
}

// PatientStats represents patient demographic statistics
type PatientStats struct {
	Total            int64               `json:"total"`
	Male             int64               `json:"male"`
	Female           int64               `json:"female"`
	ByAgeGroup       []AgeGroupStat      `json:"by_age_group"`
	ByPayer          []PayerStat         `json:"by_payer"`
	NewRegistrations []DailyRegistration `json:"new_registrations_last_7_days"`
}

// AgeGroupStat represents statistics by age group
type AgeGroupStat struct {
	AgeGroup string `json:"age_group"`
	Count    int64  `json:"count"`
}

// PayerStat represents statistics by payer/insurance
type PayerStat struct {
	KdPj       string `json:"kd_pj"`
	NmPj       string `json:"nm_pj"`
	Count      int64  `json:"count"`
	Percentage string `json:"percentage"`
}

// DailyRegistration represents daily registration count
type DailyRegistration struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// PoliklinikStats represents statistics by polyclinic
type PoliklinikStats struct {
	KdPoli     string `json:"kd_poli"`
	NmPoli     string `json:"nm_poli"`
	Count      int64  `json:"count"`
	Percentage string `json:"percentage"`
}

// DashboardRepository defines the interface for dashboard data operations
type DashboardRepository interface {
	// GetStats retrieves overall dashboard statistics
	GetStats(ctx context.Context) (*DashboardStats, error)

	// GetRegistrationTrends retrieves registration trends for a date range
	GetRegistrationTrends(ctx context.Context, dateFrom, dateTo string) ([]RegistrationTrend, error)

	// GetPatientStats retrieves patient demographic statistics
	GetPatientStats(ctx context.Context) (*PatientStats, error)

	// GetRegistrationsByPoliklinik retrieves registration counts per polyclinic
	GetRegistrationsByPoliklinik(ctx context.Context, dateFrom, dateTo string) ([]PoliklinikStats, error)

	// GetRegistrationsByDoctor retrieves registration counts per doctor for a date range
	GetRegistrationsByDoctor(ctx context.Context, dateFrom, dateTo string) ([]model.Doctor, error)

	// GetTodayRegistrations retrieves today's registration list
	GetTodayRegistrations(ctx context.Context, page, perPage int) ([]model.Registration, int64, error)

	// CountPendingLabRequests counts pending lab requests
	CountPendingLabRequests(ctx context.Context) (int64, error)
}
