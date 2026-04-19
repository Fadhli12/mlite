// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// BillingHandler handles billing management requests
type BillingHandler struct {
	billingService *service.BillingService
}

// NewBillingHandler creates a new BillingHandler instance
func NewBillingHandler(billingService *service.BillingService) *BillingHandler {
	return &BillingHandler{
		billingService: billingService,
	}
}

// ========================================
// Request/Response Types
// ========================================

// CreateDebtRequest represents the create debt request body
type CreateDebtRequest struct {
	NoRawat       string  `json:"no_rawat" binding:"required"`
	NoRkmMedis    string  `json:"no_rkm_medis" binding:"required"`
	JumlahTagihan float64 `json:"jumlah_tagihan" binding:"required,gt=0"`
	TglDatang     string  `json:"tgl_datang"`
	TglPulang     string  `json:"tgl_pulang"`
	Catatan       string  `json:"catatan"`
	BillingPrefix string  `json:"billing_prefix"` // Optional: RJ for rawat jalan, RI for rawat inap
}

// CreatePaymentRequest represents the create payment request body
type CreatePaymentRequest struct {
	NoRawat       string  `json:"no_rawat" binding:"required"`
	Metode        string  `json:"metode" binding:"required"`
	JumlahBayar   float64 `json:"jumlah_bayar" binding:"required,gt=0"`
	Keterangan    string  `json:"keterangan"`
	PyNama        string  `json:"py_nama"`
	PyAlamat      string  `json:"py_alamat"`
	PyNoHP        string  `json:"py_no_hp"`
	Nip           string  `json:"nip"`
	PaymentPrefix string  `json:"payment_prefix"` // Optional: BY (default)
}

// DebtListQuery represents query parameters for listing debts
type DebtListQuery struct {
	Page       int    `form:"page,default=1"`
	PerPage    int    `form:"perPage,default=10"`
	TglAwal    string `form:"tgl_awal"`
	TglAkhir   string `form:"tgl_akhir"`
	Status     string `form:"status"`
	NoRkmMedis string `form:"no_rkm_medis"`
}

// PaymentListQuery represents query parameters for listing payments
type PaymentListQuery struct {
	Page     int    `form:"page,default=1"`
	PerPage  int    `form:"perPage,default=10"`
	TglAwal  string `form:"tgl_awal"`
	TglAkhir string `form:"tgl_akhir"`
	Metode   string `form:"metode"`
	NoRawat  string `form:"no_rawat"`
}

// UpdateDebtRequest represents the update debt request body
type UpdateDebtRequest struct {
	JumlahTagihan *float64 `json:"jumlah_tagihan"`
	TglDatang     *string  `json:"tgl_datang"`
	TglPulang     *string  `json:"tgl_pulang"`
	Catatan       *string  `json:"catatan"`
}

// UpdatePaymentRequest represents the update payment request body
type UpdatePaymentRequest struct {
	Keterangan *string `json:"keterangan"`
	PyNama     *string `json:"py_nama"`
	PyAlamat   *string `json:"py_alamat"`
	PyNoHP     *string `json:"py_no_hp"`
}

// DebtSummaryResponse represents the debt summary response
type DebtSummaryResponse struct {
	NoRawat       string  `json:"no_rawat"`
	NoRkmMedis    string  `json:"no_rkm_medis"`
	KdBilling     string  `json:"kd_billing"`
	JumlahTagihan float64 `json:"jumlah_tagihan"`
	JumlahBayar   float64 `json:"jumlah_bayar"`
	JumlahHutang  float64 `json:"jumlah_hutang"`
	Status        string  `json:"status"`
}

// ========================================
// Patient Debt Handlers
// ========================================

// ListDebts handles listing patient debts with pagination and filters
// @Summary List patient debts
// @Description List patient debts with pagination, search and filters
// @Tags billing
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param tgl_awal query string false "Start date (YYYY-MM-DD)"
// @Param tgl_akhir query string false "End date (YYYY-MM-DD)"
// @Param status query string false "Status filter (Belum, Sebagian, Lunas)"
// @Param no_rkm_medis query string false "Patient number filter"
// @Success 200 {object} util.PaginatedResponse{data=[]model.PatientDebt}
// @Router /api/v1/billing/debts [get]
func (h *BillingHandler) ListDebts(c *gin.Context) {
	var query DebtListQuery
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

	debts, total, err := h.billingService.GetPatientDebts(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.TglAwal,
		query.TglAkhir,
		query.Status,
		query.NoRkmMedis,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch patient debts", "FETCH_ERROR")
		return
	}

	util.Paginated(c, debts, query.Page, query.PerPage, int(total))
}

// CreateDebt handles creating a new patient debt record
// @Summary Create patient debt
// @Description Create a new patient debt record for a visit
// @Tags billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Param request body CreateDebtRequest true "Debt data"
// @Success 201 {object} util.Response{data=model.PatientDebt}
// @Failure 400 {object} util.Response
// @Failure 409 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/billing/debts/{noRawat} [post]
func (h *BillingHandler) CreateDebt(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	var req CreateDebtRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Use path parameter if body doesn't have it
	if req.NoRawat == "" {
		req.NoRawat = noRawat
	}

	// Default billing prefix
	billingPrefix := "RJ"
	if req.BillingPrefix != "" {
		billingPrefix = req.BillingPrefix
	}

	debt := &model.PatientDebt{
		NoRawat:       req.NoRawat,
		NoRkmMedis:    req.NoRkmMedis,
		JumlahTagihan: req.JumlahTagihan,
		TglDatang:     req.TglDatang,
		TglPulang:     req.TglPulang,
		Catatan:       req.Catatan,
	}

	if err := h.billingService.CreatePatientDebt(c.Request.Context(), debt, billingPrefix); err != nil {
		if err == service.ErrDebtAlreadyExists {
			util.Error(c, http.StatusConflict, "Debt record already exists for this visit", "DEBT_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create patient debt: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    debt,
		Message: "Patient debt created successfully",
	})
}

// GetDebt handles retrieving a patient debt by visit number
// @Summary Get patient debt
// @Description Get patient debt by visit number
// @Tags billing
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response{data=model.PatientDebt}
// @Failure 404 {object} util.Response
// @Router /api/v1/billing/debts/{noRawat} [get]
func (h *BillingHandler) GetDebt(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	debt, err := h.billingService.GetPatientDebt(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Patient debt not found", "DEBT_NOT_FOUND")
		return
	}

	util.Success(c, debt)
}

// UpdateDebt handles updating a patient debt record
// @Summary Update patient debt
// @Description Update patient debt by visit number
// @Tags billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Param request body UpdateDebtRequest true "Debt data"
// @Success 200 {object} util.Response{data=model.PatientDebt}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/billing/debts/{noRawat} [put]
func (h *BillingHandler) UpdateDebt(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	// Get existing debt
	debt, err := h.billingService.GetPatientDebt(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Patient debt not found", "DEBT_NOT_FOUND")
		return
	}

	var req UpdateDebtRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update fields if provided
	if req.JumlahTagihan != nil {
		debt.JumlahTagihan = *req.JumlahTagihan
	}
	if req.TglDatang != nil {
		debt.TglDatang = *req.TglDatang
	}
	if req.TglPulang != nil {
		debt.TglPulang = *req.TglPulang
	}
	if req.Catatan != nil {
		debt.Catatan = *req.Catatan
	}

	if err := h.billingService.UpdatePatientDebt(c.Request.Context(), debt); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update patient debt: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, debt)
}

// DeleteDebt handles deleting a patient debt record
// @Summary Delete patient debt
// @Description Soft delete patient debt by visit number
// @Tags billing
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/billing/debts/{noRawat} [delete]
func (h *BillingHandler) DeleteDebt(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	if err := h.billingService.DeletePatientDebt(c.Request.Context(), noRawat); err != nil {
		if err == service.ErrDebtNotFound {
			util.Error(c, http.StatusNotFound, "Patient debt not found", "DEBT_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete patient debt", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Patient debt deleted successfully",
	})
}

// ========================================
// Payment Handlers
// ========================================

// CreatePayment handles recording a new payment
// @Summary Record payment
// @Description Record a new payment for a patient visit
// @Tags billing
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreatePaymentRequest true "Payment data"
// @Success 201 {object} util.Response{data=model.Payment}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/billing/payments [post]
func (h *BillingHandler) CreatePayment(c *gin.Context) {
	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Default payment prefix
	paymentPrefix := "BY"
	if req.PaymentPrefix != "" {
		paymentPrefix = req.PaymentPrefix
	}

	payment := &model.Payment{
		NoRawat:     req.NoRawat,
		Metode:      req.Metode,
		JumlahBayar: req.JumlahBayar,
		Keterangan:  req.Keterangan,
		PyNama:      req.PyNama,
		PyAlamat:    req.PyAlamat,
		PyNoHP:      req.PyNoHP,
		Nip:         req.Nip,
	}

	if err := h.billingService.RecordPayment(c.Request.Context(), payment, paymentPrefix); err != nil {
		if err == service.ErrDebtNotFound {
			util.Error(c, http.StatusNotFound, "No debt record found for this visit", "DEBT_NOT_FOUND")
			return
		}
		if err == service.ErrInvalidPaymentMethod {
			util.Error(c, http.StatusBadRequest, "Invalid payment method. Valid methods: cash, debit, credit, transfer, qris", "INVALID_METHOD")
			return
		}
		if err == service.ErrPaymentExceedsDebt {
			util.Error(c, http.StatusBadRequest, "Payment amount exceeds outstanding debt", "PAYMENT_EXCEEDS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to record payment: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    payment,
		Message: "Payment recorded successfully",
	})
}

// ListPayments handles listing payments with pagination and filters
// @Summary List payments
// @Description List payments with pagination and filters
// @Tags billing
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param tgl_awal query string false "Start date (YYYY-MM-DD)"
// @Param tgl_akhir query string false "End date (YYYY-MM-DD)"
// @Param metode query string false "Payment method filter"
// @Param no_rawat query string false "Visit number filter"
// @Success 200 {object} util.PaginatedResponse{data=[]model.Payment}
// @Router /api/v1/billing/payments [get]
func (h *BillingHandler) ListPayments(c *gin.Context) {
	var query PaymentListQuery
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

	payments, total, err := h.billingService.GetPayments(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.TglAwal,
		query.TglAkhir,
		query.Metode,
		query.NoRawat,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch payments", "FETCH_ERROR")
		return
	}

	util.Paginated(c, payments, query.Page, query.PerPage, int(total))
}

// GetPaymentHistory handles retrieving payment history for a visit
// @Summary Get payment history
// @Description Get payment history for a visit
// @Tags billing
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response{data=[]model.Payment}
// @Failure 404 {object} util.Response
// @Router /api/v1/billing/payments/{noRawat} [get]
func (h *BillingHandler) GetPaymentHistory(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	payments, err := h.billingService.GetPaymentHistory(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch payment history", "FETCH_ERROR")
		return
	}

	// Calculate totals
	var totalPaid float64
	for _, p := range payments {
		totalPaid += p.JumlahBayar
	}

	util.Success(c, gin.H{
		"payments":    payments,
		"total_paid":  totalPaid,
		"total_count": len(payments),
	})
}

// GetPayment handles retrieving a single payment by payment number
// @Summary Get payment
// @Description Get payment by payment number
// @Tags billing
// @Produce json
// @Security BearerAuth
// @Param noBayar path string true "Payment Number"
// @Success 200 {object} util.Response{data=model.Payment}
// @Failure 404 {object} util.Response
// @Router /api/v1/billing/payments/detail/{noBayar} [get]
func (h *BillingHandler) GetPayment(c *gin.Context) {
	noBayar := c.Param("noBayar")
	if noBayar == "" {
		util.Error(c, http.StatusBadRequest, "Payment number is required", "INVALID_ID")
		return
	}

	payment, err := h.billingService.GetPayment(c.Request.Context(), noBayar)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Payment not found", "PAYMENT_NOT_FOUND")
		return
	}

	util.Success(c, payment)
}

// DeletePayment handles deleting a payment record
// @Summary Delete payment
// @Description Soft delete payment by payment number
// @Tags billing
// @Produce json
// @Security BearerAuth
// @Param noBayar path string true "Payment Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/billing/payments/{noBayar} [delete]
func (h *BillingHandler) DeletePayment(c *gin.Context) {
	noBayar := c.Param("noBayar")
	if noBayar == "" {
		util.Error(c, http.StatusBadRequest, "Payment number is required", "INVALID_ID")
		return
	}

	if err := h.billingService.DeletePayment(c.Request.Context(), noBayar); err != nil {
		if err == service.ErrPaymentNotFound {
			util.Error(c, http.StatusNotFound, "Payment not found", "PAYMENT_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete payment", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Payment deleted successfully",
	})
}

// ========================================
// Summary & Calculation Handlers
// ========================================

// GetOutstandingDebts handles listing outstanding debts
// @Summary List outstanding debts
// @Description List all debts with outstanding balance
// @Tags billing
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param no_rkm_medis query string false "Patient number filter"
// @Success 200 {object} util.PaginatedResponse{data=[]model.PatientDebt}
// @Router /api/v1/billing/outstanding [get]
func (h *BillingHandler) GetOutstandingDebts(c *gin.Context) {
	var query struct {
		Page       int    `form:"page,default=1"`
		PerPage    int    `form:"perPage,default=10"`
		NoRkmMedis string `form:"no_rkm_medis"`
	}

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

	debts, total, err := h.billingService.GetOutstandingDebts(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.NoRkmMedis,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch outstanding debts", "FETCH_ERROR")
		return
	}

	util.Paginated(c, debts, query.Page, query.PerPage, int(total))
}

// CalculateOutstanding handles calculating outstanding balance for a visit
// @Summary Calculate outstanding balance
// @Description Calculate outstanding balance for a visit
// @Tags billing
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/billing/outstanding/{noRawat} [get]
func (h *BillingHandler) CalculateOutstanding(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	outstanding, err := h.billingService.CalculateOutstanding(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Debt record not found for this visit", "DEBT_NOT_FOUND")
		return
	}

	util.Success(c, gin.H{
		"no_rawat":    noRawat,
		"outstanding": outstanding,
	})
}

// CalculatePatientTotalDebt handles calculating total debt for a patient
// @Summary Calculate patient total debt
// @Description Calculate total outstanding debt for a patient
// @Tags billing
// @Produce json
// @Security BearerAuth
// @Param noRkmMedis path string true "Patient Number"
// @Success 200 {object} util.Response
// @Router /api/v1/billing/patient-debt/{noRkmMedis} [get]
func (h *BillingHandler) CalculatePatientTotalDebt(c *gin.Context) {
	noRkmMedis := c.Param("noRkmMedis")
	if noRkmMedis == "" {
		util.Error(c, http.StatusBadRequest, "Patient number is required", "INVALID_ID")
		return
	}

	totalDebt, err := h.billingService.CalculatePatientTotalDebt(c.Request.Context(), noRkmMedis)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to calculate patient debt", "CALC_ERROR")
		return
	}

	util.Success(c, gin.H{
		"no_rkm_medis": noRkmMedis,
		"total_debt":   totalDebt,
	})
}
