// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// OutpatientHandler handles outpatient management requests
type OutpatientHandler struct {
	outpatientService *service.OutpatientService
}

// NewOutpatientHandler creates a new OutpatientHandler instance
func NewOutpatientHandler(outpatientService *service.OutpatientService) *OutpatientHandler {
	return &OutpatientHandler{
		outpatientService: outpatientService,
	}
}

// CreateOutpatientRecordRequest represents the create outpatient record request body
type CreateOutpatientRecordRequest struct {
	NoRawat      string `json:"no_rawat" binding:"required"`
	TglPerawatan string `json:"tgl_perawatan" binding:"required"` // Format: YYYY-MM-DD
	JamRawat     string `json:"jam_rawat" binding:"required"`     // Format: HH:MM:SS
	SuhuTubuh    string `json:"suhu_tubuh"`
	Tensi        string `json:"tensi" binding:"required"` // Blood pressure
	Nadi         string `json:"nadi"`
	Respirasi    string `json:"respirasi"`
	Tinggi       string `json:"tinggi"`
	Berat        string `json:"berat"`
	Spo2         string `json:"spo2"`
	GCS          string `json:"gcs"`
	Kesadaran    string `json:"kesadaran"`
	Keluhan      string `json:"keluhan"`     // Subjective
	Pemeriksaan  string `json:"pemeriksaan"` // Objective
	Alergi       string `json:"alergi"`
	LingkarPerut string `json:"lingkar_perut"`
	RTL          string `json:"rtl"` // Assessment
	Penilaian    string `json:"penilaian"`
	Instruksi    string `json:"instruksi"` // Plan
	Evaluasi     string `json:"evaluasi"`
	NIP          string `json:"nip" binding:"required"` // Staff ID
}

// UpdateOutpatientRecordRequest represents the update outpatient record request body
type UpdateOutpatientRecordRequest struct {
	SuhuTubuh    *string `json:"suhu_tubuh"`
	Tensi        *string `json:"tensi"`
	Nadi         *string `json:"nadi"`
	Respirasi    *string `json:"respirasi"`
	Tinggi       *string `json:"tinggi"`
	Berat        *string `json:"berat"`
	Spo2         *string `json:"spo2"`
	GCS          *string `json:"gcs"`
	Kesadaran    *string `json:"kesadaran"`
	Keluhan      *string `json:"keluhan"`
	Pemeriksaan  *string `json:"pemeriksaan"`
	Alergi       *string `json:"alergi"`
	LingkarPerut *string `json:"lingkar_perut"`
	RTL          *string `json:"rtl"`
	Penilaian    *string `json:"penilaian"`
	Instruksi    *string `json:"instruksi"`
	Evaluasi     *string `json:"evaluasi"`
}

// CreateDiagnosisRequest represents the create diagnosis request body
type CreateDiagnosisRequest struct {
	NoRawat    string `json:"no_rawat" binding:"required"`
	KdPenyakit string `json:"kd_penyakit" binding:"required"`
	Prioritas  int    `json:"prioritas"`
	Status     string `json:"status"`
}

// CreateProcedureRequest represents the create procedure request body
type CreateProcedureRequest struct {
	NoRawat   string `json:"no_rawat" binding:"required"`
	Kode      string `json:"kode" binding:"required"`
	Prioritas int    `json:"prioritas"`
	Status    string `json:"status"`
}

// OutpatientListQuery represents query parameters for listing outpatient records
type OutpatientListQuery struct {
	Page    int    `form:"page,default=1"`
	PerPage int    `form:"perPage,default=10"`
	NoRawat string `form:"no_rawat"`
	TglFrom string `form:"tgl_from"`
	TglTo   string `form:"tgl_to"`
}

// GetOutpatient handles retrieving an outpatient record by visit number
// @Summary Get outpatient record
// @Description Get outpatient record (pemeriksaan_ralan) by visit number (no_rawat)
// @Tags outpatients
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number (no_rawat)"
// @Success 200 {object} util.Response{data=model.OutpatientRecordWithDetails}
// @Failure 404 {object} util.Response
// @Router /api/v1/outpatients/{noRawat} [get]
func (h *OutpatientHandler) GetOutpatient(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	record, err := h.outpatientService.GetOutpatientRecordWithDetails(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Outpatient record not found", "RECORD_NOT_FOUND")
		return
	}

	util.Success(c, record)
}

// ListOutpatients handles listing outpatient records with pagination
// @Summary List outpatient records
// @Description List outpatient records with pagination and filters
// @Tags outpatients
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param no_rawat query string false "Filter by visit number"
// @Param tgl_from query string false "Filter from date (YYYY-MM-DD)"
// @Param tgl_to query string false "Filter to date (YYYY-MM-DD)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.OutpatientRecord}
// @Router /api/v1/outpatients [get]
func (h *OutpatientHandler) ListOutpatients(c *gin.Context) {
	var query OutpatientListQuery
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

	records, total, err := h.outpatientService.ListOutpatientRecords(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.NoRawat,
		query.TglFrom,
		query.TglTo,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch outpatient records", "FETCH_ERROR")
		return
	}

	util.Paginated(c, records, query.Page, query.PerPage, int(total))
}

// CreateOutpatient handles creating a new outpatient record
// @Summary Create outpatient record
// @Description Create a new outpatient record (pemeriksaan_ralan/SOAP)
// @Tags outpatients
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateOutpatientRecordRequest true "Outpatient record data"
// @Success 201 {object} util.Response{data=model.OutpatientRecord}
// @Failure 400 {object} util.Response
// @Failure 409 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/outpatients [post]
func (h *OutpatientHandler) CreateOutpatient(c *gin.Context) {
	var req CreateOutpatientRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	record := &model.OutpatientRecord{
		NoRawat:      req.NoRawat,
		TglPerawatan: req.TglPerawatan,
		JamRawat:     req.JamRawat,
		SuhuTubuh:    req.SuhuTubuh,
		Tensi:        req.Tensi,
		Nadi:         req.Nadi,
		Respirasi:    req.Respirasi,
		Tinggi:       req.Tinggi,
		Berat:        req.Berat,
		Spo2:         req.Spo2,
		GCS:          req.GCS,
		Kesadaran:    req.Kesadaran,
		Keluhan:      req.Keluhan,
		Pemeriksaan:  req.Pemeriksaan,
		Alergi:       req.Alergi,
		LingkarPerut: req.LingkarPerut,
		RTL:          req.RTL,
		Penilaian:    req.Penilaian,
		Instruksi:    req.Instruksi,
		Evaluasi:     req.Evaluasi,
		NIP:          req.NIP,
	}

	if err := h.outpatientService.CreateOutpatientRecord(c.Request.Context(), record); err != nil {
		if err == service.ErrOutpatientRecordAlreadyExists {
			util.Error(c, http.StatusConflict, "Outpatient record already exists", "RECORD_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create outpatient record: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    record,
		Message: "Outpatient record created successfully",
	})
}

// UpdateOutpatient handles updating an outpatient record
// @Summary Update outpatient record
// @Description Update outpatient record by composite key
// @Tags outpatients
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Param request body UpdateOutpatientRecordRequest true "Outpatient record data"
// @Success 200 {object} util.Response{data=model.OutpatientRecord}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/outpatients/{noRawat} [put]
func (h *OutpatientHandler) UpdateOutpatient(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	// Query parameters for composite key
	tglPerawatan := c.Query("tgl_perawatan")
	jamRawat := c.Query("jam_rawat")

	if tglPerawatan == "" || jamRawat == "" {
		util.Error(c, http.StatusBadRequest, "tgl_perawatan and jam_rawat are required", "INVALID_PARAMS")
		return
	}

	// Get existing record
	record, err := h.outpatientService.GetOutpatientRecordByID(c.Request.Context(), noRawat, tglPerawatan, jamRawat)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Outpatient record not found", "RECORD_NOT_FOUND")
		return
	}

	var req UpdateOutpatientRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update fields if provided
	if req.SuhuTubuh != nil {
		record.SuhuTubuh = *req.SuhuTubuh
	}
	if req.Tensi != nil {
		record.Tensi = *req.Tensi
	}
	if req.Nadi != nil {
		record.Nadi = *req.Nadi
	}
	if req.Respirasi != nil {
		record.Respirasi = *req.Respirasi
	}
	if req.Tinggi != nil {
		record.Tinggi = *req.Tinggi
	}
	if req.Berat != nil {
		record.Berat = *req.Berat
	}
	if req.Spo2 != nil {
		record.Spo2 = *req.Spo2
	}
	if req.GCS != nil {
		record.GCS = *req.GCS
	}
	if req.Kesadaran != nil {
		record.Kesadaran = *req.Kesadaran
	}
	if req.Keluhan != nil {
		record.Keluhan = *req.Keluhan
	}
	if req.Pemeriksaan != nil {
		record.Pemeriksaan = *req.Pemeriksaan
	}
	if req.Alergi != nil {
		record.Alergi = *req.Alergi
	}
	if req.LingkarPerut != nil {
		record.LingkarPerut = *req.LingkarPerut
	}
	if req.RTL != nil {
		record.RTL = *req.RTL
	}
	if req.Penilaian != nil {
		record.Penilaian = *req.Penilaian
	}
	if req.Instruksi != nil {
		record.Instruksi = *req.Instruksi
	}
	if req.Evaluasi != nil {
		record.Evaluasi = *req.Evaluasi
	}

	if err := h.outpatientService.UpdateOutpatientRecord(c.Request.Context(), record); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update outpatient record: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, record)
}

// DeleteOutpatient handles deleting an outpatient record
// @Summary Delete outpatient record
// @Description Delete outpatient record by composite key
// @Tags outpatients
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Param tgl_perawatan query string true "Treatment date (YYYY-MM-DD)"
// @Param jam_rawat query string true "Treatment time (HH:MM:SS)"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/outpatients/{noRawat} [delete]
func (h *OutpatientHandler) DeleteOutpatient(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	tglPerawatan := c.Query("tgl_perawatan")
	jamRawat := c.Query("jam_rawat")

	if tglPerawatan == "" || jamRawat == "" {
		util.Error(c, http.StatusBadRequest, "tgl_perawatan and jam_rawat are required", "INVALID_PARAMS")
		return
	}

	if err := h.outpatientService.DeleteOutpatientRecord(c.Request.Context(), noRawat, tglPerawatan, jamRawat); err != nil {
		if err == service.ErrOutpatientRecordNotFound {
			util.Error(c, http.StatusNotFound, "Outpatient record not found", "RECORD_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete outpatient record", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Outpatient record deleted successfully",
	})
}

// CreateDiagnosis handles creating a new diagnosis for a visit
// @Summary Create diagnosis
// @Description Create a new diagnosis (ICD-10) for a visit
// @Tags outpatients
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateDiagnosisRequest true "Diagnosis data"
// @Success 201 {object} util.Response{data=model.Diagnosis}
// @Failure 400 {object} util.Response
// @Failure 409 {object} util.Response
// @Router /api/v1/outpatients/diagnoses [post]
func (h *OutpatientHandler) CreateDiagnosis(c *gin.Context) {
	var req CreateDiagnosisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	diagnosis := &model.Diagnosis{
		NoRawat:    req.NoRawat,
		KdPenyakit: req.KdPenyakit,
		Prioritas:  req.Prioritas,
		Status:     req.Status,
	}

	if err := h.outpatientService.CreateDiagnosis(c.Request.Context(), diagnosis); err != nil {
		if err == service.ErrDiagnosisAlreadyExists {
			util.Error(c, http.StatusConflict, "Diagnosis already exists", "DIAGNOSIS_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create diagnosis: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    diagnosis,
		Message: "Diagnosis created successfully",
	})
}

// GetDiagnoses handles retrieving diagnoses for a visit
// @Summary Get diagnoses
// @Description Get all diagnoses for a visit
// @Tags outpatients
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response{data=[]model.Diagnosis}
// @Failure 404 {object} util.Response
// @Router /api/v1/outpatients/{noRawat}/diagnoses [get]
func (h *OutpatientHandler) GetDiagnoses(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	diagnoses, err := h.outpatientService.GetDiagnoses(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch diagnoses", "FETCH_ERROR")
		return
	}

	util.Success(c, diagnoses)
}

// DeleteDiagnosis handles deleting a diagnosis
// @Summary Delete diagnosis
// @Description Delete a diagnosis from a visit
// @Tags outpatients
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Param kdPenyakit path string true "Disease Code"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/outpatients/{noRawat}/diagnoses/{kdPenyakit} [delete]
func (h *OutpatientHandler) DeleteDiagnosis(c *gin.Context) {
	noRawat := c.Param("noRawat")
	kdPenyakit := c.Param("kdPenyakit")

	if noRawat == "" || kdPenyakit == "" {
		util.Error(c, http.StatusBadRequest, "Visit number and disease code are required", "INVALID_PARAMS")
		return
	}

	if err := h.outpatientService.DeleteDiagnosis(c.Request.Context(), noRawat, kdPenyakit); err != nil {
		if err == service.ErrDiagnosisNotFound {
			util.Error(c, http.StatusNotFound, "Diagnosis not found", "DIAGNOSIS_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete diagnosis", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Diagnosis deleted successfully",
	})
}

// SearchDiseases handles searching diseases
// @Summary Search diseases
// @Description Search diseases (ICD-10) by name or code
// @Tags outpatients
// @Produce json
// @Security BearerAuth
// @Param q query string true "Search query"
// @Param limit query int false "Limit results" default(20)
// @Success 200 {object} util.Response{data=[]model.Disease}
// @Failure 400 {object} util.Response
// @Router /api/v1/outpatients/diseases/search [get]
func (h *OutpatientHandler) SearchDiseases(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		util.Error(c, http.StatusBadRequest, "Search query is required", "INVALID_QUERY")
		return
	}

	limit := 20
	if l := c.Query("limit"); l != "" {
		if _, err := c.GetQuery("limit"); err {
			_ = err // Ignore parse errors
		}
	}

	diseases, err := h.outpatientService.SearchDiseases(c.Request.Context(), query, limit)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to search diseases", "SEARCH_ERROR")
		return
	}

	util.Success(c, diseases)
}
