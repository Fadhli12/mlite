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
	ErrSEPNotFound      = errors.New("SEP not found")
	ErrSEPAlreadyExists = errors.New("SEP already exists")
	ErrReferralNotFound = errors.New("referral not found")
	ErrPRBNotFound      = errors.New("PRB not found")
)

// BPJSService provides business logic for BPJS operations (SEP, Referral, PRB)
type BPJSService struct {
	sepRepo      repository.SEPRepository
	referralRepo repository.ReferralRepository
	prbRepo      repository.PRBRepository
}

// NewBPJSService creates a new BPJSService instance
func NewBPJSService(
	sepRepo repository.SEPRepository,
	referralRepo repository.ReferralRepository,
	prbRepo repository.PRBRepository,
) *BPJSService {
	return &BPJSService{
		sepRepo:      sepRepo,
		referralRepo: referralRepo,
		prbRepo:      prbRepo,
	}
}

// ============================================================================
// SEP Operations
// ============================================================================

// CreateSEP creates a new SEP
func (s *BPJSService) CreateSEP(ctx context.Context, sep *model.SEP) error {
	// Check if SEP already exists
	exists, err := s.sepRepo.ExistsByNoSep(ctx, sep.NoSep)
	if err != nil {
		return fmt.Errorf("failed to check SEP existence: %w", err)
	}
	if exists {
		return ErrSEPAlreadyExists
	}

	// Set timestamps
	sep.CreatedAt = time.Now()
	sep.UpdatedAt = time.Now()

	// Create SEP
	if err := s.sepRepo.Create(ctx, sep); err != nil {
		return fmt.Errorf("failed to create SEP: %w", err)
	}

	return nil
}

// GetSEP retrieves a SEP by SEP number
func (s *BPJSService) GetSEP(ctx context.Context, noSep string) (*model.SEP, error) {
	sep, err := s.sepRepo.GetByNoSep(ctx, noSep)
	if err != nil {
		return nil, ErrSEPNotFound
	}
	return sep, nil
}

// GetSEPByNoRawat retrieves a SEP by visit number
func (s *BPJSService) GetSEPByNoRawat(ctx context.Context, noRawat string) (*model.SEP, error) {
	sep, err := s.sepRepo.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, ErrSEPNotFound
	}
	return sep, nil
}

// UpdateSEP updates SEP information
func (s *BPJSService) UpdateSEP(ctx context.Context, sep *model.SEP) error {
	// Check if SEP exists
	_, err := s.sepRepo.GetByNoSep(ctx, sep.NoSep)
	if err != nil {
		return ErrSEPNotFound
	}

	sep.UpdatedAt = time.Now()

	// Update SEP
	if err := s.sepRepo.Update(ctx, sep); err != nil {
		return fmt.Errorf("failed to update SEP: %w", err)
	}

	return nil
}

// DeleteSEP soft-deletes a SEP
func (s *BPJSService) DeleteSEP(ctx context.Context, noSep string) error {
	// Check if SEP exists
	_, err := s.sepRepo.GetByNoSep(ctx, noSep)
	if err != nil {
		return ErrSEPNotFound
	}

	return s.sepRepo.Delete(ctx, noSep)
}

// RestoreSEP restores a soft-deleted SEP
func (s *BPJSService) RestoreSEP(ctx context.Context, noSep string) error {
	return s.sepRepo.Restore(ctx, noSep)
}

// ListSEPs retrieves SEPs with pagination and filters
func (s *BPJSService) ListSEPs(ctx context.Context, page, perPage int, search, noRawat, noKartu, tglSepFrom, tglSepTo, jnsPelayanan string) ([]model.SEP, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.sepRepo.List(ctx, page, perPage, search, noRawat, noKartu, tglSepFrom, tglSepTo, jnsPelayanan)
}

// GetSEPWithDetails retrieves a SEP with referral and PRB details
func (s *BPJSService) GetSEPWithDetails(ctx context.Context, noSep string) (*model.SEPWithDetails, error) {
	sep, err := s.sepRepo.GetWithDetails(ctx, noSep)
	if err != nil {
		return nil, ErrSEPNotFound
	}
	return sep, nil
}

// ============================================================================
// Referral Operations
// ============================================================================

// CreateReferral creates a new referral
func (s *BPJSService) CreateReferral(ctx context.Context, referral *model.Referral) error {
	// Verify that SEP exists
	exists, err := s.sepRepo.ExistsByNoSep(ctx, referral.NoSep)
	if err != nil {
		return fmt.Errorf("failed to check SEP existence: %w", err)
	}
	if !exists {
		return ErrSEPNotFound
	}

	// Set timestamps
	referral.CreatedAt = time.Now()
	referral.UpdatedAt = time.Now()

	// Create referral
	if err := s.referralRepo.Create(ctx, referral); err != nil {
		return fmt.Errorf("failed to create referral: %w", err)
	}

	return nil
}

// GetReferral retrieves a referral by referral number
func (s *BPJSService) GetReferral(ctx context.Context, noRujukan string) (*model.Referral, error) {
	referral, err := s.referralRepo.GetByNoRujukan(ctx, noRujukan)
	if err != nil {
		return nil, ErrReferralNotFound
	}
	return referral, nil
}

// GetReferralsBySEP retrieves all referrals for a SEP
func (s *BPJSService) GetReferralsBySEP(ctx context.Context, noSep string) ([]model.Referral, error) {
	return s.referralRepo.GetByNoSep(ctx, noSep)
}

// UpdateReferral updates referral information
func (s *BPJSService) UpdateReferral(ctx context.Context, referral *model.Referral) error {
	// Check if referral exists
	_, err := s.referralRepo.GetByNoRujukan(ctx, referral.NoRujukan)
	if err != nil {
		return ErrReferralNotFound
	}

	referral.UpdatedAt = time.Now()

	// Update referral
	if err := s.referralRepo.Update(ctx, referral); err != nil {
		return fmt.Errorf("failed to update referral: %w", err)
	}

	return nil
}

// DeleteReferral soft-deletes a referral
func (s *BPJSService) DeleteReferral(ctx context.Context, noRujukan string) error {
	// Check if referral exists
	_, err := s.referralRepo.GetByNoRujukan(ctx, noRujukan)
	if err != nil {
		return ErrReferralNotFound
	}

	return s.referralRepo.Delete(ctx, noRujukan)
}

// RestoreReferral restores a soft-deleted referral
func (s *BPJSService) RestoreReferral(ctx context.Context, noRujukan string) error {
	return s.referralRepo.Restore(ctx, noRujukan)
}

// ListReferrals retrieves referrals with pagination and filters
func (s *BPJSService) ListReferrals(ctx context.Context, page, perPage int, search, noSep, tglRujukanFrom, tglRujukanTo, jnsPelayanan, tipeRujukan string) ([]model.Referral, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.referralRepo.List(ctx, page, perPage, search, noSep, tglRujukanFrom, tglRujukanTo, jnsPelayanan, tipeRujukan)
}

// ============================================================================
// PRB Operations
// ============================================================================

// CreatePRB creates a new PRB
func (s *BPJSService) CreatePRB(ctx context.Context, prb *model.PRB) error {
	// Verify that SEP exists
	exists, err := s.sepRepo.ExistsByNoSep(ctx, prb.NoSep)
	if err != nil {
		return fmt.Errorf("failed to check SEP existence: %w", err)
	}
	if !exists {
		return ErrSEPNotFound
	}

	// Set timestamps
	prb.CreatedAt = time.Now()
	prb.UpdatedAt = time.Now()

	// Create PRB
	if err := s.prbRepo.Create(ctx, prb); err != nil {
		return fmt.Errorf("failed to create PRB: %w", err)
	}

	return nil
}

// GetPRB retrieves a PRB by SEP number
func (s *BPJSService) GetPRB(ctx context.Context, noSep string) (*model.PRB, error) {
	prb, err := s.prbRepo.GetByNoSep(ctx, noSep)
	if err != nil {
		return nil, ErrPRBNotFound
	}
	return prb, nil
}

// UpdatePRB updates PRB information
func (s *BPJSService) UpdatePRB(ctx context.Context, prb *model.PRB) error {
	// Check if PRB exists
	_, err := s.prbRepo.GetByNoSep(ctx, prb.NoSep)
	if err != nil {
		return ErrPRBNotFound
	}

	prb.UpdatedAt = time.Now()

	// Update PRB
	if err := s.prbRepo.Update(ctx, prb); err != nil {
		return fmt.Errorf("failed to update PRB: %w", err)
	}

	return nil
}

// DeletePRB soft-deletes a PRB
func (s *BPJSService) DeletePRB(ctx context.Context, noSep string) error {
	// Check if PRB exists
	_, err := s.prbRepo.GetByNoSep(ctx, noSep)
	if err != nil {
		return ErrPRBNotFound
	}

	return s.prbRepo.Delete(ctx, noSep)
}

// RestorePRB restores a soft-deleted PRB
func (s *BPJSService) RestorePRB(ctx context.Context, noSep string) error {
	return s.prbRepo.Restore(ctx, noSep)
}

// ListPRBs retrieves PRBs with pagination
func (s *BPJSService) ListPRBs(ctx context.Context, page, perPage int) ([]model.PRB, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.prbRepo.List(ctx, page, perPage)
}

// UpsertPRB creates or updates PRB (one PRB per SEP)
func (s *BPJSService) UpsertPRB(ctx context.Context, prb *model.PRB) error {
	// Verify that SEP exists
	exists, err := s.sepRepo.ExistsByNoSep(ctx, prb.NoSep)
	if err != nil {
		return fmt.Errorf("failed to check SEP existence: %w", err)
	}
	if !exists {
		return ErrSEPNotFound
	}

	// Check if PRB already exists for this SEP
	existingPRB, err := s.prbRepo.GetByNoSep(ctx, prb.NoSep)
	if err == nil && existingPRB != nil {
		// Update existing PRB
		prb.CreatedAt = existingPRB.CreatedAt
		prb.UpdatedAt = time.Now()
		return s.prbRepo.Update(ctx, prb)
	}

	// Create new PRB
	prb.CreatedAt = time.Now()
	prb.UpdatedAt = time.Now()
	return s.prbRepo.Create(ctx, prb)
}
