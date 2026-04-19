// Package service provides business logic layer for mLITE API
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
)

var (
	ErrDebtNotFound         = errors.New("patient debt not found")
	ErrDebtAlreadyExists    = errors.New("patient debt already exists for this visit")
	ErrPaymentNotFound      = errors.New("payment not found")
	ErrInvalidPaymentMethod = errors.New("invalid payment method")
	ErrPaymentExceedsDebt   = errors.New("payment amount exceeds outstanding debt")
)

// BillingService provides business logic for billing operations
type BillingService struct {
	repo repository.BillingRepository
}

// NewBillingService creates a new BillingService instance
func NewBillingService(repo repository.BillingRepository) *BillingService {
	return &BillingService{
		repo: repo,
	}
}

// ========================================
// Patient Debt (Piutang) Operations
// ========================================

// CreatePatientDebt creates a new patient debt record for a visit
func (s *BillingService) CreatePatientDebt(ctx context.Context, debt *model.PatientDebt, billingPrefix string) error {
	// Check if debt already exists for this visit
	existingDebt, err := s.repo.GetDebtByNoRawat(ctx, debt.NoRawat)
	if err == nil && existingDebt != nil {
		return ErrDebtAlreadyExists
	}

	// Validate required fields
	if debt.NoRawat == "" {
		return errors.New("visit number (no_rawat) is required")
	}
	if debt.NoRkmMedis == "" {
		return errors.New("patient number (no_rkm_medis) is required")
	}
	if debt.JumlahTagihan <= 0 {
		return errors.New("billing amount must be greater than zero")
	}

	// Generate billing number if not provided
	if debt.KdBilling == "" {
		kdBilling, err := s.repo.GenerateKdBilling(ctx, billingPrefix)
		if err != nil {
			return fmt.Errorf("failed to generate billing number: %w", err)
		}
		debt.KdBilling = kdBilling
	}

	// Set timestamps
	now := time.Now()
	if debt.TglBilling == "" {
		debt.TglBilling = now.Format("2006-01-02")
	}
	if debt.JamBilling == "" {
		debt.JamBilling = now.Format("15:04:05")
	}

	// Initialize payment amounts
	debt.JumlahBayar = 0
	debt.JumlahHutang = debt.JumlahTagihan
	debt.Status = "Belum"
	debt.CreatedAt = now
	debt.UpdatedAt = now

	// Create debt record
	if err := s.repo.CreateDebt(ctx, debt); err != nil {
		return fmt.Errorf("failed to create patient debt: %w", err)
	}

	return nil
}

// GetPatientDebt retrieves a patient debt by visit number
func (s *BillingService) GetPatientDebt(ctx context.Context, noRawat string) (*model.PatientDebt, error) {
	debt, err := s.repo.GetDebtByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, ErrDebtNotFound
	}
	return debt, nil
}

// GetPatientDebtByKdBilling retrieves a patient debt by billing code
func (s *BillingService) GetPatientDebtByKdBilling(ctx context.Context, kdBilling string) (*model.PatientDebt, error) {
	debt, err := s.repo.GetDebtByKdBilling(ctx, kdBilling)
	if err != nil {
		return nil, ErrDebtNotFound
	}
	return debt, nil
}

// GetPatientDebts retrieves debts with pagination and filters
func (s *BillingService) GetPatientDebts(ctx context.Context, page, perPage int, tglAwal, tglAkhir, status, noRkmMedis string) ([]model.PatientDebt, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.repo.GetDebts(ctx, page, perPage, tglAwal, tglAkhir, status, noRkmMedis)
}

// UpdatePatientDebt updates a patient debt record
func (s *BillingService) UpdatePatientDebt(ctx context.Context, debt *model.PatientDebt) error {
	// Check if debt exists
	existingDebt, err := s.repo.GetDebtByNoRawat(ctx, debt.NoRawat)
	if err != nil {
		return ErrDebtNotFound
	}

	// Preserve fields that shouldn't be changed
	debt.ID = existingDebt.ID
	debt.KdBilling = existingDebt.KdBilling
	debt.CreatedAt = existingDebt.CreatedAt
	debt.UpdatedAt = time.Now()

	// Update debt
	if err := s.repo.UpdateDebt(ctx, debt); err != nil {
		return fmt.Errorf("failed to update patient debt: %w", err)
	}

	return nil
}

// DeletePatientDebt soft-deletes a patient debt record
func (s *BillingService) DeletePatientDebt(ctx context.Context, noRawat string) error {
	// Check if debt exists
	_, err := s.repo.GetDebtByNoRawat(ctx, noRawat)
	if err != nil {
		return ErrDebtNotFound
	}

	return s.repo.DeleteDebt(ctx, noRawat)
}

// ========================================
// Payment Operations
// ========================================

// RecordPayment records a new payment for a patient visit
func (s *BillingService) RecordPayment(ctx context.Context, payment *model.Payment, paymentPrefix string) error {
	// Validate payment method
	if !model.IsValidMethod(payment.Metode) {
		return ErrInvalidPaymentMethod
	}

	// Validate payment amount
	if payment.JumlahBayar <= 0 {
		return errors.New("payment amount must be greater than zero")
	}

	// Get the debt record
	debt, err := s.repo.GetDebtByNoRawat(ctx, payment.NoRawat)
	if err != nil {
		return ErrDebtNotFound
	}

	// Get total payments already made for this visit
	totalPaid, err := s.repo.CalculateTotalPayment(ctx, payment.NoRawat)
	if err != nil {
		return fmt.Errorf("failed to calculate total payments: %w", err)
	}

	// Check if payment exceeds remaining debt
	outstanding := debt.JumlahTagihan - totalPaid
	if payment.JumlahBayar > outstanding {
		return ErrPaymentExceedsDebt
	}

	// Generate payment number if not provided
	if payment.NoBayar == "" {
		noBayar, err := s.repo.GenerateNoBayar(ctx, paymentPrefix)
		if err != nil {
			return fmt.Errorf("failed to generate payment number: %w", err)
		}
		payment.NoBayar = noBayar
	}

	// Set timestamps
	now := time.Now()
	if payment.TglBayar == "" {
		payment.TglBayar = now.Format("2006-01-02")
	}
	if payment.JamBayar == "" {
		payment.JamBayar = now.Format("15:04:05")
	}
	payment.CreatedAt = now
	payment.UpdatedAt = now

	// Create payment record
	if err := s.repo.CreatePayment(ctx, payment); err != nil {
		return fmt.Errorf("failed to create payment: %w", err)
	}

	// Update debt status
	newTotalPaid := totalPaid + payment.JumlahBayar
	newOutstanding := debt.JumlahTagihan - newTotalPaid

	var newStatus string
	if newOutstanding <= 0 {
		newStatus = "Lunas"
	} else if newTotalPaid > 0 {
		newStatus = "Sebagian"
	} else {
		newStatus = "Belum"
	}

	if err := s.repo.UpdateDebtStatus(ctx, payment.NoRawat, newTotalPaid, newOutstanding, newStatus); err != nil {
		return fmt.Errorf("failed to update debt status: %w", err)
	}

	return nil
}

// GetPayment retrieves a payment by payment number
func (s *BillingService) GetPayment(ctx context.Context, noBayar string) (*model.Payment, error) {
	payment, err := s.repo.GetPaymentByNoBayar(ctx, noBayar)
	if err != nil {
		return nil, ErrPaymentNotFound
	}
	return payment, nil
}

// GetPaymentHistory retrieves all payments for a visit
func (s *BillingService) GetPaymentHistory(ctx context.Context, noRawat string) ([]model.Payment, error) {
	return s.repo.GetPaymentsByNoRawat(ctx, noRawat)
}

// GetPayments retrieves payments with pagination and filters
func (s *BillingService) GetPayments(ctx context.Context, page, perPage int, tglAwal, tglAkhir, metode, noRawat string) ([]model.Payment, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.repo.GetPayments(ctx, page, perPage, tglAwal, tglAkhir, metode, noRawat)
}

// UpdatePayment updates an existing payment record
func (s *BillingService) UpdatePayment(ctx context.Context, payment *model.Payment) error {
	// Check if payment exists
	existingPayment, err := s.repo.GetPaymentByNoBayar(ctx, payment.NoBayar)
	if err != nil {
		return ErrPaymentNotFound
	}

	// Preserve fields that shouldn't be changed
	payment.ID = existingPayment.ID
	payment.NoRawat = existingPayment.NoRawat
	payment.CreatedAt = existingPayment.CreatedAt
	payment.UpdatedAt = time.Now()

	// Update payment
	if err := s.repo.UpdatePayment(ctx, payment); err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}

	return nil
}

// DeletePayment soft-deletes a payment record
func (s *BillingService) DeletePayment(ctx context.Context, noBayar string) error {
	// Get payment to find the visit number
	payment, err := s.repo.GetPaymentByNoBayar(ctx, noBayar)
	if err != nil {
		return ErrPaymentNotFound
	}

	// Delete the payment
	if err := s.repo.DeletePayment(ctx, noBayar); err != nil {
		return fmt.Errorf("failed to delete payment: %w", err)
	}

	// Recalculate and update debt status
	totalPaid, err := s.repo.CalculateTotalPayment(ctx, payment.NoRawat)
	if err != nil {
		return fmt.Errorf("failed to recalculate total payments: %w", err)
	}

	debt, err := s.repo.GetDebtByNoRawat(ctx, payment.NoRawat)
	if err != nil {
		return fmt.Errorf("failed to get debt: %w", err)
	}

	newOutstanding := debt.JumlahTagihan - totalPaid
	var newStatus string
	if newOutstanding <= 0 {
		newStatus = "Lunas"
	} else if totalPaid > 0 {
		newStatus = "Sebagian"
	} else {
		newStatus = "Belum"
	}

	if err := s.repo.UpdateDebtStatus(ctx, payment.NoRawat, totalPaid, newOutstanding, newStatus); err != nil {
		return fmt.Errorf("failed to update debt status: %w", err)
	}

	return nil
}

// ========================================
// Calculation & Aggregation Operations
// ========================================

// CalculateOutstanding calculates the outstanding balance for a visit
func (s *BillingService) CalculateOutstanding(ctx context.Context, noRawat string) (float64, error) {
	// Get the debt record
	debt, err := s.repo.GetDebtByNoRawat(ctx, noRawat)
	if err != nil {
		return 0, ErrDebtNotFound
	}

	// Get total payments
	totalPaid, err := s.repo.CalculateTotalPayment(ctx, noRawat)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate total payments: %w", err)
	}

	return debt.JumlahTagihan - totalPaid, nil
}

// CalculatePatientTotalDebt calculates total outstanding debt for a patient
func (s *BillingService) CalculatePatientTotalDebt(ctx context.Context, noRkmMedis string) (float64, error) {
	return s.repo.CalculateTotalDebt(ctx, noRkmMedis)
}

// GetOutstandingDebts retrieves all debts with outstanding balance
func (s *BillingService) GetOutstandingDebts(ctx context.Context, page, perPage int, noRkmMedis string) ([]model.PatientDebt, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.repo.GetOutstandingDebts(ctx, page, perPage, noRkmMedis)
}

// GenerateBillingNumber generates a new billing number
func (s *BillingService) GenerateBillingNumber(ctx context.Context, prefix string) (string, error) {
	return s.repo.GenerateKdBilling(ctx, prefix)
}

// GeneratePaymentNumber generates a new payment number
func (s *BillingService) GeneratePaymentNumber(ctx context.Context, prefix string) (string, error) {
	return s.repo.GenerateNoBayar(ctx, prefix)
}
