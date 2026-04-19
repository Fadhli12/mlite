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
	ErrExamBookingNotFound     = errors.New("exam booking not found")
	ErrInvalidBookingData      = errors.New("invalid booking data")
	ErrBookingAlreadyAccepted  = errors.New("booking already accepted")
	ErrBookingAlreadyRejected  = errors.New("booking already rejected")
	ErrBookingAlreadyProcessed = errors.New("booking already processed")
)

// BookingService provides business logic for booking operations
type BookingService struct {
	bookingRepo repository.BookingRepository
}

// NewBookingService creates a new BookingService instance
func NewBookingService(bookingRepo repository.BookingRepository) *BookingService {
	return &BookingService{
		bookingRepo: bookingRepo,
	}
}

// CreateExamBooking creates a new exam booking with auto-generated booking number
func (s *BookingService) CreateExamBooking(ctx context.Context, booking *model.ExamBooking) error {
	// If no booking number provided, generate one
	if booking.NoBooking == "" {
		noBooking, err := s.bookingRepo.GenerateNoBooking(ctx)
		if err != nil {
			return fmt.Errorf("failed to generate booking number: %w", err)
		}
		booking.NoBooking = noBooking
	}

	// Validate required fields
	if booking.Nama == "" {
		return errors.New("patient name is required")
	}
	if booking.NoTelp == "" {
		return errors.New("phone number is required")
	}
	if booking.KdPoli == "" {
		return errors.New("polyclinic code is required")
	}

	// Set default values
	if booking.Tanggal == "" {
		booking.Tanggal = time.Now().Format("2006-01-02")
	}
	if booking.Status == "" {
		booking.Status = "Belum Dibalas"
	}
	if booking.TanggalBooking.IsZero() {
		booking.TanggalBooking = time.Now()
	}

	// Set timestamps
	booking.CreatedAt = time.Now()
	booking.UpdatedAt = time.Now()

	// Create booking
	if err := s.bookingRepo.CreateExamBooking(ctx, booking); err != nil {
		return fmt.Errorf("failed to create exam booking: %w", err)
	}

	return nil
}

// GetExamBooking retrieves an exam booking by booking number
func (s *BookingService) GetExamBooking(ctx context.Context, noBooking string) (*model.ExamBooking, error) {
	booking, err := s.bookingRepo.GetExamBookingByNoBooking(ctx, noBooking)
	if err != nil {
		return nil, ErrExamBookingNotFound
	}
	return booking, nil
}

// UpdateExamBooking updates exam booking information
func (s *BookingService) UpdateExamBooking(ctx context.Context, booking *model.ExamBooking) error {
	// Check if booking exists
	existingBooking, err := s.bookingRepo.GetExamBookingByNoBooking(ctx, booking.NoBooking)
	if err != nil {
		return ErrExamBookingNotFound
	}

	// Only allow updates for pending bookings
	if existingBooking.Status != "Belum Dibalas" {
		return ErrBookingAlreadyProcessed
	}

	// Preserve fields that shouldn't be changed
	booking.CreatedAt = existingBooking.CreatedAt
	booking.TanggalBooking = existingBooking.TanggalBooking
	booking.UpdatedAt = time.Now()

	// Update booking
	if err := s.bookingRepo.UpdateExamBooking(ctx, booking); err != nil {
		return fmt.Errorf("failed to update exam booking: %w", err)
	}

	return nil
}

// DeleteExamBooking soft-deletes an exam booking
func (s *BookingService) DeleteExamBooking(ctx context.Context, noBooking string) error {
	// Check if booking exists
	_, err := s.bookingRepo.GetExamBookingByNoBooking(ctx, noBooking)
	if err != nil {
		return ErrExamBookingNotFound
	}

	return s.bookingRepo.DeleteExamBooking(ctx, noBooking)
}

// ListExamBookings retrieves exam bookings with pagination and filters
func (s *BookingService) ListExamBookings(ctx context.Context, page, perPage int, status, kdPoli string) ([]model.ExamBooking, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.bookingRepo.ListExamBookings(ctx, page, perPage, status, kdPoli)
}

// AcceptExamBooking accepts an exam booking and links it to a patient
func (s *BookingService) AcceptExamBooking(ctx context.Context, noBooking, noRkmMedis string) error {
	// Check if booking exists
	booking, err := s.bookingRepo.GetExamBookingByNoBooking(ctx, noBooking)
	if err != nil {
		return ErrExamBookingNotFound
	}

	// Check if already processed
	if booking.Status == "Diterima" {
		return ErrBookingAlreadyAccepted
	}
	if booking.Status == "Ditolak" {
		return ErrBookingAlreadyRejected
	}

	return s.bookingRepo.AcceptExamBooking(ctx, noBooking, noRkmMedis)
}

// RejectExamBooking rejects an exam booking
func (s *BookingService) RejectExamBooking(ctx context.Context, noBooking string) error {
	// Check if booking exists
	booking, err := s.bookingRepo.GetExamBookingByNoBooking(ctx, noBooking)
	if err != nil {
		return ErrExamBookingNotFound
	}

	// Check if already processed
	if booking.Status == "Diterima" {
		return ErrBookingAlreadyAccepted
	}
	if booking.Status == "Ditolak" {
		return ErrBookingAlreadyRejected
	}

	return s.bookingRepo.RejectExamBooking(ctx, noBooking)
}

// GenerateBookingNumber generates a new booking number
func (s *BookingService) GenerateBookingNumber(ctx context.Context) (string, error) {
	return s.bookingRepo.GenerateNoBooking(ctx)
}
