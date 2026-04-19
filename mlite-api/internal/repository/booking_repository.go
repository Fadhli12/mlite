// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// BookingRepository defines the interface for booking data operations
type BookingRepository interface {
	// CreateExamBooking creates a new exam booking
	CreateExamBooking(ctx context.Context, booking *model.ExamBooking) error

	// GetExamBookingByNoBooking retrieves an exam booking by booking number
	GetExamBookingByNoBooking(ctx context.Context, noBooking string) (*model.ExamBooking, error)

	// UpdateExamBooking updates an existing exam booking
	UpdateExamBooking(ctx context.Context, booking *model.ExamBooking) error

	// DeleteExamBooking soft-deletes an exam booking
	DeleteExamBooking(ctx context.Context, noBooking string) error

	// ListExamBookings retrieves exam bookings with pagination and filters
	ListExamBookings(ctx context.Context, page, perPage int, status, kdPoli string) ([]model.ExamBooking, int64, error)

	// AcceptExamBooking marks an exam booking as accepted
	AcceptExamBooking(ctx context.Context, noBooking, noRkmMedis string) error

	// RejectExamBooking marks an exam booking as rejected
	RejectExamBooking(ctx context.Context, noBooking string) error

	// GenerateNoBooking generates a new booking number
	GenerateNoBooking(ctx context.Context) (string, error)
}
