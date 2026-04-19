// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure MySQLBillingRepository implements BillingRepository interface
var _ BillingRepository = (*MySQLBillingRepository)(nil)

// MySQLBillingRepository implements BillingRepository for MySQL database
type MySQLBillingRepository struct {
	db *gorm.DB
}

// NewMySQLBillingRepository creates a new MySQL billing repository instance
func NewMySQLBillingRepository(db *gorm.DB) *MySQLBillingRepository {
	return &MySQLBillingRepository{db: db}
}

// ========================================
// Patient Debt (Piutang) Operations
// ========================================

// CreateDebt creates a new patient debt record in the database
func (r *MySQLBillingRepository) CreateDebt(ctx context.Context, debt *model.PatientDebt) error {
	if err := r.db.WithContext(ctx).Create(debt).Error; err != nil {
		return fmt.Errorf("failed to create patient debt: %w", err)
	}
	return nil
}

// GetDebtByNoRawat retrieves a debt record by visit number from the database
func (r *MySQLBillingRepository) GetDebtByNoRawat(ctx context.Context, noRawat string) (*model.PatientDebt, error) {
	var debt model.PatientDebt
	if err := r.db.WithContext(ctx).
		Preload("Patient").
		Preload("Registration").
		First(&debt, "no_rawat = ?", noRawat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("patient debt not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get patient debt: %w", err)
	}
	return &debt, nil
}

// GetDebtByKdBilling retrieves a debt record by billing code from the database
func (r *MySQLBillingRepository) GetDebtByKdBilling(ctx context.Context, kdBilling string) (*model.PatientDebt, error) {
	var debt model.PatientDebt
	if err := r.db.WithContext(ctx).
		Preload("Patient").
		Preload("Registration").
		First(&debt, "kd_billing = ?", kdBilling).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("patient debt not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get patient debt: %w", err)
	}
	return &debt, nil
}

// GetDebts retrieves debt records with filters and pagination
func (r *MySQLBillingRepository) GetDebts(ctx context.Context, page, perPage int, tglAwal, tglAkhir, status, noRkmMedis string) ([]model.PatientDebt, int64, error) {
	var debts []model.PatientDebt
	var total int64

	query := r.db.WithContext(ctx).Model(&model.PatientDebt{}).Preload("Patient").Preload("Registration")

	// Apply date range filter
	if tglAwal != "" {
		query = query.Where("tgl_billing >= ?", tglAwal)
	}
	if tglAkhir != "" {
		query = query.Where("tgl_billing <= ?", tglAkhir)
	}

	// Apply status filter
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Apply patient filter
	if noRkmMedis != "" {
		query = query.Where("no_rkm_medis = ?", noRkmMedis)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count patient debts: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("tgl_billing DESC, jam_billing DESC").Find(&debts).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list patient debts: %w", err)
	}

	return debts, total, nil
}

// UpdateDebt updates an existing debt record in the database
func (r *MySQLBillingRepository) UpdateDebt(ctx context.Context, debt *model.PatientDebt) error {
	if err := r.db.WithContext(ctx).Save(debt).Error; err != nil {
		return fmt.Errorf("failed to update patient debt: %w", err)
	}
	return nil
}

// UpdateDebtStatus updates only the status and payment amounts
func (r *MySQLBillingRepository) UpdateDebtStatus(ctx context.Context, noRawat string, jumlahBayar, jumlahHutang float64, status string) error {
	if err := r.db.WithContext(ctx).Model(&model.PatientDebt{}).
		Where("no_rawat = ?", noRawat).
		Updates(map[string]interface{}{
			"jumlah_bayar":  jumlahBayar,
			"jumlah_hutang": jumlahHutang,
			"status":        status,
			"updated_at":    time.Now(),
		}).Error; err != nil {
		return fmt.Errorf("failed to update debt status: %w", err)
	}
	return nil
}

// DeleteDebt soft-deletes a debt record from the database
func (r *MySQLBillingRepository) DeleteDebt(ctx context.Context, noRawat string) error {
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Delete(&model.PatientDebt{}).Error; err != nil {
		return fmt.Errorf("failed to delete patient debt: %w", err)
	}
	return nil
}

// ========================================
// Payment Operations
// ========================================

// CreatePayment creates a new payment record in the database
func (r *MySQLBillingRepository) CreatePayment(ctx context.Context, payment *model.Payment) error {
	if err := r.db.WithContext(ctx).Create(payment).Error; err != nil {
		return fmt.Errorf("failed to create payment: %w", err)
	}
	return nil
}

// GetPaymentByNoBayar retrieves a payment by payment number from the database
func (r *MySQLBillingRepository) GetPaymentByNoBayar(ctx context.Context, noBayar string) (*model.Payment, error) {
	var payment model.Payment
	if err := r.db.WithContext(ctx).
		Preload("PatientDebt").
		Preload("Registration").
		First(&payment, "no_bayar = ?", noBayar).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("payment not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}
	return &payment, nil
}

// GetPaymentsByNoRawat retrieves all payments for a visit from the database
func (r *MySQLBillingRepository) GetPaymentsByNoRawat(ctx context.Context, noRawat string) ([]model.Payment, error) {
	var payments []model.Payment
	if err := r.db.WithContext(ctx).
		Where("no_rawat = ?", noRawat).
		Order("tgl_bayar DESC, jam_bayar DESC").
		Find(&payments).Error; err != nil {
		return nil, fmt.Errorf("failed to get payments: %w", err)
	}
	return payments, nil
}

// GetPayments retrieves payments with filters and pagination
func (r *MySQLBillingRepository) GetPayments(ctx context.Context, page, perPage int, tglAwal, tglAkhir, metode, noRawat string) ([]model.Payment, int64, error) {
	var payments []model.Payment
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Payment{})

	// Apply date range filter
	if tglAwal != "" {
		query = query.Where("tgl_bayar >= ?", tglAwal)
	}
	if tglAkhir != "" {
		query = query.Where("tgl_bayar <= ?", tglAkhir)
	}

	// Apply payment method filter
	if metode != "" {
		query = query.Where("metode = ?", metode)
	}

	// Apply visit filter
	if noRawat != "" {
		query = query.Where("no_rawat = ?", noRawat)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count payments: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("tgl_bayar DESC, jam_bayar DESC").Find(&payments).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list payments: %w", err)
	}

	return payments, total, nil
}

// UpdatePayment updates an existing payment record in the database
func (r *MySQLBillingRepository) UpdatePayment(ctx context.Context, payment *model.Payment) error {
	if err := r.db.WithContext(ctx).Save(payment).Error; err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}
	return nil
}

// DeletePayment soft-deletes a payment record from the database
func (r *MySQLBillingRepository) DeletePayment(ctx context.Context, noBayar string) error {
	if err := r.db.WithContext(ctx).Where("no_bayar = ?", noBayar).Delete(&model.Payment{}).Error; err != nil {
		return fmt.Errorf("failed to delete payment: %w", err)
	}
	return nil
}

// ========================================
// Calculation & Aggregation Operations
// ========================================

// CalculateTotalDebt calculates total debt for a patient
func (r *MySQLBillingRepository) CalculateTotalDebt(ctx context.Context, noRkmMedis string) (float64, error) {
	var total float64
	if err := r.db.WithContext(ctx).
		Model(&model.PatientDebt{}).
		Where("no_rkm_medis = ?", noRkmMedis).
		Where("status != ?", "Lunas").
		Select("COALESCE(SUM(jumlah_hutang), 0)").
		Scan(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to calculate total debt: %w", err)
	}
	return total, nil
}

// CalculateTotalPayment calculates total payment for a visit
func (r *MySQLBillingRepository) CalculateTotalPayment(ctx context.Context, noRawat string) (float64, error) {
	var total float64
	if err := r.db.WithContext(ctx).
		Model(&model.Payment{}).
		Where("no_rawat = ?", noRawat).
		Select("COALESCE(SUM(jumlah_bayar), 0)").
		Scan(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to calculate total payment: %w", err)
	}
	return total, nil
}

// GetOutstandingDebts retrieves all debts with outstanding balance
func (r *MySQLBillingRepository) GetOutstandingDebts(ctx context.Context, page, perPage int, noRkmMedis string) ([]model.PatientDebt, int64, error) {
	var debts []model.PatientDebt
	var total int64

	query := r.db.WithContext(ctx).Model(&model.PatientDebt{}).
		Preload("Patient").
		Where("jumlah_hutang > 0")

	if noRkmMedis != "" {
		query = query.Where("no_rkm_medis = ?", noRkmMedis)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count outstanding debts: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("tgl_billing DESC").Find(&debts).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list outstanding debts: %w", err)
	}

	return debts, total, nil
}

// GenerateKdBilling generates a new billing number
func (r *MySQLBillingRepository) GenerateKdBilling(ctx context.Context, prefix string) (string, error) {
	// Format: PREFIX.DD.MM.YYYY.HH.MM.SS
	// Example: RJ.19.04.2026.14.30.25
	now := time.Now()
	return fmt.Sprintf("%s.%s", prefix, now.Format("02.01.2006.15.04.05")), nil
}

// GenerateNoBayar generates a new payment number
func (r *MySQLBillingRepository) GenerateNoBayar(ctx context.Context, prefix string) (string, error) {
	// Format: PREFIX.DD.MM.YYYY.HH.MM.SS
	// Example: BY.19.04.2026.14.30.25
	now := time.Now()
	return fmt.Sprintf("%s.%s", prefix, now.Format("02.01.2006.15.04.05")), nil
}
