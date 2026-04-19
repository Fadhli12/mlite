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
	ErrPatientNotFound      = errors.New("patient not found")
	ErrPatientAlreadyExists = errors.New("patient already exists")
	ErrNoRkmMedisExists     = errors.New("medical record number already exists")
)

// PatientService provides business logic for patient operations
type PatientService struct {
	repo      repository.PatientRepository
	payerRepo repository.PayerRepository
}

// NewPatientService creates a new PatientService instance
func NewPatientService(repo repository.PatientRepository, payerRepo repository.PayerRepository) *PatientService {
	return &PatientService{
		repo:      repo,
		payerRepo: payerRepo,
	}
}

// CreatePatient creates a new patient with auto-generated medical record number
func (s *PatientService) CreatePatient(ctx context.Context, patient *model.Patient) error {
	// If no medical record number provided, generate one
	if patient.NoRkmMedis == "" {
		noRkmMedis, err := s.repo.GenerateNoRkmMedis(ctx)
		if err != nil {
			return fmt.Errorf("failed to generate medical record number: %w", err)
		}
		patient.NoRkmMedis = noRkmMedis
	} else {
		// Check if the provided medical record number already exists
		exists, err := s.repo.ExistsByNoRkmMedis(ctx, patient.NoRkmMedis)
		if err != nil {
			return fmt.Errorf("failed to check medical record number existence: %w", err)
		}
		if exists {
			return ErrNoRkmMedisExists
		}
	}

	// Validate required fields
	if patient.NmPasien == "" {
		return errors.New("patient name is required")
	}

	// Set default values
	if patient.TglDaftar == "" {
		patient.TglDaftar = time.Now().Format("2006-01-02")
	}

	// Set timestamps
	patient.CreatedAt = time.Now()
	patient.UpdatedAt = time.Now()

	// Create patient
	if err := s.repo.Create(ctx, patient); err != nil {
		return fmt.Errorf("failed to create patient: %w", err)
	}

	return nil
}

// GetPatient retrieves a patient by medical record number
func (s *PatientService) GetPatient(ctx context.Context, noRkmMedis string) (*model.Patient, error) {
	patient, err := s.repo.GetByNoRkmMedis(ctx, noRkmMedis)
	if err != nil {
		return nil, ErrPatientNotFound
	}
	return patient, nil
}

// UpdatePatient updates patient information
func (s *PatientService) UpdatePatient(ctx context.Context, patient *model.Patient) error {
	// Check if patient exists
	existingPatient, err := s.repo.GetByNoRkmMedis(ctx, patient.NoRkmMedis)
	if err != nil {
		return ErrPatientNotFound
	}

	// Preserve fields that shouldn't be changed
	patient.CreatedAt = existingPatient.CreatedAt
	patient.UpdatedAt = time.Now()

	// Update patient
	if err := s.repo.Update(ctx, patient); err != nil {
		return fmt.Errorf("failed to update patient: %w", err)
	}

	return nil
}

// DeletePatient soft-deletes a patient
func (s *PatientService) DeletePatient(ctx context.Context, noRkmMedis string) error {
	// Check if patient exists
	_, err := s.repo.GetByNoRkmMedis(ctx, noRkmMedis)
	if err != nil {
		return ErrPatientNotFound
	}

	return s.repo.Delete(ctx, noRkmMedis)
}

// RestorePatient restores a soft-deleted patient
func (s *PatientService) RestorePatient(ctx context.Context, noRkmMedis string) error {
	return s.repo.Restore(ctx, noRkmMedis)
}

// ListPatients retrieves patients with pagination and filters
func (s *PatientService) ListPatients(ctx context.Context, page, perPage int, search, kdPj, tglDaftarFrom, tglDaftarTo string) ([]model.Patient, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.repo.List(ctx, page, perPage, search, kdPj, tglDaftarFrom, tglDaftarTo)
}

// SearchPatients retrieves patients matching search criteria
func (s *PatientService) SearchPatients(ctx context.Context, search string, page, perPage int) ([]model.Patient, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.repo.List(ctx, page, perPage, search, "", "", "")
}

// GenerateMedicalRecordNumber generates a new medical record number
func (s *PatientService) GenerateMedicalRecordNumber(ctx context.Context) (string, error) {
	return s.repo.GenerateNoRkmMedis(ctx)
}

// CountPatients counts all patients matching optional search criteria
func (s *PatientService) CountPatients(ctx context.Context, search string) (int64, error) {
	return s.repo.Count(ctx, search)
}

// GetPatientWithHistory retrieves a patient with visit history
// Note: This is a simplified version. The full implementation would include
// visit history from reg_periksa table
func (s *PatientService) GetPatientWithHistory(ctx context.Context, noRkmMedis string) (*model.Patient, []interface{}, error) {
	patient, err := s.repo.GetByNoRkmMedis(ctx, noRkmMedis)
	if err != nil {
		return nil, nil, ErrPatientNotFound
	}

	// TODO: Implement visit history retrieval from reg_periksa table
	// This would require a separate repository for visit history
	var history []interface{} // Placeholder for visit history

	return patient, history, nil
}
