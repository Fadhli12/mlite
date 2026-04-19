// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// SEPRepository defines the interface for SEP data operations
type SEPRepository interface {
	// Create creates a new SEP
	Create(ctx context.Context, sep *model.SEP) error

	// GetByNoSep retrieves a SEP by SEP number
	GetByNoSep(ctx context.Context, noSep string) (*model.SEP, error)

	// GetByNoRawat retrieves a SEP by visit number
	GetByNoRawat(ctx context.Context, noRawat string) (*model.SEP, error)

	// Update updates an existing SEP
	Update(ctx context.Context, sep *model.SEP) error

	// Delete soft-deletes a SEP
	Delete(ctx context.Context, noSep string) error

	// Restore restores a soft-deleted SEP
	Restore(ctx context.Context, noSep string) error

	// HardDelete permanently deletes a SEP
	HardDelete(ctx context.Context, noSep string) error

	// List retrieves SEPs with pagination, search, and filters
	List(ctx context.Context, page, perPage int, search, noRawat, noKartu, tglSepFrom, tglSepTo, jnsPelayanan string) ([]model.SEP, int64, error)

	// ExistsByNoSep checks if a SEP exists by SEP number
	ExistsByNoSep(ctx context.Context, noSep string) (bool, error)

	// Count counts all SEPs matching optional search criteria
	Count(ctx context.Context, search string) (int64, error)

	// GetWithDetails retrieves a SEP with referral and PRB details
	GetWithDetails(ctx context.Context, noSep string) (*model.SEPWithDetails, error)
}

// ReferralRepository defines the interface for Referral data operations
type ReferralRepository interface {
	// Create creates a new referral
	Create(ctx context.Context, referral *model.Referral) error

	// GetByNoRujukan retrieves a referral by referral number
	GetByNoRujukan(ctx context.Context, noRujukan string) (*model.Referral, error)

	// GetByNoSep retrieves all referrals for a SEP
	GetByNoSep(ctx context.Context, noSep string) ([]model.Referral, error)

	// Update updates an existing referral
	Update(ctx context.Context, referral *model.Referral) error

	// Delete soft-deletes a referral
	Delete(ctx context.Context, noRujukan string) error

	// Restore restores a soft-deleted referral
	Restore(ctx context.Context, noRujukan string) error

	// HardDelete permanently deletes a referral
	HardDelete(ctx context.Context, noRujukan string) error

	// List retrieves referrals with pagination, search, and filters
	List(ctx context.Context, page, perPage int, search, noSep, tglRujukanFrom, tglRujukanTo, jnsPelayanan, tipeRujukan string) ([]model.Referral, int64, error)

	// ExistsByNoRujukan checks if a referral exists by referral number
	ExistsByNoRujukan(ctx context.Context, noRujukan string) (bool, error)

	// Count counts all referrals matching optional search criteria
	Count(ctx context.Context, search string) (int64, error)
}

// PRBRepository defines the interface for PRB data operations
type PRBRepository interface {
	// Create creates a new PRB
	Create(ctx context.Context, prb *model.PRB) error

	// GetByNoSep retrieves a PRB by SEP number
	GetByNoSep(ctx context.Context, noSep string) (*model.PRB, error)

	// Update updates an existing PRB
	Update(ctx context.Context, prb *model.PRB) error

	// Delete soft-deletes a PRB
	Delete(ctx context.Context, noSep string) error

	// Restore restores a soft-deleted PRB
	Restore(ctx context.Context, noSep string) error

	// HardDelete permanently deletes a PRB
	HardDelete(ctx context.Context, noSep string) error

	// List retrieves PRBs with pagination
	List(ctx context.Context, page, perPage int) ([]model.PRB, int64, error)

	// ExistsByNoSep checks if a PRB exists by SEP number
	ExistsByNoSep(ctx context.Context, noSep string) (bool, error)

	// Count counts all PRBs
	Count(ctx context.Context) (int64, error)
}
