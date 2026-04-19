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

// Ensure SQLiteBookingRepository implements BookingRepository interface
var _ BookingRepository = (*SQLiteBookingRepository)(nil)

// SQLiteBookingRepository implements BookingRepository for SQLite database
type SQLiteBookingRepository struct {
	db *gorm.DB
}

// NewSQLiteBookingRepository creates a new SQLite booking repository instance
func NewSQLiteBookingRepository(db *gorm.DB) *SQLiteBookingRepository {
	return &SQLiteBookingRepository{db: db}
}

// CreateExamBooking creates a new exam booking in the database
func (r *SQLiteBookingRepository) CreateExamBooking(ctx context.Context, booking *model.ExamBooking) error {
	if err := r.db.WithContext(ctx).Create(booking).Error; err != nil {
		return fmt.Errorf("failed to create exam booking: %w", err)
	}
	return nil
}

// GetExamBookingByNoBooking retrieves an exam booking by booking number from the database
func (r *SQLiteBookingRepository) GetExamBookingByNoBooking(ctx context.Context, noBooking string) (*model.ExamBooking, error) {
	var booking model.ExamBooking
	if err := r.db.WithContext(ctx).
		Preload("Poli").
		First(&booking, "no_booking = ?", noBooking).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("exam booking not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get exam booking: %w", err)
	}
	return &booking, nil
}

// UpdateExamBooking updates an existing exam booking in the database
func (r *SQLiteBookingRepository) UpdateExamBooking(ctx context.Context, booking *model.ExamBooking) error {
	if err := r.db.WithContext(ctx).Save(booking).Error; err != nil {
		return fmt.Errorf("failed to update exam booking: %w", err)
	}
	return nil
}

// DeleteExamBooking soft-deletes an exam booking from the database
func (r *SQLiteBookingRepository) DeleteExamBooking(ctx context.Context, noBooking string) error {
	if err := r.db.WithContext(ctx).Where("no_booking = ?", noBooking).Delete(&model.ExamBooking{}).Error; err != nil {
		return fmt.Errorf("failed to delete exam booking: %w", err)
	}
	return nil
}

// ListExamBookings retrieves exam bookings with pagination and filters
func (r *SQLiteBookingRepository) ListExamBookings(ctx context.Context, page, perPage int, status, kdPoli string) ([]model.ExamBooking, int64, error) {
	var bookings []model.ExamBooking
	var total int64

	query := r.db.WithContext(ctx).Model(&model.ExamBooking{}).Preload("Poli")

	// Apply status filter
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Apply polyclinic filter
	if kdPoli != "" {
		query = query.Where("kd_poli = ?", kdPoli)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count exam bookings: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("tanggal_booking DESC").Find(&bookings).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list exam bookings: %w", err)
	}

	return bookings, total, nil
}

// AcceptExamBooking marks an exam booking as accepted
func (r *SQLiteBookingRepository) AcceptExamBooking(ctx context.Context, noBooking, noRkmMedis string) error {
	// Start a transaction
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Update booking status
	if err := tx.Model(&model.ExamBooking{}).Where("no_booking = ?", noBooking).Update("status", "Diterima").Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to update booking status: %w", err)
	}

	// Create accepted record
	accepted := &model.ExamBookingDiterima{
		NoBooking:  noBooking,
		NoRkmMedis: noRkmMedis,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := tx.Create(accepted).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to create accepted record: %w", err)
	}

	return tx.Commit().Error
}

// RejectExamBooking marks an exam booking as rejected
func (r *SQLiteBookingRepository) RejectExamBooking(ctx context.Context, noBooking string) error {
	if err := r.db.WithContext(ctx).Model(&model.ExamBooking{}).Where("no_booking = ?", noBooking).Update("status", "Ditolak").Error; err != nil {
		return fmt.Errorf("failed to reject exam booking: %w", err)
	}
	return nil
}

// GenerateNoBooking generates a new booking number
func (r *SQLiteBookingRepository) GenerateNoBooking(ctx context.Context) (string, error) {
	// Format: BKYYYYMMDDXXXX where XXXX is sequence
	today := time.Now()
	prefix := "BK" + today.Format("20060102")

	var count int64
	if err := r.db.WithContext(ctx).Model(&model.ExamBooking{}).
		Where("no_booking LIKE ?", prefix+"%").
		Count(&count).Error; err != nil {
		return prefix + "0001", nil
	}

	// Increment sequence
	seq := count + 1
	return fmt.Sprintf("%s%04d", prefix, seq), nil
}
