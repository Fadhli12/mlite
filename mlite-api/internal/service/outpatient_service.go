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
	ErrOutpatientRecordNotFound      = errors.New("outpatient record not found")
	ErrOutpatientRecordAlreadyExists = errors.New("outpatient record already exists")
	ErrDiagnosisNotFound             = errors.New("diagnosis not found")
	ErrDiagnosisAlreadyExists        = errors.New("diagnosis already exists")
	ErrProcedureNotFound             = errors.New("procedure not found")
	ErrProcedureAlreadyExists        = errors.New("procedure already exists")
	ErrDiseaseNotFound               = errors.New("disease not found")
)

// OutpatientService provides business logic for outpatient record operations
type OutpatientService struct {
	repo          repository.OutpatientRepository
	diagnosisRepo repository.DiagnosisRepository
	procedureRepo repository.ProcedureRepository
	diseaseRepo   repository.DiseaseRepository
}

// NewOutpatientService creates a new OutpatientService instance
func NewOutpatientService(
	repo repository.OutpatientRepository,
	diagnosisRepo repository.DiagnosisRepository,
	procedureRepo repository.ProcedureRepository,
	diseaseRepo repository.DiseaseRepository,
) *OutpatientService {
	return &OutpatientService{
		repo:          repo,
		diagnosisRepo: diagnosisRepo,
		procedureRepo: procedureRepo,
		diseaseRepo:   diseaseRepo,
	}
}

// CreateOutpatientRecord creates a new outpatient record
func (s *OutpatientService) CreateOutpatientRecord(ctx context.Context, record *model.OutpatientRecord) error {
	// Validate required fields
	if record.NoRawat == "" {
		return errors.New("no_rawat is required")
	}
	if record.TglPerawatan == "" {
		return errors.New("tgl_perawatan is required")
	}
	if record.JamRawat == "" {
		return errors.New("jam_rawat is required")
	}
	if record.Tensi == "" {
		return errors.New("blood pressure (tensi) is required")
	}
	if record.NIP == "" {
		return errors.New("staff ID (nip) is required")
	}

	// Check if record already exists
	exists, err := s.repo.ExistsByID(ctx, record.NoRawat, record.TglPerawatan, record.JamRawat)
	if err != nil {
		return fmt.Errorf("failed to check record existence: %w", err)
	}
	if exists {
		return ErrOutpatientRecordAlreadyExists
	}

	// Set timestamps
	record.CreatedAt = time.Now()
	record.UpdatedAt = time.Now()

	// Create record
	if err := s.repo.Create(ctx, record); err != nil {
		return fmt.Errorf("failed to create outpatient record: %w", err)
	}

	return nil
}

// GetOutpatientRecord retrieves outpatient records by visit number
func (s *OutpatientService) GetOutpatientRecord(ctx context.Context, noRawat string) ([]model.OutpatientRecord, error) {
	records, err := s.repo.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, ErrOutpatientRecordNotFound
	}
	return records, nil
}

// GetOutpatientRecordWithDetails retrieves outpatient record with diagnoses and procedures
func (s *OutpatientService) GetOutpatientRecordWithDetails(ctx context.Context, noRawat string) (*model.OutpatientRecordWithDetails, error) {
	details, err := s.repo.GetByNoRawatWithDetails(ctx, noRawat)
	if err != nil {
		return nil, ErrOutpatientRecordNotFound
	}
	return details, nil
}

// GetOutpatientRecordByID retrieves a single outpatient record by composite key
func (s *OutpatientService) GetOutpatientRecordByID(ctx context.Context, noRawat, tglPerawatan, jamRawat string) (*model.OutpatientRecord, error) {
	record, err := s.repo.GetByID(ctx, noRawat, tglPerawatan, jamRawat)
	if err != nil {
		return nil, ErrOutpatientRecordNotFound
	}
	return record, nil
}

// UpdateOutpatientRecord updates an existing outpatient record
func (s *OutpatientService) UpdateOutpatientRecord(ctx context.Context, record *model.OutpatientRecord) error {
	// Check if record exists
	existing, err := s.repo.GetByID(ctx, record.NoRawat, record.TglPerawatan, record.JamRawat)
	if err != nil {
		return ErrOutpatientRecordNotFound
	}

	// Preserve fields that shouldn't be changed
	record.CreatedAt = existing.CreatedAt
	record.UpdatedAt = time.Now()

	// Update record
	if err := s.repo.Update(ctx, record); err != nil {
		return fmt.Errorf("failed to update outpatient record: %w", err)
	}

	return nil
}

// DeleteOutpatientRecord deletes an outpatient record
func (s *OutpatientService) DeleteOutpatientRecord(ctx context.Context, noRawat, tglPerawatan, jamRawat string) error {
	// Check if record exists
	_, err := s.repo.GetByID(ctx, noRawat, tglPerawatan, jamRawat)
	if err != nil {
		return ErrOutpatientRecordNotFound
	}

	return s.repo.Delete(ctx, noRawat, tglPerawatan, jamRawat)
}

// ListOutpatientRecords retrieves outpatient records with pagination and filters
func (s *OutpatientService) ListOutpatientRecords(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo string) ([]model.OutpatientRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.repo.List(ctx, page, perPage, noRawat, tglFrom, tglTo)
}

// CountOutpatientRecords counts outpatient records
func (s *OutpatientService) CountOutpatientRecords(ctx context.Context, noRawat string) (int64, error) {
	return s.repo.Count(ctx, noRawat)
}

// CreateDiagnosis creates a new diagnosis for a visit
func (s *OutpatientService) CreateDiagnosis(ctx context.Context, diagnosis *model.Diagnosis) error {
	// Validate required fields
	if diagnosis.NoRawat == "" {
		return errors.New("no_rawat is required")
	}
	if diagnosis.KdPenyakit == "" {
		return errors.New("kd_penyakit is required")
	}

	// Check if diagnosis already exists
	exists, err := s.diagnosisRepo.Exists(ctx, diagnosis.NoRawat, diagnosis.KdPenyakit)
	if err != nil {
		return fmt.Errorf("failed to check diagnosis existence: %w", err)
	}
	if exists {
		return ErrDiagnosisAlreadyExists
	}

	// Verify disease exists
	_, err = s.diseaseRepo.GetByKdPenyakit(ctx, diagnosis.KdPenyakit)
	if err != nil {
		return fmt.Errorf("invalid disease code: %w", err)
	}

	// Set timestamps
	diagnosis.CreatedAt = time.Now()
	diagnosis.UpdatedAt = time.Now()

	// Set default priority if not set
	if diagnosis.Prioritas == 0 {
		diagnosis.Prioritas = 1
	}

	// Create diagnosis
	if err := s.diagnosisRepo.Create(ctx, diagnosis); err != nil {
		return fmt.Errorf("failed to create diagnosis: %w", err)
	}

	return nil
}

// GetDiagnoses retrieves all diagnoses for a visit
func (s *OutpatientService) GetDiagnoses(ctx context.Context, noRawat string) ([]model.Diagnosis, error) {
	return s.diagnosisRepo.GetByNoRawatWithDetails(ctx, noRawat)
}

// GetPrimaryDiagnosis retrieves the primary diagnosis for a visit
func (s *OutpatientService) GetPrimaryDiagnosis(ctx context.Context, noRawat string) (*model.Diagnosis, error) {
	return s.diagnosisRepo.GetPrimaryDiagnosis(ctx, noRawat)
}

// DeleteDiagnosis deletes a diagnosis
func (s *OutpatientService) DeleteDiagnosis(ctx context.Context, noRawat, kdPenyakit string) error {
	exists, err := s.diagnosisRepo.Exists(ctx, noRawat, kdPenyakit)
	if err != nil {
		return fmt.Errorf("failed to check diagnosis existence: %w", err)
	}
	if !exists {
		return ErrDiagnosisNotFound
	}

	return s.diagnosisRepo.Delete(ctx, noRawat, kdPenyakit)
}

// CreateProcedure creates a new procedure for a visit
func (s *OutpatientService) CreateProcedure(ctx context.Context, procedure *model.Procedure) error {
	// Validate required fields
	if procedure.NoRawat == "" {
		return errors.New("no_rawat is required")
	}
	if procedure.Kode == "" {
		return errors.New("kode is required")
	}

	// Check if procedure already exists
	exists, err := s.procedureRepo.Exists(ctx, procedure.NoRawat, procedure.Kode)
	if err != nil {
		return fmt.Errorf("failed to check procedure existence: %w", err)
	}
	if exists {
		return ErrProcedureAlreadyExists
	}

	// Set timestamps
	procedure.CreatedAt = time.Now()
	procedure.UpdatedAt = time.Now()

	// Set default priority if not set
	if procedure.Prioritas == 0 {
		procedure.Prioritas = 1
	}

	// Create procedure
	if err := s.procedureRepo.Create(ctx, procedure); err != nil {
		return fmt.Errorf("failed to create procedure: %w", err)
	}

	return nil
}

// GetProcedures retrieves all procedures for a visit
func (s *OutpatientService) GetProcedures(ctx context.Context, noRawat string) ([]model.Procedure, error) {
	return s.procedureRepo.GetByNoRawat(ctx, noRawat)
}

// DeleteProcedure deletes a procedure
func (s *OutpatientService) DeleteProcedure(ctx context.Context, noRawat, kode string) error {
	exists, err := s.procedureRepo.Exists(ctx, noRawat, kode)
	if err != nil {
		return fmt.Errorf("failed to check procedure existence: %w", err)
	}
	if !exists {
		return ErrProcedureNotFound
	}

	return s.procedureRepo.Delete(ctx, noRawat, kode)
}

// SearchDiseases searches diseases by name or code
func (s *OutpatientService) SearchDiseases(ctx context.Context, query string, limit int) ([]model.Disease, error) {
	if query == "" {
		return nil, errors.New("search query is required")
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	return s.diseaseRepo.Search(ctx, query, limit)
}

// GetDiseaseByCode retrieves a disease by code
func (s *OutpatientService) GetDiseaseByCode(ctx context.Context, kdPenyakit string) (*model.Disease, error) {
	disease, err := s.diseaseRepo.GetByKdPenyakit(ctx, kdPenyakit)
	if err != nil {
		return nil, ErrDiseaseNotFound
	}
	return disease, nil
}
