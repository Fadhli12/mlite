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
	ErrRegistrationNotFound    = errors.New("registration not found")
	ErrNoRawatExists           = errors.New("visit number already exists")
	ErrInvalidRegistrationData = errors.New("invalid registration data")
	ErrDoctorNotFound          = errors.New("doctor not found")
	ErrPoliklinikNotFound      = errors.New("polyclinic not found")
)

// RegistrationService provides business logic for registration operations
type RegistrationService struct {
	regRepo    repository.RegistrationRepository
	doctorRepo repository.DoctorRepository
	polyRepo   repository.PoliklinikRepository
}

// NewRegistrationService creates a new RegistrationService instance
func NewRegistrationService(
	regRepo repository.RegistrationRepository,
	doctorRepo repository.DoctorRepository,
	polyRepo repository.PoliklinikRepository,
) *RegistrationService {
	return &RegistrationService{
		regRepo:    regRepo,
		doctorRepo: doctorRepo,
		polyRepo:   polyRepo,
	}
}

// CreateRegistration creates a new registration with auto-generated visit number
func (s *RegistrationService) CreateRegistration(ctx context.Context, registration *model.Registration) error {
	// If no visit number provided, generate one
	if registration.NoRawat == "" {
		noRawat, err := s.regRepo.GenerateNoRawat(ctx)
		if err != nil {
			return fmt.Errorf("failed to generate visit number: %w", err)
		}
		registration.NoRawat = noRawat
	} else {
		// Check if the provided visit number already exists
		exists, err := s.regRepo.ExistsByNoRawat(ctx, registration.NoRawat)
		if err != nil {
			return fmt.Errorf("failed to check visit number existence: %w", err)
		}
		if exists {
			return ErrNoRawatExists
		}
	}

	// Validate required fields
	if registration.NoRkmMedis == "" {
		return errors.New("patient medical record number is required")
	}
	if registration.KdDokter == "" {
		return errors.New("doctor code is required")
	}
	if registration.KdPoli == "" {
		return errors.New("polyclinic code is required")
	}

	// Set default values
	if registration.TglRegistrasi == "" {
		registration.TglRegistrasi = time.Now().Format("2006-01-02")
	}
	if registration.JamReg == "" {
		registration.JamReg = time.Now().Format("15:04:05")
	}
	if registration.Stts == "" {
		registration.Stts = "Belum"
	}
	if registration.SttsDaftar == "" {
		registration.SttsDaftar = "Baru"
	}
	if registration.StatusLanjut == "" {
		registration.StatusLanjut = "Ralan"
	}
	if registration.StatusBayar == "" {
		registration.StatusBayar = "Belum Bayar"
	}
	if registration.StatusPoli == "" {
		registration.StatusPoli = "Baru"
	}

	// Set timestamps
	registration.CreatedAt = time.Now()
	registration.UpdatedAt = time.Now()

	// Create registration
	if err := s.regRepo.Create(ctx, registration); err != nil {
		return fmt.Errorf("failed to create registration: %w", err)
	}

	return nil
}

// GetRegistration retrieves a registration by visit number
func (s *RegistrationService) GetRegistration(ctx context.Context, noRawat string) (*model.Registration, error) {
	registration, err := s.regRepo.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, ErrRegistrationNotFound
	}
	return registration, nil
}

// GetRegistrationsByNoReg retrieves registrations by registration number
func (s *RegistrationService) GetRegistrationsByNoReg(ctx context.Context, noReg string) ([]model.Registration, error) {
	registrations, err := s.regRepo.GetByNoReg(ctx, noReg)
	if err != nil {
		return nil, fmt.Errorf("failed to get registrations: %w", err)
	}
	return registrations, nil
}

// UpdateRegistration updates registration information
func (s *RegistrationService) UpdateRegistration(ctx context.Context, registration *model.Registration) error {
	// Check if registration exists
	existingRegistration, err := s.regRepo.GetByNoRawat(ctx, registration.NoRawat)
	if err != nil {
		return ErrRegistrationNotFound
	}

	// Preserve fields that shouldn't be changed
	registration.CreatedAt = existingRegistration.CreatedAt
	registration.UpdatedAt = time.Now()

	// Update registration
	if err := s.regRepo.Update(ctx, registration); err != nil {
		return fmt.Errorf("failed to update registration: %w", err)
	}

	return nil
}

// DeleteRegistration soft-deletes a registration
func (s *RegistrationService) DeleteRegistration(ctx context.Context, noRawat string) error {
	// Check if registration exists
	_, err := s.regRepo.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return ErrRegistrationNotFound
	}

	return s.regRepo.Delete(ctx, noRawat)
}

// RestoreRegistration restores a soft-deleted registration
func (s *RegistrationService) RestoreRegistration(ctx context.Context, noRawat string) error {
	return s.regRepo.Restore(ctx, noRawat)
}

// ListRegistrations retrieves registrations with pagination and filters
func (s *RegistrationService) ListRegistrations(ctx context.Context, page, perPage int, date, kdPoli, kdDokter string) ([]model.Registration, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.regRepo.List(ctx, page, perPage, date, kdPoli, kdDokter)
}

// GenerateVisitNumber generates a new visit number
func (s *RegistrationService) GenerateVisitNumber(ctx context.Context) (string, error) {
	return s.regRepo.GenerateNoRawat(ctx)
}

// CountRegistrations counts all registrations matching optional filter criteria
func (s *RegistrationService) CountRegistrations(ctx context.Context, date, kdPoli string) (int64, error) {
	return s.regRepo.Count(ctx, date, kdPoli)
}

// GetDoctor retrieves a doctor by code
func (s *RegistrationService) GetDoctor(ctx context.Context, kdDokter string) (*model.Doctor, error) {
	doctor, err := s.doctorRepo.GetByKdDokter(ctx, kdDokter)
	if err != nil {
		return nil, ErrDoctorNotFound
	}
	return doctor, nil
}

// GetAllDoctors retrieves all active doctors
func (s *RegistrationService) GetAllDoctors(ctx context.Context) ([]model.Doctor, error) {
	return s.doctorRepo.GetAll(ctx)
}

// ListDoctors retrieves doctors with pagination and search
func (s *RegistrationService) ListDoctors(ctx context.Context, page, perPage int, search string) ([]model.Doctor, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}
	return s.doctorRepo.List(ctx, page, perPage, search)
}

// GetPoliklinik retrieves a polyclinic by code
func (s *RegistrationService) GetPoliklinik(ctx context.Context, kdPoli string) (*model.Poliklinik, error) {
	poly, err := s.polyRepo.GetByKdPoli(ctx, kdPoli)
	if err != nil {
		return nil, ErrPoliklinikNotFound
	}
	return poly, nil
}

// GetAllPolikliniks retrieves all active polyclinics
func (s *RegistrationService) GetAllPolikliniks(ctx context.Context) ([]model.Poliklinik, error) {
	return s.polyRepo.GetAll(ctx)
}

// ListPolikliniks retrieves polyclinics with pagination and search
func (s *RegistrationService) ListPolikliniks(ctx context.Context, page, perPage int, search string) ([]model.Poliklinik, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}
	return s.polyRepo.List(ctx, page, perPage, search)
}
