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

// MedicationHandler handles medication management requests
type MedicationHandler struct {
	medicationService *service.MedicationService
}

// NewMedicationHandler creates a new MedicationHandler instance
func NewMedicationHandler(medicationService *service.MedicationService) *MedicationHandler {
	return &MedicationHandler{
		medicationService: medicationService,
	}
}

// CreateMedicationRequest represents the create medication request body
type CreateMedicationRequest struct {
	KodeBrng    string  `json:"kode_brng" binding:"required"`
	NamaBrng    string  `json:"nama_brng" binding:"required"`
	Satuan      string  `json:"satuan"`
	Jenis       string  `json:"jenis"`
	KodeSatuan  string  `json:"kode_sat"`
	KodeJenis   string  `json:"kode_jenis"`
	Dasar       float64 `json:"dasar"`
	HBeli       float64 `json:"h_beli"`
	Ralan       float64 `json:"ralan"`
	Ranap       float64 `json:"ranap"`
	Kapasitas   float64 `json:"kapasitas"`
	Status      string  `json:"status"`
	Distributor string  `json:"distributor"`
}

// UpdateMedicationRequest represents the update medication request body
type UpdateMedicationRequest struct {
	NamaBrng    *string  `json:"nama_brng"`
	Satuan      *string  `json:"satuan"`
	Jenis       *string  `json:"jenis"`
	KodeSatuan  *string  `json:"kode_sat"`
	KodeJenis   *string  `json:"kode_jenis"`
	Dasar       *float64 `json:"dasar"`
	HBeli       *float64 `json:"h_beli"`
	Ralan       *float64 `json:"ralan"`
	Ranap       *float64 `json:"ranap"`
	Kapasitas   *float64 `json:"kapasitas"`
	Status      *string  `json:"status"`
	Distributor *string  `json:"distributor"`
}

// MedicationListQuery represents query parameters for listing medications
type MedicationListQuery struct {
	Page    int    `form:"page,default=1"`
	PerPage int    `form:"perPage,default=10"`
	Search  string `form:"search"` // Search by name or code
	Jenis   string `form:"jenis"`  // Filter by type code
}

// CreateMedication handles creating a new medication
// @Summary Create medication
// @Description Create a new medication record
// @Tags medications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateMedicationRequest true "Medication data"
// @Success 201 {object} util.Response{data=model.Medication}
// @Failure 400 {object} util.Response
// @Failure 409 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/medications [post]
func (h *MedicationHandler) CreateMedication(c *gin.Context) {
	var req CreateMedicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	medication := &model.Medication{
		KodeBrng:    req.KodeBrng,
		NamaBrng:    req.NamaBrng,
		Satuan:      req.Satuan,
		Jenis:       req.Jenis,
		KodeSatuan:  req.KodeSatuan,
		KodeJenis:   req.KodeJenis,
		Dasar:       req.Dasar,
		HBeli:       req.HBeli,
		Ralan:       req.Ralan,
		Ranap:       req.Ranap,
		Kapasitas:   req.Kapasitas,
		Status:      req.Status,
		Distributor: req.Distributor,
	}

	if err := h.medicationService.CreateMedication(c.Request.Context(), medication); err != nil {
		if err == service.ErrMedicationAlreadyExists {
			util.Error(c, http.StatusConflict, "Medication code already exists", "MEDICATION_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create medication: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    medication,
		Message: "Medication created successfully",
	})
}

// GetMedication handles retrieving a medication by code
// @Summary Get medication
// @Description Get medication by code
// @Tags medications
// @Produce json
// @Security BearerAuth
// @Param kode path string true "Medication Code"
// @Success 200 {object} util.Response{data=model.Medication}
// @Failure 404 {object} util.Response
// @Router /api/v1/medications/{kode} [get]
func (h *MedicationHandler) GetMedication(c *gin.Context) {
	kodeBrng := c.Param("kode")
	if kodeBrng == "" {
		util.Error(c, http.StatusBadRequest, "Medication code is required", "INVALID_ID")
		return
	}

	medication, err := h.medicationService.GetMedication(c.Request.Context(), kodeBrng)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Medication not found", "MEDICATION_NOT_FOUND")
		return
	}

	util.Success(c, medication)
}

// ListMedications handles listing medications with pagination and search
// @Summary List medications
// @Description List medications with pagination, search and filters
// @Tags medications
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param search query string false "Search term (name or code)"
// @Param jenis query string false "Medication type filter"
// @Success 200 {object} util.PaginatedResponse{data=[]model.Medication}
// @Router /api/v1/medications [get]
func (h *MedicationHandler) ListMedications(c *gin.Context) {
	var query MedicationListQuery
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

	medications, total, err := h.medicationService.ListMedications(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.Search,
		query.Jenis,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch medications", "FETCH_ERROR")
		return
	}

	util.Paginated(c, medications, query.Page, query.PerPage, int(total))
}

// UpdateMedication handles updating a medication
// @Summary Update medication
// @Description Update medication by code
// @Tags medications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param kode path string true "Medication Code"
// @Param request body UpdateMedicationRequest true "Medication data"
// @Success 200 {object} util.Response{data=model.Medication}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/medications/{kode} [put]
func (h *MedicationHandler) UpdateMedication(c *gin.Context) {
	kodeBrng := c.Param("kode")
	if kodeBrng == "" {
		util.Error(c, http.StatusBadRequest, "Medication code is required", "INVALID_ID")
		return
	}

	// Get existing medication
	medication, err := h.medicationService.GetMedication(c.Request.Context(), kodeBrng)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Medication not found", "MEDICATION_NOT_FOUND")
		return
	}

	var req UpdateMedicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update fields if provided
	if req.NamaBrng != nil {
		medication.NamaBrng = *req.NamaBrng
	}
	if req.Satuan != nil {
		medication.Satuan = *req.Satuan
	}
	if req.Jenis != nil {
		medication.Jenis = *req.Jenis
	}
	if req.KodeSatuan != nil {
		medication.KodeSatuan = *req.KodeSatuan
	}
	if req.KodeJenis != nil {
		medication.KodeJenis = *req.KodeJenis
	}
	if req.Dasar != nil {
		medication.Dasar = *req.Dasar
	}
	if req.HBeli != nil {
		medication.HBeli = *req.HBeli
	}
	if req.Ralan != nil {
		medication.Ralan = *req.Ralan
	}
	if req.Ranap != nil {
		medication.Ranap = *req.Ranap
	}
	if req.Kapasitas != nil {
		medication.Kapasitas = *req.Kapasitas
	}
	if req.Status != nil {
		medication.Status = *req.Status
	}
	if req.Distributor != nil {
		medication.Distributor = *req.Distributor
	}

	if err := h.medicationService.UpdateMedication(c.Request.Context(), medication); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update medication: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, medication)
}

// DeleteMedication handles deleting a medication (soft delete)
// @Summary Delete medication
// @Description Soft delete medication by code
// @Tags medications
// @Produce json
// @Security BearerAuth
// @Param kode path string true "Medication Code"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/medications/{kode} [delete]
func (h *MedicationHandler) DeleteMedication(c *gin.Context) {
	kodeBrng := c.Param("kode")
	if kodeBrng == "" {
		util.Error(c, http.StatusBadRequest, "Medication code is required", "INVALID_ID")
		return
	}

	if err := h.medicationService.DeleteMedication(c.Request.Context(), kodeBrng); err != nil {
		if err == service.ErrMedicationNotFound {
			util.Error(c, http.StatusNotFound, "Medication not found", "MEDICATION_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete medication", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Medication deleted successfully",
	})
}

// GetMedicationRules handles retrieving dosing rules for a visit
// @Summary Get medication dosing rules
// @Description Get dosing rules for medications prescribed in a visit
// @Tags medications
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response{data=[]model.MedicationRule}
// @Failure 404 {object} util.Response
// @Router /api/v1/medications/{noRawat}/rules [get]
func (h *MedicationHandler) GetMedicationRules(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	rules, err := h.medicationService.GetMedicationRules(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch medication rules", "FETCH_ERROR")
		return
	}

	util.Success(c, rules)
}

// SearchMedications handles searching medications by name or code
// @Summary Search medications
// @Description Search medications by name or code (autocomplete)
// @Tags medications
// @Produce json
// @Security BearerAuth
// @Param q query string true "Search query"
// @Param limit query int false "Maximum results" default(10)
// @Success 200 {object} util.Response{data=[]model.Medication}
// @Router /api/v1/medications/search [get]
func (h *MedicationHandler) SearchMedications(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		util.Error(c, http.StatusBadRequest, "Search query is required", "INVALID_QUERY")
		return
	}

	limitStr := c.Query("limit")
	limit := parseIntDefault(limitStr, 10)

	medications, err := h.medicationService.SearchMedications(c.Request.Context(), query, limit)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to search medications", "SEARCH_ERROR")
		return
	}

	util.Success(c, medications)
}

// GetMasterDosingRules handles retrieving master dosing templates
// @Summary Get master dosing rules
// @Description Get all master dosing instruction templates
// @Tags medications
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]model.MasterMedicationRule}
// @Router /api/v1/medications/dosing-rules [get]
func (h *MedicationHandler) GetMasterDosingRules(c *gin.Context) {
	rules, err := h.medicationService.GetMasterDosingRules(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch dosing rules", "FETCH_ERROR")
		return
	}

	util.Success(c, rules)
}

// SearchMasterDosingRules handles searching master dosing templates
// @Summary Search master dosing rules
// @Description Search master dosing instruction templates
// @Tags medications
// @Produce json
// @Security BearerAuth
// @Param q query string true "Search query"
// @Success 200 {object} util.Response{data=[]model.MasterMedicationRule}
// @Router /api/v1/medications/dosing-rules/search [get]
func (h *MedicationHandler) SearchMasterDosingRules(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		util.Error(c, http.StatusBadRequest, "Search query is required", "INVALID_QUERY")
		return
	}

	rules, err := h.medicationService.SearchMasterDosingRules(c.Request.Context(), query, 10)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to search dosing rules", "SEARCH_ERROR")
		return
	}

	util.Success(c, rules)
}

// GetMedicationUnits handles retrieving all medication units
// @Summary Get medication units
// @Description Get all medication unit of measurements
// @Tags medications
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]model.MedicationUnit}
// @Router /api/v1/medications/units [get]
func (h *MedicationHandler) GetMedicationUnits(c *gin.Context) {
	units, err := h.medicationService.GetMedicationUnits(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch medication units", "FETCH_ERROR")
		return
	}

	util.Success(c, units)
}

// GetMedicationTypes handles retrieving all medication types
// @Summary Get medication types
// @Description Get all medication types/categories
// @Tags medications
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]model.MedicationType}
// @Router /api/v1/medications/types [get]
func (h *MedicationHandler) GetMedicationTypes(c *gin.Context) {
	types, err := h.medicationService.GetMedicationTypes(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch medication types", "FETCH_ERROR")
		return
	}

	util.Success(c, types)
}

// parseIntDefault parses a string to int with a default value
func parseIntDefault(s string, def int) int {
	result, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return result
}
