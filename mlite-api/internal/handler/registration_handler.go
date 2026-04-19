// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// RegistrationHandler handles registration management requests
type RegistrationHandler struct {
	registrationService *service.RegistrationService
}

// NewRegistrationHandler creates a new RegistrationHandler instance
func NewRegistrationHandler(registrationService *service.RegistrationService) *RegistrationHandler {
	return &RegistrationHandler{
		registrationService: registrationService,
	}
}

// CreateRegistrationRequest represents the create registration request body
type CreateRegistrationRequest struct {
	NoReg         string  `json:"no_reg"`         // Registration number (optional)
	NoRawat       string  `json:"no_rawat"`       // Visit number (auto-generated if empty)
	TglRegistrasi string  `json:"tgl_registrasi"` // Format: YYYY-MM-DD
	JamReg        string  `json:"jam_reg"`        // Format: HH:MM:SS
	KdDokter      string  `json:"kd_dokter" binding:"required"`
	NoRkmMedis    string  `json:"no_rkm_medis" binding:"required"`
	KdPoli        string  `json:"kd_poli" binding:"required"`
	PJawab        string  `json:"p_jawab"`
	AlmtPJ        string  `json:"almt_pj"`
	HubunganPJ    string  `json:"hubunganpj"`
	BiayaReg      float64 `json:"biaya_reg"`
	Stts          string  `json:"stts"`          // Belum, Sudah, Batal, etc.
	SttsDaftar    string  `json:"stts_daftar"`   // -, Lama, Baru
	StatusLanjut  string  `json:"status_lanjut"` // Ralan, Ranap
	KdPj          string  `json:"kd_pj" binding:"required"`
	UmurDaftar    int     `json:"umurdaftar"`
	Sttsumur      string  `json:"sttsumur"`     // Th, Bl, Hr
	StatusBayar   string  `json:"status_bayar"` // Sudah Bayar, Belum Bayar
	StatusPoli    string  `json:"status_poli"`  // Lama, Baru
}

// UpdateRegistrationRequest represents the update registration request body
type UpdateRegistrationRequest struct {
	NoReg         *string  `json:"no_reg"`
	TglRegistrasi *string  `json:"tgl_registrasi"`
	JamReg        *string  `json:"jam_reg"`
	KdDokter      *string  `json:"kd_dokter"`
	NoRkmMedis    *string  `json:"no_rkm_medis"`
	KdPoli        *string  `json:"kd_poli"`
	PJawab        *string  `json:"p_jawab"`
	AlmtPJ        *string  `json:"almt_pj"`
	HubunganPJ    *string  `json:"hubunganpj"`
	BiayaReg      *float64 `json:"biaya_reg"`
	Stts          *string  `json:"stts"`
	SttsDaftar    *string  `json:"stts_daftar"`
	StatusLanjut  *string  `json:"status_lanjut"`
	KdPj          *string  `json:"kd_pj"`
	UmurDaftar    *int     `json:"umurdaftar"`
	Sttsumur      *string  `json:"sttsumur"`
	StatusBayar   *string  `json:"status_bayar"`
	StatusPoli    *string  `json:"status_poli"`
}

// RegistrationListQuery represents query parameters for listing registrations
type RegistrationListQuery struct {
	Page     int    `form:"page,default=1"`
	PerPage  int    `form:"perPage,default=10"`
	Date     string `form:"date"`      // Filter by date (YYYY-MM-DD)
	KdPoli   string `form:"kd_poli"`   // Filter by polyclinic code
	KdDokter string `form:"kd_dokter"` // Filter by doctor code
}

// CreateRegistration handles creating a new registration
// @Summary Create registration
// @Description Create a new patient registration
// @Tags registrations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateRegistrationRequest true "Registration data"
// @Success 201 {object} util.Response{data=model.Registration}
// @Failure 400 {object} util.Response
// @Failure 409 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/registrations [post]
func (h *RegistrationHandler) CreateRegistration(c *gin.Context) {
	var req CreateRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	registration := &model.Registration{
		NoReg:         req.NoReg,
		NoRawat:       req.NoRawat,
		TglRegistrasi: req.TglRegistrasi,
		JamReg:        req.JamReg,
		KdDokter:      req.KdDokter,
		NoRkmMedis:    req.NoRkmMedis,
		KdPoli:        req.KdPoli,
		PJawab:        req.PJawab,
		AlmtPJ:        req.AlmtPJ,
		HubunganPJ:    req.HubunganPJ,
		BiayaReg:      req.BiayaReg,
		Stts:          req.Stts,
		SttsDaftar:    req.SttsDaftar,
		StatusLanjut:  req.StatusLanjut,
		KdPj:          req.KdPj,
		UmurDaftar:    req.UmurDaftar,
		Sttsumur:      req.Sttsumur,
		StatusBayar:   req.StatusBayar,
		StatusPoli:    req.StatusPoli,
	}

	if err := h.registrationService.CreateRegistration(c.Request.Context(), registration); err != nil {
		if err == service.ErrNoRawatExists {
			util.Error(c, http.StatusConflict, "Visit number already exists", "VISIT_NUMBER_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create registration: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    registration,
		Message: "Registration created successfully",
	})
}

// GetRegistration handles retrieving a registration by visit number
// @Summary Get registration
// @Description Get registration by visit number
// @Tags registrations
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response{data=model.Registration}
// @Failure 404 {object} util.Response
// @Router /api/v1/registrations/{noRawat} [get]
func (h *RegistrationHandler) GetRegistration(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	registration, err := h.registrationService.GetRegistration(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Registration not found", "REGISTRATION_NOT_FOUND")
		return
	}

	util.Success(c, registration)
}

// ListRegistrations handles listing registrations with pagination and filters
// @Summary List registrations
// @Description List registrations with pagination, search and filters
// @Tags registrations
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param date query string false "Filter by date (YYYY-MM-DD)"
// @Param kd_poli query string false "Filter by polyclinic code"
// @Param kd_dokter query string false "Filter by doctor code"
// @Success 200 {object} util.PaginatedResponse{data=[]model.Registration}
// @Router /api/v1/registrations [get]
func (h *RegistrationHandler) ListRegistrations(c *gin.Context) {
	var query RegistrationListQuery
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

	registrations, total, err := h.registrationService.ListRegistrations(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.Date,
		query.KdPoli,
		query.KdDokter,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch registrations", "FETCH_ERROR")
		return
	}

	util.Paginated(c, registrations, query.Page, query.PerPage, int(total))
}

// UpdateRegistration handles updating a registration
// @Summary Update registration
// @Description Update registration by visit number
// @Tags registrations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Param request body UpdateRegistrationRequest true "Registration data"
// @Success 200 {object} util.Response{data=model.Registration}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/registrations/{noRawat} [put]
func (h *RegistrationHandler) UpdateRegistration(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	// Get existing registration
	registration, err := h.registrationService.GetRegistration(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Registration not found", "REGISTRATION_NOT_FOUND")
		return
	}

	var req UpdateRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update fields if provided
	if req.NoReg != nil {
		registration.NoReg = *req.NoReg
	}
	if req.TglRegistrasi != nil {
		registration.TglRegistrasi = *req.TglRegistrasi
	}
	if req.JamReg != nil {
		registration.JamReg = *req.JamReg
	}
	if req.KdDokter != nil {
		registration.KdDokter = *req.KdDokter
	}
	if req.NoRkmMedis != nil {
		registration.NoRkmMedis = *req.NoRkmMedis
	}
	if req.KdPoli != nil {
		registration.KdPoli = *req.KdPoli
	}
	if req.PJawab != nil {
		registration.PJawab = *req.PJawab
	}
	if req.AlmtPJ != nil {
		registration.AlmtPJ = *req.AlmtPJ
	}
	if req.HubunganPJ != nil {
		registration.HubunganPJ = *req.HubunganPJ
	}
	if req.BiayaReg != nil {
		registration.BiayaReg = *req.BiayaReg
	}
	if req.Stts != nil {
		registration.Stts = *req.Stts
	}
	if req.SttsDaftar != nil {
		registration.SttsDaftar = *req.SttsDaftar
	}
	if req.StatusLanjut != nil {
		registration.StatusLanjut = *req.StatusLanjut
	}
	if req.KdPj != nil {
		registration.KdPj = *req.KdPj
	}
	if req.UmurDaftar != nil {
		registration.UmurDaftar = *req.UmurDaftar
	}
	if req.Sttsumur != nil {
		registration.Sttsumur = *req.Sttsumur
	}
	if req.StatusBayar != nil {
		registration.StatusBayar = *req.StatusBayar
	}
	if req.StatusPoli != nil {
		registration.StatusPoli = *req.StatusPoli
	}

	registration.UpdatedAt = time.Now()

	if err := h.registrationService.UpdateRegistration(c.Request.Context(), registration); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update registration: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, registration)
}

// DeleteRegistration handles deleting a registration (soft delete)
// @Summary Delete registration
// @Description Soft delete registration by visit number
// @Tags registrations
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/registrations/{noRawat} [delete]
func (h *RegistrationHandler) DeleteRegistration(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	if err := h.registrationService.DeleteRegistration(c.Request.Context(), noRawat); err != nil {
		if err == service.ErrRegistrationNotFound {
			util.Error(c, http.StatusNotFound, "Registration not found", "REGISTRATION_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete registration", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Registration deleted successfully",
	})
}

// RestoreRegistration handles restoring a soft-deleted registration
// @Summary Restore registration
// @Description Restore soft-deleted registration by visit number
// @Tags registrations
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response{data=model.Registration}
// @Failure 404 {object} util.Response
// @Router /api/v1/registrations/{noRawat}/restore [post]
func (h *RegistrationHandler) RestoreRegistration(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	if err := h.registrationService.RestoreRegistration(c.Request.Context(), noRawat); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to restore registration", "RESTORE_ERROR")
		return
	}

	// Get the restored registration
	registration, err := h.registrationService.GetRegistration(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Registration not found after restore", "REGISTRATION_NOT_FOUND")
		return
	}

	util.Success(c, registration)
}

// GenerateVisitNumber handles generating a new visit number
// @Summary Generate visit number
// @Description Generate a new visit number
// @Tags registrations
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Router /api/v1/registrations/generate-number [post]
func (h *RegistrationHandler) GenerateVisitNumber(c *gin.Context) {
	noRawat, err := h.registrationService.GenerateVisitNumber(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to generate visit number", "GENERATE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"no_rawat": noRawat,
	})
}

// ListDoctors handles listing active doctors
// @Summary List doctors
// @Description List all active doctors
// @Tags registrations
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]model.Doctor}
// @Router /api/v1/doctors [get]
func (h *RegistrationHandler) ListDoctors(c *gin.Context) {
	doctors, err := h.registrationService.GetAllDoctors(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch doctors", "FETCH_ERROR")
		return
	}

	util.Success(c, doctors)
}

// ListPolikliniks handles listing active polyclinics
// @Summary List polyclinics
// @Description List all active polyclinics
// @Tags registrations
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]model.Poliklinik}
// @Router /api/v1/polikliniks [get]
func (h *RegistrationHandler) ListPolikliniks(c *gin.Context) {
	polikliniks, err := h.registrationService.GetAllPolikliniks(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch polyclinics", "FETCH_ERROR")
		return
	}

	util.Success(c, polikliniks)
}
