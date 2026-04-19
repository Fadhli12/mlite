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

// RadiologyHandler handles radiology management requests
type RadiologyHandler struct {
	radiologyService *service.RadiologyService
}

// NewRadiologyHandler creates a new RadiologyHandler instance
func NewRadiologyHandler(radiologyService *service.RadiologyService) *RadiologyHandler {
	return &RadiologyHandler{
		radiologyService: radiologyService,
	}
}

// CreateRadiologyRequestRequest represents the create radiology request body
type CreateRadiologyRequestRequest struct {
	NoOrder       string                   `json:"no_order" binding:"required"`
	NoRawat       string                   `json:"no_rawat" binding:"required"`
	TglPermintaan string                   `json:"tgl_permintaan" binding:"required"` // Format: YYYY-MM-DD
	JamPermintaan string                   `json:"jam_permintaan" binding:"required"` // Format: HH:MM:SS
	DokterPerujuk string                   `json:"dokter_perujuk" binding:"required"`
	NIP           string                   `json:"nip"`
	Examinations  []RadiologyExamItemInput `json:"examinations"`
}

// RadiologyExamItemInput represents radiology examination item input
type RadiologyExamItemInput struct {
	KdJenisPrw string `json:"kd_jenis_prw" binding:"required"`
	Status     string `json:"status"`
}

// UpdateRadiologyRequestRequest represents the update radiology request body
type UpdateRadiologyRequestRequest struct {
	TglSampel *string `json:"tgl_sampel"`
	JamSampel *string `json:"jam_sampel"`
	TglHasil  *string `json:"tgl_hasil"`
	JamHasil  *string `json:"jam_hasil"`
	Status    *string `json:"status"`
}

// CreateRadiologyResultRequest represents the create radiology result body
type CreateRadiologyResultRequest struct {
	TglPeriksa    string                `json:"tgl_periksa" binding:"required"` // Format: YYYY-MM-DD
	Jam           string                `json:"jam" binding:"required"`         // Format: HH:MM:SS
	KdJenisPrw    string                `json:"kd_jenis_prw" binding:"required"`
	NIP           string                `json:"nip"`
	DokterPerujuk string                `json:"dokter_perujuk"`
	KdDokter      string                `json:"kd_dokter"`
	BagianRS      float64               `json:"bagian_rs"`
	BHP           float64               `json:"bhp"`
	Biaya         float64               `json:"biaya"`
	Status        string                `json:"status"` // Ralan/Ranap
	Hasil         string                `json:"hasil"`  // Radiologist's findings
	Images        []RadiologyImageInput `json:"images"`
}

// RadiologyImageInput represents radiology image input
type RadiologyImageInput struct {
	Gambar     string `json:"gambar" binding:"required"`
	Keterangan string `json:"keterangan"`
}

// UpdateRadiologyFindingRequest represents the update finding body
type UpdateRadiologyFindingRequest struct {
	Hasil *string `json:"hasil"`
}

// RadiologyListQuery represents query parameters for listing radiology requests
type RadiologyListQuery struct {
	Page    int    `form:"page,default=1"`
	PerPage int    `form:"perPage,default=10"`
	NoRawat string `form:"no_rawat"`
	TglFrom string `form:"tgl_from"`
	TglTo   string `form:"tgl_to"`
	Status  string `form:"status"`
}

// RadiologyResultListQuery represents query parameters for listing radiology results
type RadiologyResultListQuery struct {
	Page    int    `form:"page,default=1"`
	PerPage int    `form:"perPage,default=10"`
	NoRawat string `form:"no_rawat"`
	TglFrom string `form:"tgl_from"`
	TglTo   string `form:"tgl_to"`
}

// ListRadiologyRequests handles listing radiology requests with pagination
// @Summary List radiology requests
// @Description List radiology requests (permintaan_radiologi) with pagination and filters
// @Tags radiology
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param no_rawat query string false "Filter by visit number"
// @Param tgl_from query string false "Filter from date (YYYY-MM-DD)"
// @Param tgl_to query string false "Filter to date (YYYY-MM-DD)"
// @Param status query string false "Filter by status (Belum, Siap, Selesai)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.RadiologyRequest}
// @Router /api/v1/radiology/requests [get]
func (h *RadiologyHandler) ListRadiologyRequests(c *gin.Context) {
	var query RadiologyListQuery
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

	requests, total, err := h.radiologyService.ListRadiologyRequests(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.NoRawat,
		query.TglFrom,
		query.TglTo,
		query.Status,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch radiology requests", "FETCH_ERROR")
		return
	}

	util.Paginated(c, requests, query.Page, query.PerPage, int(total))
}

// CreateRadiologyRequest handles creating a new radiology request
// @Summary Create radiology request
// @Description Create a new radiology request (permintaan_radiologi)
// @Tags radiology
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateRadiologyRequestRequest true "Radiology request data"
// @Success 201 {object} util.Response{data=model.RadiologyRequest}
// @Failure 400 {object} util.Response
// @Failure 409 {object} util.Response
// @Router /api/v1/radiology/requests [post]
func (h *RadiologyHandler) CreateRadiologyRequest(c *gin.Context) {
	var req CreateRadiologyRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	request := &model.RadiologyRequest{
		NoOrder:       req.NoOrder,
		NoRawat:       req.NoRawat,
		TglPermintaan: req.TglPermintaan,
		JamPermintaan: req.JamPermintaan,
		DokterPerujuk: req.DokterPerujuk,
		NIP:           req.NIP,
		Status:        "Belum",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Convert examination items
	var examItems []model.RadiologyExamItem
	for _, e := range req.Examinations {
		status := e.Status
		if status == "" {
			status = "Ralan"
		}
		examItems = append(examItems, model.RadiologyExamItem{
			NoOrder:    req.NoOrder,
			KdJenisPrw: e.KdJenisPrw,
			Status:     status,
		})
	}

	if err := h.radiologyService.CreateRadiologyRequest(c.Request.Context(), request, examItems); err != nil {
		if err == service.ErrRadiologyRequestAlreadyExists {
			util.Error(c, http.StatusConflict, "Radiology request already exists", "REQUEST_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create radiology request: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    request,
		Message: "Radiology request created successfully",
	})
}

// GetRadiologyRequest handles retrieving a radiology request by order number
// @Summary Get radiology request
// @Description Get radiology request (permintaan_radiologi) by order number (no_order)
// @Tags radiology
// @Produce json
// @Security BearerAuth
// @Param noOrder path string true "Order Number (no_order)"
// @Success 200 {object} util.Response{data=model.RadiologyRequest}
// @Failure 404 {object} util.Response
// @Router /api/v1/radiology/requests/{noOrder} [get]
func (h *RadiologyHandler) GetRadiologyRequest(c *gin.Context) {
	noOrder := c.Param("noOrder")
	if noOrder == "" {
		util.Error(c, http.StatusBadRequest, "Order number is required", "INVALID_ID")
		return
	}

	request, err := h.radiologyService.GetRadiologyRequest(c.Request.Context(), noOrder)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Radiology request not found", "REQUEST_NOT_FOUND")
		return
	}

	// Get detailed info
	details, _ := h.radiologyService.GetRadiologyRequestWithDetails(c.Request.Context(), request.NoRawat)

	util.Success(c, gin.H{
		"request": request,
		"details": details,
	})
}

// UpdateRadiologyRequest handles updating a radiology request
// @Summary Update radiology request
// @Description Update radiology request (permintaan_radiologi) status, sample, and result times
// @Tags radiology
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noOrder path string true "Order Number"
// @Param request body UpdateRadiologyRequestRequest true "Radiology request data"
// @Success 200 {object} util.Response{data=model.RadiologyRequest}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/radiology/requests/{noOrder} [put]
func (h *RadiologyHandler) UpdateRadiologyRequest(c *gin.Context) {
	noOrder := c.Param("noOrder")
	if noOrder == "" {
		util.Error(c, http.StatusBadRequest, "Order number is required", "INVALID_ID")
		return
	}

	// Get existing request
	request, err := h.radiologyService.GetRadiologyRequest(c.Request.Context(), noOrder)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Radiology request not found", "REQUEST_NOT_FOUND")
		return
	}

	var req UpdateRadiologyRequestRequest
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

	if err := h.radiologyService.UpdateRadiologyRequest(c.Request.Context(), request); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update radiology request: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, request)
}

// DeleteRadiologyRequest handles deleting a radiology request
// @Summary Delete radiology request
// @Description Delete radiology request by order number
// @Tags radiology
// @Produce json
// @Security BearerAuth
// @Param noOrder path string true "Order Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/radiology/requests/{noOrder} [delete]
func (h *RadiologyHandler) DeleteRadiologyRequest(c *gin.Context) {
	noOrder := c.Param("noOrder")
	if noOrder == "" {
		util.Error(c, http.StatusBadRequest, "Order number is required", "INVALID_ID")
		return
	}

	if err := h.radiologyService.DeleteRadiologyRequest(c.Request.Context(), noOrder); err != nil {
		if err == service.ErrRadiologyRequestNotFound {
			util.Error(c, http.StatusNotFound, "Radiology request not found", "REQUEST_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete radiology request", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Radiology request deleted successfully",
	})
}

// AddRadiologyResult handles adding results to a radiology request
// @Summary Add radiology result
// @Description Add radiology result (periksa_radiologi) to a radiology request
// @Tags radiology
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noOrder path string true "Order Number"
// @Param request body CreateRadiologyResultRequest true "Radiology result data"
// @Success 201 {object} util.Response{data=model.RadiologyResult}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/radiology/requests/{noOrder}/results [post]
func (h *RadiologyHandler) AddRadiologyResult(c *gin.Context) {
	noOrder := c.Param("noOrder")
	if noOrder == "" {
		util.Error(c, http.StatusBadRequest, "Order number is required", "INVALID_ID")
		return
	}

	// Get radiology request to obtain no_rawat
	request, err := h.radiologyService.GetRadiologyRequest(c.Request.Context(), noOrder)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Radiology request not found", "REQUEST_NOT_FOUND")
		return
	}

	var req CreateRadiologyResultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	result := &model.RadiologyResult{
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

	// Create finding if hasil provided
	var finding *model.RadiologyFinding
	if req.Hasil != "" {
		finding = &model.RadiologyFinding{
			Hasil: req.Hasil,
		}
	}

	// Convert images
	var images []model.RadiologyImage
	for _, img := range req.Images {
		images = append(images, model.RadiologyImage{
			Gambar:     img.Gambar,
			Keterangan: img.Keterangan,
		})
	}

	if err := h.radiologyService.CreateRadiologyResult(c.Request.Context(), result, finding, images); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to create radiology result: "+err.Error(), "CREATE_ERROR")
		return
	}

	// Update radiology request status to indicate results added
	now := time.Now()
	request.TglHasil = now.Format("2006-01-02")
	request.JamHasil = now.Format("15:04:05")
	if request.Status == "Belum" || request.Status == "Siap" {
		request.Status = "Selesai"
	}
	_ = h.radiologyService.UpdateRadiologyRequest(c.Request.Context(), request)

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    result,
		Message: "Radiology result added successfully",
	})
}

// ListRadiologyResults handles listing radiology results with pagination
// @Summary List radiology results
// @Description List radiology results (periksa_radiologi) with pagination and filters
// @Tags radiology
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param no_rawat query string false "Filter by visit number"
// @Param tgl_from query string false "Filter from date (YYYY-MM-DD)"
// @Param tgl_to query string false "Filter to date (YYYY-MM-DD)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.RadiologyResult}
// @Router /api/v1/radiology/results [get]
func (h *RadiologyHandler) ListRadiologyResults(c *gin.Context) {
	var query RadiologyResultListQuery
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

	results, total, err := h.radiologyService.ListRadiologyResults(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.NoRawat,
		query.TglFrom,
		query.TglTo,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch radiology results", "FETCH_ERROR")
		return
	}

	util.Paginated(c, results, query.Page, query.PerPage, int(total))
}

// GetRadiologyResults handles getting radiology results by visit number
// @Summary Get radiology results by visit
// @Description Get radiology results (periksa_radiologi) with images and findings by visit number (no_rawat)
// @Tags radiology
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number (no_rawat)"
// @Success 200 {object} util.Response{data=[]model.RadiologyResultWithImages}
// @Failure 404 {object} util.Response
// @Router /api/v1/radiology/results/{noRawat} [get]
func (h *RadiologyHandler) GetRadiologyResults(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	results, err := h.radiologyService.GetRadiologyResultsWithDetails(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch radiology results", "FETCH_ERROR")
		return
	}

	util.Success(c, results)
}

// SearchRadiologyServiceTypes handles searching radiology service types
// @Summary Search radiology service types
// @Description Search radiology service types (jns_perawatan_radiologi) by name or code
// @Tags radiology
// @Produce json
// @Security BearerAuth
// @Param q query string true "Search query"
// @Param limit query int false "Limit results" default(20)
// @Success 200 {object} util.Response{data=[]model.RadiologyServiceType}
// @Failure 400 {object} util.Response
// @Router /api/v1/radiology/services/search [get]
func (h *RadiologyHandler) SearchRadiologyServiceTypes(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		util.Error(c, http.StatusBadRequest, "Search query is required", "INVALID_QUERY")
		return
	}

	limit := 20
	if l := c.Query("limit"); l != "" {
		_ = l // Ignore parse errors
	}

	serviceTypes, err := h.radiologyService.SearchRadiologyServiceTypes(c.Request.Context(), query, limit)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to search radiology service types", "SEARCH_ERROR")
		return
	}

	util.Success(c, serviceTypes)
}

// GetRadiologyServiceTypes handles listing all radiology service types
// @Summary Get radiology service types
// @Description Get all active radiology service types (jns_perawatan_radiologi)
// @Tags radiology
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]model.RadiologyServiceType}
// @Router /api/v1/radiology/services [get]
func (h *RadiologyHandler) GetRadiologyServiceTypes(c *gin.Context) {
	serviceTypes, err := h.radiologyService.GetAllRadiologyServiceTypes(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch radiology service types", "FETCH_ERROR")
		return
	}

	util.Success(c, serviceTypes)
}
