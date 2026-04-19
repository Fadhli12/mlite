// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"
	"strconv"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// BPJSHandler handles BPJS-related requests (SEP, Referral, PRB)
type BPJSHandler struct {
	bpjsService *service.BPJSService
}

// NewBPJSHandler creates a new BPJSHandler instance
func NewBPJSHandler(bpjsService *service.BPJSService) *BPJSHandler {
	return &BPJSHandler{
		bpjsService: bpjsService,
	}
}

// ============================================================================
// SEP Handlers
// ============================================================================

// CreateSEP handles creating a new SEP
// @Summary Create SEP
// @Description Create a new SEP (Surat Eligibilitas Peserta)
// @Tags bpjs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.SEPCreateRequest true "SEP data"
// @Success 201 {object} util.Response{data=model.SEP}
// @Failure 400 {object} util.Response
// @Failure 409 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/bpjs/sep [post]
func (h *BPJSHandler) CreateSEP(c *gin.Context) {
	var req model.SEPCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	sep := &model.SEP{
		NoSep:          req.NoSep,
		NoRawat:        req.NoRawat,
		TglSep:         req.TglSep,
		TglRujukan:     req.TglRujukan,
		NoRujukan:      req.NoRujukan,
		KdPpkRujukan:   req.KdPpkRujukan,
		NmPpkRujukan:   req.NmPpkRujukan,
		KdPpkPelayanan: req.KdPpkPelayanan,
		NmPpkPelayanan: req.NmPpkPelayanan,
		JnsPelayanan:   req.JnsPelayanan,
		Catatan:        req.Catatan,
		DiagAwal:       req.DiagAwal,
		NmDiagAwal:     req.NmDiagAwal,
		KdPoliTujuan:   req.KdPoliTujuan,
		NmPoliTujuan:   req.NmPoliTujuan,
		KlsRawat:       req.KlsRawat,
		KlsNaik:        req.KlsNaik,
		Pembiayaan:     req.Pembiayaan,
		PjNaikKelas:    req.PjNaikKelas,
		Lakalantas:     req.Lakalantas,
		User:           req.User,
		Nomr:           req.Nomr,
		NamaPasien:     req.NamaPasien,
		TanggalLahir:   req.TanggalLahir,
		Peserta:        req.Peserta,
		Jkel:           req.Jkel,
		NoKartu:        req.NoKartu,
		AsalRujukan:    req.AsalRujukan,
		Eksekutif:      req.Eksekutif,
	}

	if err := h.bpjsService.CreateSEP(c.Request.Context(), sep); err != nil {
		if err == service.ErrSEPAlreadyExists {
			util.Error(c, http.StatusConflict, "SEP already exists", "SEP_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create SEP: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    sep,
		Message: "SEP created successfully",
	})
}

// GetSEP handles retrieving a SEP by SEP number
// @Summary Get SEP
// @Description Get SEP by SEP number
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param noSep path string true "SEP Number"
// @Success 200 {object} util.Response{data=model.SEP}
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/sep/{noSep} [get]
func (h *BPJSHandler) GetSEP(c *gin.Context) {
	noSep := c.Param("noSep")
	if noSep == "" {
		util.Error(c, http.StatusBadRequest, "SEP number is required", "INVALID_ID")
		return
	}

	sep, err := h.bpjsService.GetSEP(c.Request.Context(), noSep)
	if err != nil {
		util.Error(c, http.StatusNotFound, "SEP not found", "SEP_NOT_FOUND")
		return
	}

	util.Success(c, sep)
}

// GetSEPByNoRawat handles retrieving a SEP by visit number
// @Summary Get SEP by visit number
// @Description Get SEP by visit number (no_rawat)
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response{data=model.SEP}
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/sep/visit/{noRawat} [get]
func (h *BPJSHandler) GetSEPByNoRawat(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	sep, err := h.bpjsService.GetSEPByNoRawat(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusNotFound, "SEP not found", "SEP_NOT_FOUND")
		return
	}

	util.Success(c, sep)
}

// ListSEPs handles listing SEPs with pagination and filters
// @Summary List SEPs
// @Description List SEPs with pagination, search and filters
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param search query string false "Search term"
// @Param no_rawat query string false "Visit number filter"
// @Param no_kartu query string false "Card number filter"
// @Param tgl_sep_from query string false "SEP date from (YYYY-MM-DD)"
// @Param tgl_sep_to query string false "SEP date to (YYYY-MM-DD)"
// @Param jnspelayanan query string false "Service type filter (1=Inpatient, 2=Outpatient)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.SEP}
// @Router /api/v1/bpjs/sep [get]
func (h *BPJSHandler) ListSEPs(c *gin.Context) {
	var query model.SEPListQuery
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

	seps, total, err := h.bpjsService.ListSEPs(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.Search,
		query.NoRawat,
		query.NoKartu,
		query.TglSepFrom,
		query.TglSepTo,
		query.JnsPelayanan,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch SEPs", "FETCH_ERROR")
		return
	}

	util.Paginated(c, seps, query.Page, query.PerPage, int(total))
}

// GetSEPWithDetails handles retrieving a SEP with referral and PRB details
// @Summary Get SEP with details
// @Description Get SEP with referral and PRB details by SEP number
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param noSep path string true "SEP Number"
// @Success 200 {object} util.Response{data=model.SEPWithDetails}
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/sep/{noSep}/details [get]
func (h *BPJSHandler) GetSEPWithDetails(c *gin.Context) {
	noSep := c.Param("noSep")
	if noSep == "" {
		util.Error(c, http.StatusBadRequest, "SEP number is required", "INVALID_ID")
		return
	}

	sep, err := h.bpjsService.GetSEPWithDetails(c.Request.Context(), noSep)
	if err != nil {
		util.Error(c, http.StatusNotFound, "SEP not found", "SEP_NOT_FOUND")
		return
	}

	util.Success(c, sep)
}

// UpdateSEP handles updating a SEP
// @Summary Update SEP
// @Description Update SEP by SEP number
// @Tags bpjs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noSep path string true "SEP Number"
// @Param request body model.SEPUpdateRequest true "SEP data"
// @Success 200 {object} util.Response{data=model.SEP}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/sep/{noSep} [put]
func (h *BPJSHandler) UpdateSEP(c *gin.Context) {
	noSep := c.Param("noSep")
	if noSep == "" {
		util.Error(c, http.StatusBadRequest, "SEP number is required", "INVALID_ID")
		return
	}

	// Get existing SEP
	sep, err := h.bpjsService.GetSEP(c.Request.Context(), noSep)
	if err != nil {
		util.Error(c, http.StatusNotFound, "SEP not found", "SEP_NOT_FOUND")
		return
	}

	var req model.SEPUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update fields if provided
	if req.TglPulang != "" {
		// Parse date string
		sep.TglPulang = nil // Will be set if needed
	}
	if req.Catatan != "" {
		sep.Catatan = req.Catatan
	}
	if req.KlsRawat != "" {
		sep.KlsRawat = req.KlsRawat
	}
	if req.KlsNaik != "" {
		sep.KlsNaik = req.KlsNaik
	}
	if req.Pembiayaan != "" {
		sep.Pembiayaan = req.Pembiayaan
	}
	if req.PjNaikKelas != "" {
		sep.PjNaikKelas = req.PjNaikKelas
	}

	if err := h.bpjsService.UpdateSEP(c.Request.Context(), sep); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update SEP: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, sep)
}

// DeleteSEP handles deleting a SEP (soft delete)
// @Summary Delete SEP
// @Description Soft delete SEP by SEP number
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param noSep path string true "SEP Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/sep/{noSep} [delete]
func (h *BPJSHandler) DeleteSEP(c *gin.Context) {
	noSep := c.Param("noSep")
	if noSep == "" {
		util.Error(c, http.StatusBadRequest, "SEP number is required", "INVALID_ID")
		return
	}

	if err := h.bpjsService.DeleteSEP(c.Request.Context(), noSep); err != nil {
		if err == service.ErrSEPNotFound {
			util.Error(c, http.StatusNotFound, "SEP not found", "SEP_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete SEP", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "SEP deleted successfully",
	})
}

// RestoreSEP handles restoring a soft-deleted SEP
// @Summary Restore SEP
// @Description Restore soft-deleted SEP by SEP number
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param noSep path string true "SEP Number"
// @Success 200 {object} util.Response{data=model.SEP}
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/sep/{noSep}/restore [post]
func (h *BPJSHandler) RestoreSEP(c *gin.Context) {
	noSep := c.Param("noSep")
	if noSep == "" {
		util.Error(c, http.StatusBadRequest, "SEP number is required", "INVALID_ID")
		return
	}

	if err := h.bpjsService.RestoreSEP(c.Request.Context(), noSep); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to restore SEP", "RESTORE_ERROR")
		return
	}

	// Get the restored SEP
	sep, err := h.bpjsService.GetSEP(c.Request.Context(), noSep)
	if err != nil {
		util.Error(c, http.StatusNotFound, "SEP not found after restore", "SEP_NOT_FOUND")
		return
	}

	util.Success(c, sep)
}

// ============================================================================
// Referral Handlers
// ============================================================================

// CreateReferral handles creating a new referral
// @Summary Create referral
// @Description Create a new referral (Rujukan)
// @Tags bpjs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.ReferralCreateRequest true "Referral data"
// @Success 201 {object} util.Response{data=model.Referral}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/bpjs/referrals [post]
func (h *BPJSHandler) CreateReferral(c *gin.Context) {
	var req model.ReferralCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	referral := &model.Referral{
		NoSep:               req.NoSep,
		TglRujukan:          req.TglRujukan,
		TglRencanaKunjungan: req.TglRencanaKunjungan,
		PpkDirujuk:          req.PpkDirujuk,
		NmPpkDirujuk:        req.NmPpkDirujuk,
		JnsPelayanan:        req.JnsPelayanan,
		Catatan:             req.Catatan,
		DiagRujukan:         req.DiagRujukan,
		NamaDiagRujukan:     req.NamaDiagRujukan,
		TipeRujukan:         req.TipeRujukan,
		PoliRujukan:         req.PoliRujukan,
		NamaPoliRujukan:     req.NamaPoliRujukan,
		User:                req.User,
	}

	// Generate referral number if not provided
	if referral.NoRujukan == "" {
		referral.NoRujukan = generateReferralNumber()
	}

	if err := h.bpjsService.CreateReferral(c.Request.Context(), referral); err != nil {
		if err == service.ErrSEPNotFound {
			util.Error(c, http.StatusNotFound, "SEP not found", "SEP_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create referral: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    referral,
		Message: "Referral created successfully",
	})
}

// GetReferral handles retrieving a referral by referral number
// @Summary Get referral
// @Description Get referral by referral number
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param noRujukan path string true "Referral Number"
// @Success 200 {object} util.Response{data=model.Referral}
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/referrals/{noRujukan} [get]
func (h *BPJSHandler) GetReferral(c *gin.Context) {
	noRujukan := c.Param("noRujukan")
	if noRujukan == "" {
		util.Error(c, http.StatusBadRequest, "Referral number is required", "INVALID_ID")
		return
	}

	referral, err := h.bpjsService.GetReferral(c.Request.Context(), noRujukan)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Referral not found", "REFERRAL_NOT_FOUND")
		return
	}

	util.Success(c, referral)
}

// ListReferrals handles listing referrals with pagination and filters
// @Summary List referrals
// @Description List referrals with pagination, search and filters
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param search query string false "Search term"
// @Param no_sep query string false "SEP number filter"
// @Param tgl_rujukan_from query string false "Referral date from (YYYY-MM-DD)"
// @Param tgl_rujukan_to query string false "Referral date to (YYYY-MM-DD)"
// @Param jnspelayanan query string false "Service type filter (1=Inpatient, 2=Outpatient)"
// @Param tipe_rujukan query string false "Referral type filter"
// @Success 200 {object} util.PaginatedResponse{data=[]model.Referral}
// @Router /api/v1/bpjs/referrals [get]
func (h *BPJSHandler) ListReferrals(c *gin.Context) {
	var query model.ReferralListQuery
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

	referrals, total, err := h.bpjsService.ListReferrals(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.Search,
		query.NoSep,
		query.TglRujukanFrom,
		query.TglRujukanTo,
		query.JnsPelayanan,
		query.TipeRujukan,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch referrals", "FETCH_ERROR")
		return
	}

	util.Paginated(c, referrals, query.Page, query.PerPage, int(total))
}

// DeleteReferral handles deleting a referral (soft delete)
// @Summary Delete referral
// @Description Soft delete referral by referral number
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param noRujukan path string true "Referral Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/referrals/{noRujukan} [delete]
func (h *BPJSHandler) DeleteReferral(c *gin.Context) {
	noRujukan := c.Param("noRujukan")
	if noRujukan == "" {
		util.Error(c, http.StatusBadRequest, "Referral number is required", "INVALID_ID")
		return
	}

	if err := h.bpjsService.DeleteReferral(c.Request.Context(), noRujukan); err != nil {
		if err == service.ErrReferralNotFound {
			util.Error(c, http.StatusNotFound, "Referral not found", "REFERRAL_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete referral", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Referral deleted successfully",
	})
}

// UpdateReferral handles updating a referral
// @Summary Update referral
// @Description Update referral by referral number
// @Tags bpjs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noRujukan path string true "Referral Number"
// @Param request body model.ReferralUpdateRequest true "Referral data"
// @Success 200 {object} util.Response{data=model.Referral}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/referrals/{noRujukan} [put]
func (h *BPJSHandler) UpdateReferral(c *gin.Context) {
	noRujukan := c.Param("noRujukan")
	if noRujukan == "" {
		util.Error(c, http.StatusBadRequest, "Referral number is required", "INVALID_ID")
		return
	}

	// Get existing referral
	referral, err := h.bpjsService.GetReferral(c.Request.Context(), noRujukan)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Referral not found", "REFERRAL_NOT_FOUND")
		return
	}

	var req model.ReferralUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update fields if provided
	if req.TglRencanaKunjungan != "" {
		referral.TglRencanaKunjungan = req.TglRencanaKunjungan
	}
	if req.Catatan != "" {
		referral.Catatan = req.Catatan
	}

	if err := h.bpjsService.UpdateReferral(c.Request.Context(), referral); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update referral: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, referral)
}

// RestoreReferral handles restoring a soft-deleted referral
// @Summary Restore referral
// @Description Restore soft-deleted referral by referral number
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param noRujukan path string true "Referral Number"
// @Success 200 {object} util.Response{data=model.Referral}
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/referrals/{noRujukan}/restore [post]
func (h *BPJSHandler) RestoreReferral(c *gin.Context) {
	noRujukan := c.Param("noRujukan")
	if noRujukan == "" {
		util.Error(c, http.StatusBadRequest, "Referral number is required", "INVALID_ID")
		return
	}

	if err := h.bpjsService.RestoreReferral(c.Request.Context(), noRujukan); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to restore referral", "RESTORE_ERROR")
		return
	}

	// Get the restored referral
	referral, err := h.bpjsService.GetReferral(c.Request.Context(), noRujukan)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Referral not found after restore", "REFERRAL_NOT_FOUND")
		return
	}

	util.Success(c, referral)
}

// ============================================================================
// PRB Handlers
// ============================================================================

// CreatePRB handles creating a new PRB
// @Summary Create PRB
// @Description Create a new PRB (Program Rujuk Balik)
// @Tags bpjs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.PRBCreateRequest true "PRB data"
// @Success 201 {object} util.Response{data=model.PRB}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/bpjs/prb [post]
func (h *BPJSHandler) CreatePRB(c *gin.Context) {
	var req model.PRBCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	prb := &model.PRB{
		NoSep: req.NoSep,
		PRB:   req.PRB,
	}

	if err := h.bpjsService.CreatePRB(c.Request.Context(), prb); err != nil {
		if err == service.ErrSEPNotFound {
			util.Error(c, http.StatusNotFound, "SEP not found", "SEP_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create PRB: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    prb,
		Message: "PRB created successfully",
	})
}

// GetPRB handles retrieving a PRB by SEP number
// @Summary Get PRB
// @Description Get PRB by SEP number
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param noSep path string true "SEP Number"
// @Success 200 {object} util.Response{data=model.PRB}
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/prb/{noSep} [get]
func (h *BPJSHandler) GetPRB(c *gin.Context) {
	noSep := c.Param("noSep")
	if noSep == "" {
		util.Error(c, http.StatusBadRequest, "SEP number is required", "INVALID_ID")
		return
	}

	prb, err := h.bpjsService.GetPRB(c.Request.Context(), noSep)
	if err != nil {
		util.Error(c, http.StatusNotFound, "PRB not found", "PRB_NOT_FOUND")
		return
	}

	util.Success(c, prb)
}

// UpdatePRB handles updating a PRB
// @Summary Update PRB
// @Description Update PRB by SEP number
// @Tags bpjs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noSep path string true "SEP Number"
// @Param request body model.PRBUpdateRequest true "PRB data"
// @Success 200 {object} util.Response{data=model.PRB}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/prb/{noSep} [put]
func (h *BPJSHandler) UpdatePRB(c *gin.Context) {
	noSep := c.Param("noSep")
	if noSep == "" {
		util.Error(c, http.StatusBadRequest, "SEP number is required", "INVALID_ID")
		return
	}

	// Get existing PRB
	prb, err := h.bpjsService.GetPRB(c.Request.Context(), noSep)
	if err != nil {
		util.Error(c, http.StatusNotFound, "PRB not found", "PRB_NOT_FOUND")
		return
	}

	var req model.PRBUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update field if provided
	if req.PRB != "" {
		prb.PRB = req.PRB
	}

	if err := h.bpjsService.UpdatePRB(c.Request.Context(), prb); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update PRB: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, prb)
}

// DeletePRB handles deleting a PRB (soft delete)
// @Summary Delete PRB
// @Description Soft delete PRB by SEP number
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param noSep path string true "SEP Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/prb/{noSep} [delete]
func (h *BPJSHandler) DeletePRB(c *gin.Context) {
	noSep := c.Param("noSep")
	if noSep == "" {
		util.Error(c, http.StatusBadRequest, "SEP number is required", "INVALID_ID")
		return
	}

	if err := h.bpjsService.DeletePRB(c.Request.Context(), noSep); err != nil {
		if err == service.ErrPRBNotFound {
			util.Error(c, http.StatusNotFound, "PRB not found", "PRB_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete PRB", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "PRB deleted successfully",
	})
}

// UpsertPRB handles creating or updating a PRB (one PRB per SEP)
// @Summary Create or update PRB
// @Description Create or update PRB by SEP number (one PRB per SEP)
// @Tags bpjs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.PRBCreateRequest true "PRB data"
// @Success 200 {object} util.Response{data=model.PRB}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/prb/upsert [post]
func (h *BPJSHandler) UpsertPRB(c *gin.Context) {
	var req model.PRBCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	prb := &model.PRB{
		NoSep: req.NoSep,
		PRB:   req.PRB,
	}

	if err := h.bpjsService.UpsertPRB(c.Request.Context(), prb); err != nil {
		if err == service.ErrSEPNotFound {
			util.Error(c, http.StatusNotFound, "SEP not found", "SEP_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to upsert PRB: "+err.Error(), "UPSERT_ERROR")
		return
	}

	util.Success(c, prb)
}

// ListPRBs handles listing PRBs with pagination
// @Summary List PRBs
// @Description List PRBs with pagination
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Success 200 {object} util.PaginatedResponse{data=[]model.PRB}
// @Router /api/v1/bpjs/prb [get]
func (h *BPJSHandler) ListPRBs(c *gin.Context) {
	page := 1
	perPage := 10

	if p, ok := c.GetQuery("page"); ok {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if pp, ok := c.GetQuery("perPage"); ok {
		if parsed, err := strconv.Atoi(pp); err == nil && parsed > 0 && parsed <= 100 {
			perPage = parsed
		}
	}

	prbs, total, err := h.bpjsService.ListPRBs(c.Request.Context(), page, perPage)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch PRBs", "FETCH_ERROR")
		return
	}

	util.Paginated(c, prbs, page, perPage, int(total))
}

// RestorePRB handles restoring a soft-deleted PRB
// @Summary Restore PRB
// @Description Restore soft-deleted PRB by SEP number
// @Tags bpjs
// @Produce json
// @Security BearerAuth
// @Param noSep path string true "SEP Number"
// @Success 200 {object} util.Response{data=model.PRB}
// @Failure 404 {object} util.Response
// @Router /api/v1/bpjs/prb/{noSep}/restore [post]
func (h *BPJSHandler) RestorePRB(c *gin.Context) {
	noSep := c.Param("noSep")
	if noSep == "" {
		util.Error(c, http.StatusBadRequest, "SEP number is required", "INVALID_ID")
		return
	}

	if err := h.bpjsService.RestorePRB(c.Request.Context(), noSep); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to restore PRB", "RESTORE_ERROR")
		return
	}

	// Get the restored PRB
	prb, err := h.bpjsService.GetPRB(c.Request.Context(), noSep)
	if err != nil {
		util.Error(c, http.StatusNotFound, "PRB not found after restore", "PRB_NOT_FOUND")
		return
	}

	util.Success(c, prb)
}

// generateReferralNumber generates a unique referral number
func generateReferralNumber() string {
	// Simple referral number generator
	// Format: RUJ-YYYYMMDD-HHMMSS
	return "RUJ-" + "000000" // Placeholder - should be replaced with actual generation logic
}
