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

// LabHandler handles laboratory management requests
type LabHandler struct {
	labService *service.LabService
}

// NewLabHandler creates a new LabHandler instance
func NewLabHandler(labService *service.LabService) *LabHandler {
	return &LabHandler{
		labService: labService,
	}
}

// CreateLabRequestRequest represents the create lab request body
type CreateLabRequestRequest struct {
	NoOrder       string                `json:"no_order" binding:"required"`
	NoRawat       string                `json:"no_rawat" binding:"required"`
	TglPermintaan string                `json:"tgl_permintaan" binding:"required"` // Format: YYYY-MM-DD
	JamPermintaan string                `json:"jam_permintaan" binding:"required"` // Format: HH:MM:SS
	DokterPerujuk string                `json:"dokter_perujuk" binding:"required"`
	NIP           string                `json:"nip"`
	Keterangan    string                `json:"keterangan"`
	Examinations  []LabExaminationInput `json:"examinations"`
}

// LabExaminationInput represents lab examination input
type LabExaminationInput struct {
	KdJenisPrw string `json:"kd_jenis_prw" binding:"required"`
	Status     string `json:"status"`
}

// UpdateLabRequestRequest represents the update lab request body
type UpdateLabRequestRequest struct {
	TglSampel  *string `json:"tgl_sampel"`
	JamSampel  *string `json:"jam_sampel"`
	TglHasil   *string `json:"tgl_hasil"`
	JamHasil   *string `json:"jam_hasil"`
	Status     *string `json:"status"`
	Keterangan *string `json:"keterangan"`
}

// CreateLabResultRequest represents the create lab result body
type CreateLabResultRequest struct {
	TglPeriksa    string                 `json:"tgl_periksa" binding:"required"` // Format: YYYY-MM-DD
	Jam           string                 `json:"jam" binding:"required"`         // Format: HH:MM:SS
	KdJenisPrw    string                 `json:"kd_jenis_prw" binding:"required"`
	NIP           string                 `json:"nip"`
	DokterPerujuk string                 `json:"dokter_perujuk"`
	KdDokter      string                 `json:"kd_dokter"`
	BagianRS      float64                `json:"bagian_rs"`
	BHP           float64                `json:"bhp"`
	Biaya         float64                `json:"biaya"`
	Status        string                 `json:"status"` // Ralan/Ranap
	Details       []LabResultDetailInput `json:"details"`
}

// LabResultDetailInput represents lab result detail input
type LabResultDetailInput struct {
	IDTemplate   string `json:"id_template" binding:"required"`
	Nilai        string `json:"nilai"`
	NilaiRujukan string `json:"nilai_rujukan"`
	Keterangan   string `json:"keterangan"`
}

// UpdateLabResultDetailRequest represents the update lab result detail body
type UpdateLabResultDetailRequest struct {
	Nilai      *string `json:"nilai"`
	Keterangan *string `json:"keterangan"`
}

// LabListQuery represents query parameters for listing lab requests
type LabListQuery struct {
	Page    int    `form:"page,default=1"`
	PerPage int    `form:"perPage,default=10"`
	NoRawat string `form:"no_rawat"`
	TglFrom string `form:"tgl_from"`
	TglTo   string `form:"tgl_to"`
	Status  string `form:"status"`
}

// LabResultListQuery represents query parameters for listing lab results
type LabResultListQuery struct {
	Page    int    `form:"page,default=1"`
	PerPage int    `form:"perPage,default=10"`
	NoRawat string `form:"no_rawat"`
	TglFrom string `form:"tgl_from"`
	TglTo   string `form:"tgl_to"`
}

// ListLabRequests handles listing lab requests with pagination
// @Summary List lab requests
// @Description List lab requests (permintaan_lab) with pagination and filters
// @Tags lab
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param no_rawat query string false "Filter by visit number"
// @Param tgl_from query string false "Filter from date (YYYY-MM-DD)"
// @Param tgl_to query string false "Filter to date (YYYY-MM-DD)"
// @Param status query string false "Filter by status (Belum, Siap, Selesai)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.LabRequest}
// @Router /api/v1/lab/requests [get]
func (h *LabHandler) ListLabRequests(c *gin.Context) {
	var query LabListQuery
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

	requests, total, err := h.labService.ListLabRequests(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.NoRawat,
		query.TglFrom,
		query.TglTo,
		query.Status,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch lab requests", "FETCH_ERROR")
		return
	}

	util.Paginated(c, requests, query.Page, query.PerPage, int(total))
}

// CreateLabRequest handles creating a new lab request
// @Summary Create lab request
// @Description Create a new lab request (permintaan_lab)
// @Tags lab
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateLabRequestRequest true "Lab request data"
// @Success 201 {object} util.Response{data=model.LabRequest}
// @Failure 400 {object} util.Response
// @Failure 409 {object} util.Response
// @Router /api/v1/lab/requests [post]
func (h *LabHandler) CreateLabRequest(c *gin.Context) {
	var req CreateLabRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	request := &model.LabRequest{
		NoOrder:       req.NoOrder,
		NoRawat:       req.NoRawat,
		TglPermintaan: req.TglPermintaan,
		JamPermintaan: req.JamPermintaan,
		DokterPerujuk: req.DokterPerujuk,
		NIP:           req.NIP,
		Keterangan:    req.Keterangan,
		Status:        "Belum",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Convert examinations
	var examinations []model.LabExamination
	for _, e := range req.Examinations {
		status := e.Status
		if status == "" {
			status = "Ralan"
		}
		examinations = append(examinations, model.LabExamination{
			NoOrder:    req.NoOrder,
			KdJenisPrw: e.KdJenisPrw,
			Status:     status,
		})
	}

	if err := h.labService.CreateLabRequest(c.Request.Context(), request, examinations); err != nil {
		if err == service.ErrLabRequestAlreadyExists {
			util.Error(c, http.StatusConflict, "Lab request already exists", "REQUEST_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create lab request: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    request,
		Message: "Lab request created successfully",
	})
}

// GetLabRequest handles retrieving a lab request by order number
// @Summary Get lab request
// @Description Get lab request (permintaan_lab) by order number (no_order)
// @Tags lab
// @Produce json
// @Security BearerAuth
// @Param noOrder path string true "Order Number (no_order)"
// @Success 200 {object} util.Response{data=model.LabRequest}
// @Failure 404 {object} util.Response
// @Router /api/v1/lab/requests/{noOrder} [get]
func (h *LabHandler) GetLabRequest(c *gin.Context) {
	noOrder := c.Param("noOrder")
	if noOrder == "" {
		util.Error(c, http.StatusBadRequest, "Order number is required", "INVALID_ID")
		return
	}

	request, err := h.labService.GetLabRequest(c.Request.Context(), noOrder)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Lab request not found", "REQUEST_NOT_FOUND")
		return
	}

	// Get examinations
	exams, _ := h.labService.GetLabRequestWithDetails(c.Request.Context(), request.NoRawat)

	util.Success(c, gin.H{
		"request": request,
		"details": exams,
	})
}

// UpdateLabRequest handles updating a lab request
// @Summary Update lab request
// @Description Update lab request (permintaan_lab) status, sample, and result times
// @Tags lab
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noOrder path string true "Order Number"
// @Param request body UpdateLabRequestRequest true "Lab request data"
// @Success 200 {object} util.Response{data=model.LabRequest}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/lab/requests/{noOrder} [put]
func (h *LabHandler) UpdateLabRequest(c *gin.Context) {
	noOrder := c.Param("noOrder")
	if noOrder == "" {
		util.Error(c, http.StatusBadRequest, "Order number is required", "INVALID_ID")
		return
	}

	// Get existing request
	request, err := h.labService.GetLabRequest(c.Request.Context(), noOrder)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Lab request not found", "REQUEST_NOT_FOUND")
		return
	}

	var req UpdateLabRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update fields if provided
	if req.TglSampel != nil {
		request.TglSampel = *req.TglSampel
	}
	if req.JamSampel != nil {
		request.JamSampel = *req.JamSampel
	}
	if req.TglHasil != nil {
		request.TglHasil = *req.TglHasil
	}
	if req.JamHasil != nil {
		request.JamHasil = *req.JamHasil
	}
	if req.Status != nil {
		request.Status = *req.Status
	}
	if req.Keterangan != nil {
		request.Keterangan = *req.Keterangan
	}

	if err := h.labService.UpdateLabRequest(c.Request.Context(), request); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update lab request: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, request)
}

// DeleteLabRequest handles deleting a lab request
// @Summary Delete lab request
// @Description Delete lab request by order number
// @Tags lab
// @Produce json
// @Security BearerAuth
// @Param noOrder path string true "Order Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/lab/requests/{noOrder} [delete]
func (h *LabHandler) DeleteLabRequest(c *gin.Context) {
	noOrder := c.Param("noOrder")
	if noOrder == "" {
		util.Error(c, http.StatusBadRequest, "Order number is required", "INVALID_ID")
		return
	}

	if err := h.labService.DeleteLabRequest(c.Request.Context(), noOrder); err != nil {
		if err == service.ErrLabRequestNotFound {
			util.Error(c, http.StatusNotFound, "Lab request not found", "REQUEST_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete lab request", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Lab request deleted successfully",
	})
}

// AddLabResult handles adding results to a lab request
// @Summary Add lab result
// @Description Add lab result (periksa_lab) to a lab request
// @Tags lab
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noOrder path string true "Order Number"
// @Param request body CreateLabResultRequest true "Lab result data"
// @Success 201 {object} util.Response{data=model.LabResult}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/lab/requests/{noOrder}/results [post]
func (h *LabHandler) AddLabResult(c *gin.Context) {
	noOrder := c.Param("noOrder")
	if noOrder == "" {
		util.Error(c, http.StatusBadRequest, "Order number is required", "INVALID_ID")
		return
	}

	// Get lab request to obtain no_rawat
	request, err := h.labService.GetLabRequest(c.Request.Context(), noOrder)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Lab request not found", "REQUEST_NOT_FOUND")
		return
	}

	var req CreateLabResultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	result := &model.LabResult{
		NoRawat:       request.NoRawat,
		TglPeriksa:    req.TglPeriksa,
		Jam:           req.Jam,
		KdJenisPrw:    req.KdJenisPrw,
		NIP:           req.NIP,
		DokterPerujuk: req.DokterPerujuk,
		KdDokter:      req.KdDokter,
		BagianRS:      req.BagianRS,
		BHP:           req.BHP,
		Biaya:         req.Biaya,
		Status:        req.Status,
	}

	if result.Status == "" {
		result.Status = request.Status
	}
	if result.Status == "" {
		result.Status = "Ralan"
	}

	// Convert details
	var details []model.LabResultDetail
	for _, d := range req.Details {
		details = append(details, model.LabResultDetail{
			NoRawat:      request.NoRawat,
			KdJenisPrw:   req.KdJenisPrw,
			TglPeriksa:   req.TglPeriksa,
			Jam:          req.Jam,
			IDTemplate:   d.IDTemplate,
			Nilai:        d.Nilai,
			NilaiRujukan: d.NilaiRujukan,
			Keterangan:   d.Keterangan,
		})
	}

	if err := h.labService.CreateLabResult(c.Request.Context(), result, details); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to create lab result: "+err.Error(), "CREATE_ERROR")
		return
	}

	// Update lab request status to indicate results added
	now := time.Now()
	request.TglHasil = now.Format("2006-01-02")
	request.JamHasil = now.Format("15:04:05")
	if request.Status == "Belum" || request.Status == "Siap" {
		request.Status = "Selesai"
	}
	_ = h.labService.UpdateLabRequest(c.Request.Context(), request)

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    result,
		Message: "Lab result added successfully",
	})
}

// ListLabResults handles listing lab results with pagination
// @Summary List lab results
// @Description List lab results (periksa_lab) with pagination and filters
// @Tags lab
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param no_rawat query string false "Filter by visit number"
// @Param tgl_from query string false "Filter from date (YYYY-MM-DD)"
// @Param tgl_to query string false "Filter to date (YYYY-MM-DD)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.LabResult}
// @Router /api/v1/lab/results [get]
func (h *LabHandler) ListLabResults(c *gin.Context) {
	var query LabResultListQuery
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

	results, total, err := h.labService.ListLabResults(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.NoRawat,
		query.TglFrom,
		query.TglTo,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch lab results", "FETCH_ERROR")
		return
	}

	util.Paginated(c, results, query.Page, query.PerPage, int(total))
}

// SearchLabServiceTypes handles searching lab service types
// @Summary Search lab service types
// @Description Search lab service types (jns_perawatan_lab) by name or code
// @Tags lab
// @Produce json
// @Security BearerAuth
// @Param q query string true "Search query"
// @Param limit query int false "Limit results" default(20)
// @Success 200 {object} util.Response{data=[]model.LabServiceType}
// @Failure 400 {object} util.Response
// @Router /api/v1/lab/services/search [get]
func (h *LabHandler) SearchLabServiceTypes(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		util.Error(c, http.StatusBadRequest, "Search query is required", "INVALID_QUERY")
		return
	}

	limit := 20
	if l := c.Query("limit"); l != "" {
		_ = l // Ignore parse errors
	}

	serviceTypes, err := h.labService.SearchLabServiceTypes(c.Request.Context(), query, limit)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to search lab service types", "SEARCH_ERROR")
		return
	}

	util.Success(c, serviceTypes)
}

// GetLabServiceTypes handles listing all lab service types
// @Summary Get lab service types
// @Description Get all active lab service types (jns_perawatan_lab)
// @Tags lab
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]model.LabServiceType}
// @Router /api/v1/lab/services [get]
func (h *LabHandler) GetLabServiceTypes(c *gin.Context) {
	serviceTypes, err := h.labService.GetAllLabServiceTypes(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch lab service types", "FETCH_ERROR")
		return
	}

	util.Success(c, serviceTypes)
}

// UpdateLabResultDetail handles updating a single lab result detail
// @Summary Update lab result detail
// @Description Update lab result detail (nilai/keterangan)
// @Tags lab
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Param request body UpdateLabResultDetailRequest true "Lab result detail data"
// @Param tgl_periksa query string true "Examination date (YYYY-MM-DD)"
// @Param jam query string true "Examination time (HH:MM:SS)"
// @Param kd_jenis_prw query string true "Service type code"
// @Param id_template query string true "Template ID"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/lab/results/{noRawat}/details [put]
func (h *LabHandler) UpdateLabResultDetail(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	tglPeriksa := c.Query("tgl_periksa")
	jam := c.Query("jam")
	kdJenisPrw := c.Query("kd_jenis_prw")
	idTemplate := c.Query("id_template")

	if tglPeriksa == "" || jam == "" || kdJenisPrw == "" || idTemplate == "" {
		util.Error(c, http.StatusBadRequest, "All query parameters (tgl_periksa, jam, kd_jenis_prw, id_template) are required", "INVALID_PARAMS")
		return
	}

	var req UpdateLabResultDetailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	detail := &model.LabResultDetail{
		NoRawat:    noRawat,
		TglPeriksa: tglPeriksa,
		Jam:        jam,
		KdJenisPrw: kdJenisPrw,
		IDTemplate: idTemplate,
	}

	if req.Nilai != nil {
		detail.Nilai = *req.Nilai
	}
	if req.Keterangan != nil {
		detail.Keterangan = *req.Keterangan
	}

	if err := h.labService.UpdateLabResultDetail(c.Request.Context(), detail); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update lab result detail: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Lab result detail updated successfully",
	})
}
