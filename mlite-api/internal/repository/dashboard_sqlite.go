// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure SQLiteDashboardRepository implements DashboardRepository interface
var _ DashboardRepository = (*SQLiteDashboardRepository)(nil)

// SQLiteDashboardRepository implements DashboardRepository for SQLite database
type SQLiteDashboardRepository struct {
	db *gorm.DB
}

// NewSQLiteDashboardRepository creates a new SQLite dashboard repository instance
func NewSQLiteDashboardRepository(db *gorm.DB) *SQLiteDashboardRepository {
	return &SQLiteDashboardRepository{db: db}
}

// GetStats retrieves overall dashboard statistics
func (r *SQLiteDashboardRepository) GetStats(ctx context.Context) (*DashboardStats, error) {
	stats := &DashboardStats{}
	today := time.Now().Format("2006-01-02")
	weekStart := time.Now().AddDate(0, 0, -int(time.Now().Weekday())).Format("2006-01-02")
	monthStart := time.Now().Format("2006-01") + "-01"

	// Total patients
	if err := r.db.WithContext(ctx).Model(&model.Patient{}).Count(&stats.TotalPatients).Error; err != nil {
		return nil, fmt.Errorf("failed to count patients: %w", err)
	}

	// New patients today
	if err := r.db.WithContext(ctx).Model(&model.Patient{}).
		Where("tgl_daftar = ?", today).
		Count(&stats.NewPatientsToday).Error; err != nil {
		return nil, fmt.Errorf("failed to count new patients today: %w", err)
	}

	// New patients this month
	if err := r.db.WithContext(ctx).Model(&model.Patient{}).
		Where("tgl_daftar >= ?", monthStart).
		Count(&stats.NewPatientsThisMonth).Error; err != nil {
		return nil, fmt.Errorf("failed to count new patients this month: %w", err)
	}

	// Total registrations
	if err := r.db.WithContext(ctx).Model(&model.Registration{}).Count(&stats.TotalRegistrations).Error; err != nil {
		return nil, fmt.Errorf("failed to count registrations: %w", err)
	}

	// Registrations today
	if err := r.db.WithContext(ctx).Model(&model.Registration{}).
		Where("tgl_registrasi = ?", today).
		Count(&stats.RegistrationsToday).Error; err != nil {
		return nil, fmt.Errorf("failed to count registrations today: %w", err)
	}

	// Registrations this week
	if err := r.db.WithContext(ctx).Model(&model.Registration{}).
		Where("tgl_registrasi >= ?", weekStart).
		Count(&stats.RegistrationsThisWeek).Error; err != nil {
		return nil, fmt.Errorf("failed to count registrations this week: %w", err)
	}

	// Registrations this month
	if err := r.db.WithContext(ctx).Model(&model.Registration{}).
		Where("tgl_registrasi >= ?", monthStart).
		Count(&stats.RegistrationsThisMonth).Error; err != nil {
		return nil, fmt.Errorf("failed to count registrations this month: %w", err)
	}

	// Outpatients today (status_lanjut = 'Ralan')
	if err := r.db.WithContext(ctx).Model(&model.Registration{}).
		Where("tgl_registrasi = ? AND status_lanjut = ?", today, "Ralan").
		Count(&stats.OutpatientsToday).Error; err != nil {
		return nil, fmt.Errorf("failed to count outpatients today: %w", err)
	}

	// Inpatients today (status_lanjut = 'Ranap')
	if err := r.db.WithContext(ctx).Model(&model.Registration{}).
		Where("tgl_registrasi = ? AND status_lanjut = ?", today, "Ranap").
		Count(&stats.InpatientsToday).Error; err != nil {
		return nil, fmt.Errorf("failed to count inpatients today: %w", err)
	}

	// Total doctors
	if err := r.db.WithContext(ctx).Model(&model.Doctor{}).Count(&stats.TotalDoctors).Error; err != nil {
		return nil, fmt.Errorf("failed to count doctors: %w", err)
	}

	// Total polikliniks
	if err := r.db.WithContext(ctx).Model(&model.Poliklinik{}).Count(&stats.TotalPolikliniks).Error; err != nil {
		return nil, fmt.Errorf("failed to count polikliniks: %w", err)
	}

	// Lab requests today
	if err := r.db.WithContext(ctx).Model(&model.LabRequest{}).
		Where("tgl_permintaan = ?", today).
		Count(&stats.LabRequestsToday).Error; err != nil {
		return nil, fmt.Errorf("failed to count lab requests today: %w", err)
	}

	return stats, nil
}

// GetRegistrationTrends retrieves registration trends for a date range
func (r *SQLiteDashboardRepository) GetRegistrationTrends(ctx context.Context, dateFrom, dateTo string) ([]RegistrationTrend, error) {
	var trends []RegistrationTrend

	query := `
		SELECT 
			tgl_registrasi as date,
			COUNT(*) as count,
			SUM(CASE WHEN status_lanjut = 'Ralan' THEN 1 ELSE 0 END) as outpatient,
			SUM(CASE WHEN status_lanjut = 'Ranap' THEN 1 ELSE 0 END) as inpatient
		FROM reg_periksa
		WHERE deleted_at IS NULL
			AND tgl_registrasi >= ?
			AND tgl_registrasi <= ?
		GROUP BY tgl_registrasi
		ORDER BY tgl_registrasi ASC
	`

	if err := r.db.WithContext(ctx).Raw(query, dateFrom, dateTo).Scan(&trends).Error; err != nil {
		return nil, fmt.Errorf("failed to get registration trends: %w", err)
	}

	return trends, nil
}

// GetPatientStats retrieves patient demographic statistics
func (r *SQLiteDashboardRepository) GetPatientStats(ctx context.Context) (*PatientStats, error) {
	stats := &PatientStats{}

	// Total patients
	if err := r.db.WithContext(ctx).Model(&model.Patient{}).Count(&stats.Total).Error; err != nil {
		return nil, fmt.Errorf("failed to count patients: %w", err)
	}

	// Male patients (jk = 'L')
	if err := r.db.WithContext(ctx).Model(&model.Patient{}).
		Where("jk = ?", "L").
		Count(&stats.Male).Error; err != nil {
		return nil, fmt.Errorf("failed to count male patients: %w", err)
	}

	// Female patients (jk = 'P')
	if err := r.db.WithContext(ctx).Model(&model.Patient{}).
		Where("jk = ?", "P").
		Count(&stats.Female).Error; err != nil {
		return nil, fmt.Errorf("failed to count female patients: %w", err)
	}

	// Age groups - SQLite uses strftime for date calculations
	ageGroupsQuery := `
		SELECT 
			CASE 
				WHEN (strftime('%Y', 'now') - strftime('%Y', tgl_lahir) - 
				      (strftime('%m-%d', 'now') < strftime('%m-%d', tgl_lahir))) < 5 THEN '0-4'
				WHEN (strftime('%Y', 'now') - strftime('%Y', tgl_lahir) - 
				      (strftime('%m-%d', 'now') < strftime('%m-%d', tgl_lahir))) < 18 THEN '5-17'
				WHEN (strftime('%Y', 'now') - strftime('%Y', tgl_lahir) - 
				      (strftime('%m-%d', 'now') < strftime('%m-%d', tgl_lahir))) < 45 THEN '18-44'
				WHEN (strftime('%Y', 'now') - strftime('%Y', tgl_lahir) - 
				      (strftime('%m-%d', 'now') < strftime('%m-%d', tgl_lahir))) < 60 THEN '45-59'
				ELSE '60+'
			END as age_group,
			COUNT(*) as count
		FROM pasien
		WHERE deleted_at IS NULL AND tgl_lahir IS NOT NULL AND tgl_lahir != ''
		GROUP BY age_group
		ORDER BY age_group ASC
	`

	if err := r.db.WithContext(ctx).Raw(ageGroupsQuery).Scan(&stats.ByAgeGroup).Error; err != nil {
		return nil, fmt.Errorf("failed to get age groups: %w", err)
	}

	// By payer/insurance
	payerQuery := `
		SELECT 
			p.kd_pj,
			p.png_jawab as nm_pj,
			COUNT(ps.no_rkm_medis) as count,
			printf('%.1f%%', COUNT(ps.no_rkm_medis) * 100.0 / NULLIF((
				SELECT COUNT(*) FROM pasien WHERE deleted_at IS NULL
			), 0)) as percentage
		FROM penjab p
		LEFT JOIN pasien ps ON p.kd_pj = ps.kd_pj AND ps.deleted_at IS NULL
		GROUP BY p.kd_pj, p.png_jawab
		ORDER BY count DESC
	`

	if err := r.db.WithContext(ctx).Raw(payerQuery).Scan(&stats.ByPayer).Error; err != nil {
		return nil, fmt.Errorf("failed to get payer stats: %w", err)
	}

	// New registrations last 7 days
	registrationsQuery := `
		SELECT 
			tgl_daftar as date,
			COUNT(*) as count
		FROM pasien
		WHERE deleted_at IS NULL
			AND tgl_daftar >= date('now', '-7 days')
		GROUP BY tgl_daftar
		ORDER BY tgl_daftar ASC
	`

	if err := r.db.WithContext(ctx).Raw(registrationsQuery).Scan(&stats.NewRegistrations).Error; err != nil {
		return nil, fmt.Errorf("failed to get new registrations: %w", err)
	}

	return stats, nil
}

// GetRegistrationsByPoliklinik retrieves registration counts per polyclinic
func (r *SQLiteDashboardRepository) GetRegistrationsByPoliklinik(ctx context.Context, dateFrom, dateTo string) ([]PoliklinikStats, error) {
	var stats []PoliklinikStats

	query := `
		SELECT 
			p.kd_poli,
			p.nm_poli,
			COUNT(r.no_rawat) as count,
			printf('%.1f%%', COUNT(r.no_rawat) * 100.0 / NULLIF((
				SELECT COUNT(*) FROM reg_periksa 
				WHERE deleted_at IS NULL 
				AND tgl_registrasi >= ? 
				AND tgl_registrasi <= ?
			), 0)) as percentage
		FROM poliklinik p
		LEFT JOIN reg_periksa r ON p.kd_poli = r.kd_poli 
			AND r.deleted_at IS NULL
			AND r.tgl_registrasi >= ?
			AND r.tgl_registrasi <= ?
		GROUP BY p.kd_poli, p.nm_poli
		ORDER BY count DESC
	`

	if err := r.db.WithContext(ctx).Raw(query, dateFrom, dateTo, dateFrom, dateTo).Scan(&stats).Error; err != nil {
		return nil, fmt.Errorf("failed to get poliklinik stats: %w", err)
	}

	return stats, nil
}

// GetRegistrationsByDoctor retrieves registration counts per doctor for a date range
func (r *SQLiteDashboardRepository) GetRegistrationsByDoctor(ctx context.Context, dateFrom, dateTo string) ([]model.Doctor, error) {
	var doctors []model.Doctor

	query := `
		SELECT 
			d.kd_dokter,
			d.nm_dokter,
			d.jk,
			d.tmp_lahir,
			d.tgl_lahir,
			d.gol_darah,
			d.agama,
			d.almt_tetap,
			d.no_telp,
			d.spesialis,
			d.status,
			COUNT(r.no_rawat) as registration_count
		FROM dokter d
		LEFT JOIN reg_periksa r ON d.kd_dokter = r.kd_dokter 
			AND r.deleted_at IS NULL
			AND r.tgl_registrasi >= ?
			AND r.tgl_registrasi <= ?
		WHERE d.status = '1'
		GROUP BY d.kd_dokter, d.nm_dokter, d.jk, d.tmp_lahir, d.tgl_lahir, 
		         d.gol_darah, d.agama, d.almt_tetap, d.no_telp, d.spesialis, d.status
		ORDER BY registration_count DESC
	`

	if err := r.db.WithContext(ctx).Raw(query, dateFrom, dateTo).Scan(&doctors).Error; err != nil {
		return nil, fmt.Errorf("failed to get doctor stats: %w", err)
	}

	return doctors, nil
}

// GetTodayRegistrations retrieves today's registration list
func (r *SQLiteDashboardRepository) GetTodayRegistrations(ctx context.Context, page, perPage int) ([]model.Registration, int64, error) {
	var registrations []model.Registration
	var total int64

	today := time.Now().Format("2006-01-02")

	query := r.db.WithContext(ctx).Model(&model.Registration{}).
		Preload("Patient").
		Preload("Doctor").
		Preload("Poly").
		Preload("Payer").
		Where("tgl_registrasi = ?", today)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count today registrations: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("jam_reg ASC").Find(&registrations).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get today registrations: %w", err)
	}

	return registrations, total, nil
}

// CountPendingLabRequests counts pending lab requests
func (r *SQLiteDashboardRepository) CountPendingLabRequests(ctx context.Context) (int64, error) {
	var count int64

	// Count lab requests that don't have results yet
	query := `
		SELECT COUNT(DISTINCT pl.no_rawat)
		FROM permintaan_lab pl
		LEFT JOIN periksa_lab pb ON pl.no_rawat = pb.no_rawat
		WHERE pl.deleted_at IS NULL 
			AND pb.no_rawat IS NULL
	`

	if err := r.db.WithContext(ctx).Raw(query).Scan(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count pending lab requests: %w", err)
	}

	return count, nil
}
