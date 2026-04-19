// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// BookingHandler handles booking management requests
type BookingHandler struct {
	bookingService *service.BookingService
}

// NewBookingHandler creates a new BookingHandler instance
func NewBookingHandler(bookingService *service.BookingService) *BookingHandler {
	return &BookingHandler{
		bookingService: bookingService,
	}
}

// CreateExamBookingRequest represents the create exam booking request body
type CreateExamBookingRequest struct {
	NoBooking     string `json:"no_booking"` // Booking number (auto-generated if empty)
	Tanggal       string `json:"tanggal"`    // Format: YYYY-MM-DD
	Nama          string `json:"nama" binding:"required"`
	Alamat        string `json:"alamat"`
	NoTelp        string `json:"no_telp" binding:"required"`
	Email         string `json:"email"`
	KdPoli        string `json:"kd_poli" binding:"required"`
	TambahanPesan string `json:"tambahan_pesan"`
}

// UpdateExamBookingRequest represents the update exam booking request body
type UpdateExamBookingRequest struct {
	Nama          *string `json:"nama"`
	Alamat        *string `json:"alamat"`
	NoTelp        *string `json:"no_telp"`
	Email         *string `json:"email"`
	KdPoli        *string `json:"kd_poli"`
	TambahanPesan *string `json:"tambahan_pesan"`
}

// AcceptExamBookingRequest represents the accept exam booking request body
type AcceptExamBookingRequest struct {
	NoRkmMedis string `json:"no_rkm_medis" binding:"required"`
}

// ExamBookingListQuery represents query parameters for listing exam bookings
type ExamBookingListQuery struct {
	Page    int    `form:"page,default=1"`
	PerPage int    `form:"perPage,default=10"`
	Status  string `form:"status"`  // Filter by status: Diterima, Ditolak, Belum Dibalas
	KdPoli  string `form:"kd_poli"` // Filter by polyclinic code
}

// CreateExamBooking handles creating a new exam booking
// @Summary Create exam booking
// @Description Create a new patient exam booking
// @Tags bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateExamBookingRequest true "Exam booking data"
// @Success 201 {object} util.Response{data=model.ExamBooking}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/bookings/exams [post]
func (h *BookingHandler) CreateExamBooking(c *gin.Context) {
	var req CreateExamBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	booking := &model.ExamBooking{
		NoBooking:     req.NoBooking,
		Tanggal:       req.Tanggal,
		Nama:          req.Nama,
		Alamat:        req.Alamat,
		NoTelp:        req.NoTelp,
		Email:         req.Email,
		KdPoli:        req.KdPoli,
		TambahanPesan: req.TambahanPesan,
	}

	if err := h.bookingService.CreateExamBooking(c.Request.Context(), booking); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to create exam booking: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    booking,
		Message: "Exam booking created successfully",
	})
}

// GetExamBooking handles retrieving an exam booking by booking number
// @Summary Get exam booking
// @Description Get exam booking by booking number
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Param noBooking path string true "Booking Number"
// @Success 200 {object} util.Response{data=model.ExamBooking}
// @Failure 404 {object} util.Response
// @Router /api/v1/bookings/exams/{noBooking} [get]
func (h *BookingHandler) GetExamBooking(c *gin.Context) {
	noBooking := c.Param("noBooking")
	if noBooking == "" {
		util.Error(c, http.StatusBadRequest, "Booking number is required", "INVALID_ID")
		return
	}

	booking, err := h.bookingService.GetExamBooking(c.Request.Context(), noBooking)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Exam booking not found", "BOOKING_NOT_FOUND")
		return
	}

	util.Success(c, booking)
}

// ListExamBookings handles listing exam bookings with pagination and filters
// @Summary List exam bookings
// @Description List exam bookings with pagination, search and filters
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param status query string false "Filter by status (Diterima, Ditolak, Belum Dibalas)"
// @Param kd_poli query string false "Filter by polyclinic code"
// @Success 200 {object} util.PaginatedResponse{data=[]model.ExamBooking}
// @Router /api/v1/bookings/exams [get]
func (h *BookingHandler) ListExamBookings(c *gin.Context) {
	var query ExamBookingListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid query parameters", "INVALID_QUERY")
		return
	}

	// Set defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 || query.PerPage > 100 {
		query.PerPage = 10
	}

	bookings, total, err := h.bookingService.ListExamBookings(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.Status,
		query.KdPoli,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch exam bookings", "FETCH_ERROR")
		return
	}

	util.Paginated(c, bookings, query.Page, query.PerPage, int(total))
}

// UpdateExamBooking handles updating an exam booking
// @Summary Update exam booking
// @Description Update exam booking by booking number
// @Tags bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noBooking path string true "Booking Number"
// @Param request body UpdateExamBookingRequest true "Exam booking data"
// @Success 200 {object} util.Response{data=model.ExamBooking}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/bookings/exams/{noBooking} [put]
func (h *BookingHandler) UpdateExamBooking(c *gin.Context) {
	noBooking := c.Param("noBooking")
	if noBooking == "" {
		util.Error(c, http.StatusBadRequest, "Booking number is required", "INVALID_ID")
		return
	}

	// Get existing booking
	booking, err := h.bookingService.GetExamBooking(c.Request.Context(), noBooking)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Exam booking not found", "BOOKING_NOT_FOUND")
		return
	}

	var req UpdateExamBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update fields if provided
	if req.Nama != nil {
		booking.Nama = *req.Nama
	}
	if req.Alamat != nil {
		booking.Alamat = *req.Alamat
	}
	if req.NoTelp != nil {
		booking.NoTelp = *req.NoTelp
	}
	if req.Email != nil {
		booking.Email = *req.Email
	}
	if req.KdPoli != nil {
		booking.KdPoli = *req.KdPoli
	}
	if req.TambahanPesan != nil {
		booking.TambahanPesan = *req.TambahanPesan
	}

	if err := h.bookingService.UpdateExamBooking(c.Request.Context(), booking); err != nil {
		if err == service.ErrBookingAlreadyProcessed {
			util.Error(c, http.StatusBadRequest, "Cannot update booking that has already been processed", "BOOKING_PROCESSED")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to update exam booking: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, booking)
}

// DeleteExamBooking handles deleting an exam booking (soft delete)
// @Summary Delete exam booking
// @Description Soft delete exam booking by booking number
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Param noBooking path string true "Booking Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/bookings/exams/{noBooking} [delete]
func (h *BookingHandler) DeleteExamBooking(c *gin.Context) {
	noBooking := c.Param("noBooking")
	if noBooking == "" {
		util.Error(c, http.StatusBadRequest, "Booking number is required", "INVALID_ID")
		return
	}

	if err := h.bookingService.DeleteExamBooking(c.Request.Context(), noBooking); err != nil {
		if err == service.ErrExamBookingNotFound {
			util.Error(c, http.StatusNotFound, "Exam booking not found", "BOOKING_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete exam booking", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Exam booking deleted successfully",
	})
}

// AcceptExamBooking handles accepting an exam booking
// @Summary Accept exam booking
// @Description Accept an exam booking and link it to a patient
// @Tags bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noBooking path string true "Booking Number"
// @Param request body AcceptExamBookingRequest true "Patient medical record number"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/bookings/exams/{noBooking}/accept [post]
func (h *BookingHandler) AcceptExamBooking(c *gin.Context) {
	noBooking := c.Param("noBooking")
	if noBooking == "" {
		util.Error(c, http.StatusBadRequest, "Booking number is required", "INVALID_ID")
		return
	}

	var req AcceptExamBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	if err := h.bookingService.AcceptExamBooking(c.Request.Context(), noBooking, req.NoRkmMedis); err != nil {
		if err == service.ErrExamBookingNotFound {
			util.Error(c, http.StatusNotFound, "Exam booking not found", "BOOKING_NOT_FOUND")
			return
		}
		if err == service.ErrBookingAlreadyAccepted {
			util.Error(c, http.StatusBadRequest, "Booking already accepted", "BOOKING_ACCEPTED")
			return
		}
		if err == service.ErrBookingAlreadyRejected {
			util.Error(c, http.StatusBadRequest, "Booking already rejected", "BOOKING_REJECTED")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to accept exam booking: "+err.Error(), "ACCEPT_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Exam booking accepted successfully",
	})
}

// RejectExamBooking handles rejecting an exam booking
// @Summary Reject exam booking
// @Description Reject an exam booking
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Param noBooking path string true "Booking Number"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/bookings/exams/{noBooking}/reject [post]
func (h *BookingHandler) RejectExamBooking(c *gin.Context) {
	noBooking := c.Param("noBooking")
	if noBooking == "" {
		util.Error(c, http.StatusBadRequest, "Booking number is required", "INVALID_ID")
		return
	}

	if err := h.bookingService.RejectExamBooking(c.Request.Context(), noBooking); err != nil {
		if err == service.ErrExamBookingNotFound {
			util.Error(c, http.StatusNotFound, "Exam booking not found", "BOOKING_NOT_FOUND")
			return
		}
		if err == service.ErrBookingAlreadyAccepted {
			util.Error(c, http.StatusBadRequest, "Booking already accepted", "BOOKING_ACCEPTED")
			return
		}
		if err == service.ErrBookingAlreadyRejected {
			util.Error(c, http.StatusBadRequest, "Booking already rejected", "BOOKING_REJECTED")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to reject exam booking", "REJECT_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Exam booking rejected successfully",
	})
}

// GenerateBookingNumber handles generating a new booking number
// @Summary Generate booking number
// @Description Generate a new exam booking number
// @Tags bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Router /api/v1/bookings/exams/generate-number [post]
func (h *BookingHandler) GenerateBookingNumber(c *gin.Context) {
	noBooking, err := h.bookingService.GenerateBookingNumber(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to generate booking number", "GENERATE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"no_booking": noBooking,
	})
}
