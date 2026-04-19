// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// BillingRepository defines the interface for billing data operations
type BillingRepository interface {
	// ========================================
	// Patient Debt (Piutang) Operations
	// ========================================

	// CreateDebt creates a new patient debt record
	CreateDebt(ctx context.Context, debt *model.PatientDebt) error

	// GetDebtByNoRawat retrieves a debt record by visit number
	GetDebtByNoRawat(ctx context.Context, noRawat string) (*model.PatientDebt, error)

	// GetDebtByKdBilling retrieves a debt record by billing code
	GetDebtByKdBilling(ctx context.Context, kdBilling string) (*model.PatientDebt, error)

	// GetDebts retrieves debt records with filters and pagination
	GetDebts(ctx context.Context, page, perPage int, tglAwal, tglAkhir, status, noRkmMedis string) ([]model.PatientDebt, int64, error)

	// UpdateDebt updates an existing debt record
	UpdateDebt(ctx context.Context, debt *model.PatientDebt) error

	// UpdateDebtStatus updates only the status and payment amounts
	UpdateDebtStatus(ctx context.Context, noRawat string, jumlahBayar, jumlahHutang float64, status string) error

	// DeleteDebt soft-deletes a debt record
	DeleteDebt(ctx context.Context, noRawat string) error

	// ========================================
	// Payment Operations
	// ========================================

	// CreatePayment creates a new payment record
	CreatePayment(ctx context.Context, payment *model.Payment) error

	// GetPaymentByNoBayar retrieves a payment by payment number
	GetPaymentByNoBayar(ctx context.Context, noBayar string) (*model.Payment, error)

	// GetPaymentsByNoRawat retrieves all payments for a visit
	GetPaymentsByNoRawat(ctx context.Context, noRawat string) ([]model.Payment, error)

	// GetPayments retrieves payments with filters and pagination
	GetPayments(ctx context.Context, page, perPage int, tglAwal, tglAkhir, metode, noRawat string) ([]model.Payment, int64, error)

	// UpdatePayment updates an existing payment record
	UpdatePayment(ctx context.Context, payment *model.Payment) error

	// DeletePayment soft-deletes a payment record
	DeletePayment(ctx context.Context, noBayar string) error

	// ========================================
	// Calculation & Aggregation Operations
	// ========================================

	// CalculateTotalDebt calculates total debt for a patient
	CalculateTotalDebt(ctx context.Context, noRkmMedis string) (float64, error)

	// CalculateTotalPayment calculates total payment for a visit
	CalculateTotalPayment(ctx context.Context, noRawat string) (float64, error)

	// GetOutstandingDebts retrieves all debts with outstanding balance
	GetOutstandingDebts(ctx context.Context, page, perPage int, noRkmMedis string) ([]model.PatientDebt, int64, error)

	// GenerateKdBilling generates a new billing number
	GenerateKdBilling(ctx context.Context, prefix string) (string, error)

	// GenerateNoBayar generates a new payment number
	GenerateNoBayar(ctx context.Context, prefix string) (string, error)
}
