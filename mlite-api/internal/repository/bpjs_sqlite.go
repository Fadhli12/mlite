// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure SQLiteSEPRepository implements SEPRepository interface
var _ SEPRepository = (*SQLiteSEPRepository)(nil)
var _ ReferralRepository = (*SQLiteReferralRepository)(nil)
var _ PRBRepository = (*SQLitePRBRepository)(nil)

// ============================================================================
// SEP Repository Implementation
// ============================================================================

// SQLiteSEPRepository implements SEPRepository for SQLite database
type SQLiteSEPRepository struct {
	db *gorm.DB
}

// NewSQLiteSEPRepository creates a new SQLite SEP repository instance
func NewSQLiteSEPRepository(db *gorm.DB) *SQLiteSEPRepository {
	return &SQLiteSEPRepository{db: db}
}

// Create creates a new SEP in the database
func (r *SQLiteSEPRepository) Create(ctx context.Context, sep *model.SEP) error {
	if err := r.db.WithContext(ctx).Create(sep).Error; err != nil {
		return fmt.Errorf("failed to create SEP: %w", err)
	}
	return nil
}

// GetByNoSep retrieves a SEP by SEP number from the database
func (r *SQLiteSEPRepository) GetByNoSep(ctx context.Context, noSep string) (*model.SEP, error) {
	var sep model.SEP
	if err := r.db.WithContext(ctx).Preload("Referrals").Preload("PRB").First(&sep, "no_sep = ?", noSep).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("SEP not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get SEP: %w", err)
	}
	return &sep, nil
}

// GetByNoRawat retrieves a SEP by visit number from the database
func (r *SQLiteSEPRepository) GetByNoRawat(ctx context.Context, noRawat string) (*model.SEP, error) {
	var sep model.SEP
	if err := r.db.WithContext(ctx).Preload("Referrals").Preload("PRB").First(&sep, "no_rawat = ?", noRawat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("SEP not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get SEP: %w", err)
	}
	return &sep, nil
}

// Update updates an existing SEP in the database
func (r *SQLiteSEPRepository) Update(ctx context.Context, sep *model.SEP) error {
	if err := r.db.WithContext(ctx).Save(sep).Error; err != nil {
		return fmt.Errorf("failed to update SEP: %w", err)
	}
	return nil
}

// Delete soft-deletes a SEP from the database
func (r *SQLiteSEPRepository) Delete(ctx context.Context, noSep string) error {
	if err := r.db.WithContext(ctx).Where("no_sep = ?", noSep).Delete(&model.SEP{}).Error; err != nil {
		return fmt.Errorf("failed to delete SEP: %w", err)
	}
	return nil
}

// Restore restores a soft-deleted SEP
func (r *SQLiteSEPRepository) Restore(ctx context.Context, noSep string) error {
	if err := r.db.WithContext(ctx).Model(&model.SEP{}).Unscoped().Where("no_sep = ?", noSep).Update("deleted_at", nil).Error; err != nil {
		return fmt.Errorf("failed to restore SEP: %w", err)
	}
	return nil
}

// HardDelete permanently deletes a SEP from the database
func (r *SQLiteSEPRepository) HardDelete(ctx context.Context, noSep string) error {
	if err := r.db.WithContext(ctx).Unscoped().Where("no_sep = ?", noSep).Delete(&model.SEP{}).Error; err != nil {
		return fmt.Errorf("failed to hard delete SEP: %w", err)
	}
	return nil
}

// List retrieves SEPs with pagination, search, and filters
func (r *SQLiteSEPRepository) List(ctx context.Context, page, perPage int, search, noRawat, noKartu, tglSepFrom, tglSepTo, jnsPelayanan string) ([]model.SEP, int64, error) {
	var seps []model.SEP
	var total int64

	query := r.db.WithContext(ctx).Model(&model.SEP{})

	// Apply search filter
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("no_sep LIKE ? OR nama_pasien LIKE ? OR no_kartu LIKE ? OR nomr LIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern)
	}

	// Apply visit number filter
	if noRawat != "" {
		query = query.Where("no_rawat = ?", noRawat)
	}

	// Apply card number filter
	if noKartu != "" {
		query = query.Where("no_kartu = ?", noKartu)
	}

	// Apply date range filter
	if tglSepFrom != "" {
		query = query.Where("tglsep >= ?", tglSepFrom)
	}
	if tglSepTo != "" {
		query = query.Where("tglsep <= ?", tglSepTo)
	}

	// Apply service type filter
	if jnsPelayanan != "" {
		query = query.Where("jnspelayanan = ?", jnsPelayanan)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count SEPs: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("no_sep ASC").Find(&seps).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list SEPs: %w", err)
	}

	return seps, total, nil
}

// ExistsByNoSep checks if a SEP exists by SEP number
func (r *SQLiteSEPRepository) ExistsByNoSep(ctx context.Context, noSep string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.SEP{}).Where("no_sep = ?", noSep).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check SEP existence: %w", err)
	}
	return count > 0, nil
}

// Count counts all SEPs matching optional search criteria
func (r *SQLiteSEPRepository) Count(ctx context.Context, search string) (int64, error) {
	var total int64

	query := r.db.WithContext(ctx).Model(&model.SEP{})

	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("no_sep LIKE ? OR nama_pasien LIKE ? OR no_kartu LIKE ?",
			searchPattern, searchPattern, searchPattern)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count SEPs: %w", err)
	}

	return total, nil
}

// GetWithDetails retrieves a SEP with referral and PRB details
func (r *SQLiteSEPRepository) GetWithDetails(ctx context.Context, noSep string) (*model.SEPWithDetails, error) {
	var sep model.SEP
	if err := r.db.WithContext(ctx).Preload("Referrals").Preload("PRB").First(&sep, "no_sep = ?", noSep).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("SEP not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get SEP: %w", err)
	}

	result := &model.SEPWithDetails{
		SEP: sep,
	}

	if sep.Referrals != nil {
		result.Referrals = sep.Referrals
	}

	if sep.PRB != nil {
		result.PRB = sep.PRB
	}

	return result, nil
}

// ============================================================================
// Referral Repository Implementation
// ============================================================================

// SQLiteReferralRepository implements ReferralRepository for SQLite database
type SQLiteReferralRepository struct {
	db *gorm.DB
}

// NewSQLiteReferralRepository creates a new SQLite Referral repository instance
func NewSQLiteReferralRepository(db *gorm.DB) *SQLiteReferralRepository {
	return &SQLiteReferralRepository{db: db}
}

// Create creates a new referral in the database
func (r *SQLiteReferralRepository) Create(ctx context.Context, referral *model.Referral) error {
	if err := r.db.WithContext(ctx).Create(referral).Error; err != nil {
		return fmt.Errorf("failed to create referral: %w", err)
	}
	return nil
}

// GetByNoRujukan retrieves a referral by referral number from the database
func (r *SQLiteReferralRepository) GetByNoRujukan(ctx context.Context, noRujukan string) (*model.Referral, error) {
	var referral model.Referral
	if err := r.db.WithContext(ctx).Preload("SEP").First(&referral, "no_rujukan = ?", noRujukan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("referral not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get referral: %w", err)
	}
	return &referral, nil
}

// GetByNoSep retrieves all referrals for a SEP from the database
func (r *SQLiteReferralRepository) GetByNoSep(ctx context.Context, noSep string) ([]model.Referral, error) {
	var referrals []model.Referral
	if err := r.db.WithContext(ctx).Where("no_sep = ?", noSep).Order("created_at DESC").Find(&referrals).Error; err != nil {
		return nil, fmt.Errorf("failed to get referrals: %w", err)
	}
	return referrals, nil
}

// Update updates an existing referral in the database
func (r *SQLiteReferralRepository) Update(ctx context.Context, referral *model.Referral) error {
	if err := r.db.WithContext(ctx).Save(referral).Error; err != nil {
		return fmt.Errorf("failed to update referral: %w", err)
	}
	return nil
}

// Delete soft-deletes a referral from the database
func (r *SQLiteReferralRepository) Delete(ctx context.Context, noRujukan string) error {
	if err := r.db.WithContext(ctx).Where("no_rujukan = ?", noRujukan).Delete(&model.Referral{}).Error; err != nil {
		return fmt.Errorf("failed to delete referral: %w", err)
	}
	return nil
}

// Restore restores a soft-deleted referral
func (r *SQLiteReferralRepository) Restore(ctx context.Context, noRujukan string) error {
	if err := r.db.WithContext(ctx).Model(&model.Referral{}).Unscoped().Where("no_rujukan = ?", noRujukan).Update("deleted_at", nil).Error; err != nil {
		return fmt.Errorf("failed to restore referral: %w", err)
	}
	return nil
}

// HardDelete permanently deletes a referral from the database
func (r *SQLiteReferralRepository) HardDelete(ctx context.Context, noRujukan string) error {
	if err := r.db.WithContext(ctx).Unscoped().Where("no_rujukan = ?", noRujukan).Delete(&model.Referral{}).Error; err != nil {
		return fmt.Errorf("failed to hard delete referral: %w", err)
	}
	return nil
}

// List retrieves referrals with pagination, search, and filters
func (r *SQLiteReferralRepository) List(ctx context.Context, page, perPage int, search, noSep, tglRujukanFrom, tglRujukanTo, jnsPelayanan, tipeRujukan string) ([]model.Referral, int64, error) {
	var referrals []model.Referral
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Referral{})

	// Apply search filter
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("no_rujukan LIKE ? OR nm_ppkDirujuk LIKE ? OR nama_diagRujukan LIKE ?",
			searchPattern, searchPattern, searchPattern)
	}

	// Apply SEP filter
	if noSep != "" {
		query = query.Where("no_sep = ?", noSep)
	}

	// Apply date range filter
	if tglRujukanFrom != "" {
		query = query.Where("tglRujukan >= ?", tglRujukanFrom)
	}
	if tglRujukanTo != "" {
		query = query.Where("tglRujukan <= ?", tglRujukanTo)
	}

	// Apply service type filter
	if jnsPelayanan != "" {
		query = query.Where("jnsPelayanan = ?", jnsPelayanan)
	}

	// Apply referral type filter
	if tipeRujukan != "" {
		query = query.Where("tipeRujukan = ?", tipeRujukan)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count referrals: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("no_rujukan ASC").Find(&referrals).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list referrals: %w", err)
	}

	return referrals, total, nil
}

// ExistsByNoRujukan checks if a referral exists by referral number
func (r *SQLiteReferralRepository) ExistsByNoRujukan(ctx context.Context, noRujukan string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Referral{}).Where("no_rujukan = ?", noRujukan).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check referral existence: %w", err)
	}
	return count > 0, nil
}

// Count counts all referrals matching optional search criteria
func (r *SQLiteReferralRepository) Count(ctx context.Context, search string) (int64, error) {
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Referral{})

	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("no_rujukan LIKE ? OR nm_ppkDirujuk LIKE ?",
			searchPattern, searchPattern)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count referrals: %w", err)
	}

	return total, nil
}

// ============================================================================
// PRB Repository Implementation
// ============================================================================

// SQLitePRBRepository implements PRBRepository for SQLite database
type SQLitePRBRepository struct {
	db *gorm.DB
}

// NewSQLitePRBRepository creates a new SQLite PRB repository instance
func NewSQLitePRBRepository(db *gorm.DB) *SQLitePRBRepository {
	return &SQLitePRBRepository{db: db}
}

// Create creates a new PRB in the database
func (r *SQLitePRBRepository) Create(ctx context.Context, prb *model.PRB) error {
	if err := r.db.WithContext(ctx).Create(prb).Error; err != nil {
		return fmt.Errorf("failed to create PRB: %w", err)
	}
	return nil
}

// GetByNoSep retrieves a PRB by SEP number from the database
func (r *SQLitePRBRepository) GetByNoSep(ctx context.Context, noSep string) (*model.PRB, error) {
	var prb model.PRB
	if err := r.db.WithContext(ctx).Preload("SEP").First(&prb, "no_sep = ?", noSep).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("PRB not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get PRB: %w", err)
	}
	return &prb, nil
}

// Update updates an existing PRB in the database
func (r *SQLitePRBRepository) Update(ctx context.Context, prb *model.PRB) error {
	if err := r.db.WithContext(ctx).Save(prb).Error; err != nil {
		return fmt.Errorf("failed to update PRB: %w", err)
	}
	return nil
}

// Delete soft-deletes a PRB from the database
func (r *SQLitePRBRepository) Delete(ctx context.Context, noSep string) error {
	if err := r.db.WithContext(ctx).Where("no_sep = ?", noSep).Delete(&model.PRB{}).Error; err != nil {
		return fmt.Errorf("failed to delete PRB: %w", err)
	}
	return nil
}

// Restore restores a soft-deleted PRB
func (r *SQLitePRBRepository) Restore(ctx context.Context, noSep string) error {
	if err := r.db.WithContext(ctx).Model(&model.PRB{}).Unscoped().Where("no_sep = ?", noSep).Update("deleted_at", nil).Error; err != nil {
		return fmt.Errorf("failed to restore PRB: %w", err)
	}
	return nil
}

// HardDelete permanently deletes a PRB from the database
func (r *SQLitePRBRepository) HardDelete(ctx context.Context, noSep string) error {
	if err := r.db.WithContext(ctx).Unscoped().Where("no_sep = ?", noSep).Delete(&model.PRB{}).Error; err != nil {
		return fmt.Errorf("failed to hard delete PRB: %w", err)
	}
	return nil
}

// List retrieves PRBs with pagination from the database
func (r *SQLitePRBRepository) List(ctx context.Context, page, perPage int) ([]model.PRB, int64, error) {
	var prbs []model.PRB
	var total int64

	query := r.db.WithContext(ctx).Model(&model.PRB{}).Preload("SEP")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count PRBs: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("no_sep ASC").Find(&prbs).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list PRBs: %w", err)
	}

	return prbs, total, nil
}

// ExistsByNoSep checks if a PRB exists by SEP number
func (r *SQLitePRBRepository) ExistsByNoSep(ctx context.Context, noSep string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.PRB{}).Where("no_sep = ?", noSep).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check PRB existence: %w", err)
	}
	return count > 0, nil
}

// Count counts all PRBs
func (r *SQLitePRBRepository) Count(ctx context.Context) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&model.PRB{}).Count(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count PRBs: %w", err)
	}
	return total, nil
}
