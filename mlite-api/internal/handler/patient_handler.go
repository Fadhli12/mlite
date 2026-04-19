// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// PatientHandler handles patient management requests
type PatientHandler struct {
	patientService *service.PatientService
}

// NewPatientHandler creates a new PatientHandler instance
func NewPatientHandler(patientService *service.PatientService) *PatientHandler {
	return &PatientHandler{
		patientService: patientService,
	}
}

// CreatePatientRequest represents the create patient request body
type CreatePatientRequest struct {
	NoRkmMedis       string `json:"no_rkm_medis"` // Auto-generated if empty
	NmPasien         string `json:"nm_pasien" binding:"required"`
	NoKTP            string `json:"no_ktp"`
	JK               string `json:"jk"` // L=Male, P=Female
	TmpLahir         string `json:"tmp_lahir"`
	TglLahir         string `json:"tgl_lahir"` // Format: YYYY-MM-DD
	NmIbu            string `json:"nm_ibu"`
	Alamat           string `json:"alamat"`
	GolDarah         string `json:"gol_darah"`
	Pekerjaan        string `json:"pekerjaan"`
	SttsNikah        string `json:"stts_nikah"`
	Agama            string `json:"agama"`
	TglDaftar        string `json:"tgl_daftar"` // Format: YYYY-MM-DD
	NoTlp            string `json:"no_tlp"`
	Pnd              string `json:"pnd"`
	Keluarga         string `json:"keluarga"`
	NamaKeluarga     string `json:"nama_keluarga"`
	KdPj             string `json:"kd_pj"`
	NoPeserta        string `json:"no_peserta"`
	KdKel            string `json:"kd_kel"`
	KdKec            string `json:"kd_kec"`
	KdKab            string `json:"kd_kab"`
	KdProp           string `json:"kd_prop"`
	PekerjaanPJ      string `json:"pekerjaanpj"`
	AlamatPJ         string `json:"alamatpj"`
	KelurahanPJ      string `json:"kelurahanpj"`
	KecamatanPJ      string `json:"kecamatanpj"`
	KabupatenPJ      string `json:"kabupatenpj"`
	PropinsiPJ       string `json:"propinsipj"`
	PerusahaanPasien string `json:"perusahaan_pasien"`
	SukuBangsa       string `json:"suku_bangsa"`
	BahasaPasien     string `json:"bahasa_pasien"`
	CacatFisik       string `json:"cacat_fisik"`
	Email            string `json:"email"`
	NIP              string `json:"nip"`
}

// UpdatePatientRequest represents the update patient request body
type UpdatePatientRequest struct {
	NmPasien         *string `json:"nm_pasien"`
	NoKTP            *string `json:"no_ktp"`
	JK               *string `json:"jk"`
	TmpLahir         *string `json:"tmp_lahir"`
	TglLahir         *string `json:"tgl_lahir"`
	NmIbu            *string `json:"nm_ibu"`
	Alamat           *string `json:"alamat"`
	GolDarah         *string `json:"gol_darah"`
	Pekerjaan        *string `json:"pekerjaan"`
	SttsNikah        *string `json:"stts_nikah"`
	Agama            *string `json:"agama"`
	NoTlp            *string `json:"no_tlp"`
	Pnd              *string `json:"pnd"`
	Keluarga         *string `json:"keluarga"`
	NamaKeluarga     *string `json:"nama_keluarga"`
	KdPj             *string `json:"kd_pj"`
	NoPeserta        *string `json:"no_peserta"`
	KdKel            *string `json:"kd_kel"`
	KdKec            *string `json:"kd_kec"`
	KdKab            *string `json:"kd_kab"`
	KdProp           *string `json:"kd_prop"`
	PekerjaanPJ      *string `json:"pekerjaanpj"`
	AlamatPJ         *string `json:"alamatpj"`
	KelurahanPJ      *string `json:"kelurahanpj"`
	KecamatanPJ      *string `json:"kecamatanpj"`
	KabupatenPJ      *string `json:"kabupatenpj"`
	PropinsiPJ       *string `json:"propinsipj"`
	PerusahaanPasien *string `json:"perusahaan_pasien"`
	SukuBangsa       *string `json:"suku_bangsa"`
	BahasaPasien     *string `json:"bahasa_pasien"`
	CacatFisik       *string `json:"cacat_fisik"`
	Email            *string `json:"email"`
	NIP              *string `json:"nip"`
}

// PatientListQuery represents query parameters for listing patients
type PatientListQuery struct {
	Page          int    `form:"page,default=1"`
	PerPage       int    `form:"perPage,default=10"`
	Search        string `form:"search"`
	KdPj          string `form:"kd_penjamin"`
	TglDaftarFrom string `form:"tgl_daftar_from"`
	TglDaftarTo   string `form:"tgl_daftar_to"`
}

// CreatePatient handles creating a new patient
// @Summary Create patient
// @Description Create a new patient record
// @Tags patients
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreatePatientRequest true "Patient data"
// @Success 201 {object} util.Response{data=model.Patient}
// @Failure 400 {object} util.Response
// @Failure 409 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/patients [post]
func (h *PatientHandler) CreatePatient(c *gin.Context) {
	var req CreatePatientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	patient := &model.Patient{
		NoRkmMedis:       req.NoRkmMedis,
		NmPasien:         req.NmPasien,
		NoKTP:            req.NoKTP,
		JK:               req.JK,
		TmpLahir:         req.TmpLahir,
		TglLahir:         req.TglLahir,
		NmIbu:            req.NmIbu,
		Alamat:           req.Alamat,
		GolDarah:         req.GolDarah,
		Pekerjaan:        req.Pekerjaan,
		SttsNikah:        req.SttsNikah,
		Agama:            req.Agama,
		TglDaftar:        req.TglDaftar,
		NoTlp:            req.NoTlp,
		Pnd:              req.Pnd,
		Keluarga:         req.Keluarga,
		NamaKeluarga:     req.NamaKeluarga,
		KdPj:             req.KdPj,
		NoPeserta:        req.NoPeserta,
		KdKel:            req.KdKel,
		KdKec:            req.KdKec,
		KdKab:            req.KdKab,
		KdProp:           req.KdProp,
		PekerjaanPJ:      req.PekerjaanPJ,
		AlamatPJ:         req.AlamatPJ,
		KelurahanPJ:      req.KelurahanPJ,
		KecamatanPJ:      req.KecamatanPJ,
		KabupatenPJ:      req.KabupatenPJ,
		PropinsiPJ:       req.PropinsiPJ,
		PerusahaanPasien: req.PerusahaanPasien,
		SukuBangsa:       req.SukuBangsa,
		BahasaPasien:     req.BahasaPasien,
		CacatFisik:       req.CacatFisik,
		Email:            req.Email,
		NIP:              req.NIP,
	}

	if err := h.patientService.CreatePatient(c.Request.Context(), patient); err != nil {
		if err == service.ErrNoRkmMedisExists {
			util.Error(c, http.StatusConflict, "Medical record number already exists", "MEDICAL_RECORD_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create patient: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    patient,
		Message: "Patient created successfully",
	})
}

// GetPatient handles retrieving a patient by medical record number
// @Summary Get patient
// @Description Get patient by medical record number
// @Tags patients
// @Produce json
// @Security BearerAuth
// @Param noRkmMedis path string true "Medical Record Number"
// @Success 200 {object} util.Response{data=model.Patient}
// @Failure 404 {object} util.Response
// @Router /api/v1/patients/{noRkmMedis} [get]
func (h *PatientHandler) GetPatient(c *gin.Context) {
	noRkmMedis := c.Param("noRkmMedis")
	if noRkmMedis == "" {
		util.Error(c, http.StatusBadRequest, "Medical record number is required", "INVALID_ID")
		return
	}

	patient, err := h.patientService.GetPatient(c.Request.Context(), noRkmMedis)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Patient not found", "PATIENT_NOT_FOUND")
		return
	}

	util.Success(c, patient)
}

// ListPatients handles listing patients with pagination and search
// @Summary List patients
// @Description List patients with pagination, search and filters
// @Tags patients
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param search query string false "Search term (name, medical record number, NIK, or address)"
// @Param kd_penjamin query string false "Payer code filter"
// @Param tgl_daftar_from query string false "Registration date from (YYYY-MM-DD)"
// @Param tgl_daftar_to query string false "Registration date to (YYYY-MM-DD)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.Patient}
// @Router /api/v1/patients [get]
func (h *PatientHandler) ListPatients(c *gin.Context) {
	var query PatientListQuery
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

	patients, total, err := h.patientService.ListPatients(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.Search,
		query.KdPj,
		query.TglDaftarFrom,
		query.TglDaftarTo,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch patients", "FETCH_ERROR")
		return
	}

	util.Paginated(c, patients, query.Page, query.PerPage, int(total))
}

// UpdatePatient handles updating a patient
// @Summary Update patient
// @Description Update patient by medical record number
// @Tags patients
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noRkmMedis path string true "Medical Record Number"
// @Param request body UpdatePatientRequest true "Patient data"
// @Success 200 {object} util.Response{data=model.Patient}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/patients/{noRkmMedis} [put]
func (h *PatientHandler) UpdatePatient(c *gin.Context) {
	noRkmMedis := c.Param("noRkmMedis")
	if noRkmMedis == "" {
		util.Error(c, http.StatusBadRequest, "Medical record number is required", "INVALID_ID")
		return
	}

	// Get existing patient
	patient, err := h.patientService.GetPatient(c.Request.Context(), noRkmMedis)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Patient not found", "PATIENT_NOT_FOUND")
		return
	}

	var req UpdatePatientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update fields if provided
	if req.NmPasien != nil {
		patient.NmPasien = *req.NmPasien
	}
	if req.NoKTP != nil {
		patient.NoKTP = *req.NoKTP
	}
	if req.JK != nil {
		patient.JK = *req.JK
	}
	if req.TmpLahir != nil {
		patient.TmpLahir = *req.TmpLahir
	}
	if req.TglLahir != nil {
		patient.TglLahir = *req.TglLahir
	}
	if req.NmIbu != nil {
		patient.NmIbu = *req.NmIbu
	}
	if req.Alamat != nil {
		patient.Alamat = *req.Alamat
	}
	if req.GolDarah != nil {
		patient.GolDarah = *req.GolDarah
	}
	if req.Pekerjaan != nil {
		patient.Pekerjaan = *req.Pekerjaan
	}
	if req.SttsNikah != nil {
		patient.SttsNikah = *req.SttsNikah
	}
	if req.Agama != nil {
		patient.Agama = *req.Agama
	}
	if req.NoTlp != nil {
		patient.NoTlp = *req.NoTlp
	}
	if req.Pnd != nil {
		patient.Pnd = *req.Pnd
	}
	if req.Keluarga != nil {
		patient.Keluarga = *req.Keluarga
	}
	if req.NamaKeluarga != nil {
		patient.NamaKeluarga = *req.NamaKeluarga
	}
	if req.KdPj != nil {
		patient.KdPj = *req.KdPj
	}
	if req.NoPeserta != nil {
		patient.NoPeserta = *req.NoPeserta
	}
	if req.KdKel != nil {
		patient.KdKel = *req.KdKel
	}
	if req.KdKec != nil {
		patient.KdKec = *req.KdKec
	}
	if req.KdKab != nil {
		patient.KdKab = *req.KdKab
	}
	if req.KdProp != nil {
		patient.KdProp = *req.KdProp
	}
	if req.PekerjaanPJ != nil {
		patient.PekerjaanPJ = *req.PekerjaanPJ
	}
	if req.AlamatPJ != nil {
		patient.AlamatPJ = *req.AlamatPJ
	}
	if req.KelurahanPJ != nil {
		patient.KelurahanPJ = *req.KelurahanPJ
	}
	if req.KecamatanPJ != nil {
		patient.KecamatanPJ = *req.KecamatanPJ
	}
	if req.KabupatenPJ != nil {
		patient.KabupatenPJ = *req.KabupatenPJ
	}
	if req.PropinsiPJ != nil {
		patient.PropinsiPJ = *req.PropinsiPJ
	}
	if req.PerusahaanPasien != nil {
		patient.PerusahaanPasien = *req.PerusahaanPasien
	}
	if req.SukuBangsa != nil {
		patient.SukuBangsa = *req.SukuBangsa
	}
	if req.BahasaPasien != nil {
		patient.BahasaPasien = *req.BahasaPasien
	}
	if req.CacatFisik != nil {
		patient.CacatFisik = *req.CacatFisik
	}
	if req.Email != nil {
		patient.Email = *req.Email
	}
	if req.NIP != nil {
		patient.NIP = *req.NIP
	}

	if err := h.patientService.UpdatePatient(c.Request.Context(), patient); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update patient: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, patient)
}

// DeletePatient handles deleting a patient (soft delete)
// @Summary Delete patient
// @Description Soft delete patient by medical record number
// @Tags patients
// @Produce json
// @Security BearerAuth
// @Param noRkmMedis path string true "Medical Record Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/patients/{noRkmMedis} [delete]
func (h *PatientHandler) DeletePatient(c *gin.Context) {
	noRkmMedis := c.Param("noRkmMedis")
	if noRkmMedis == "" {
		util.Error(c, http.StatusBadRequest, "Medical record number is required", "INVALID_ID")
		return
	}

	if err := h.patientService.DeletePatient(c.Request.Context(), noRkmMedis); err != nil {
		if err == service.ErrPatientNotFound {
			util.Error(c, http.StatusNotFound, "Patient not found", "PATIENT_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete patient", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Patient deleted successfully",
	})
}

// RestorePatient handles restoring a soft-deleted patient
// @Summary Restore patient
// @Description Restore soft-deleted patient by medical record number
// @Tags patients
// @Produce json
// @Security BearerAuth
// @Param noRkmMedis path string true "Medical Record Number"
// @Success 200 {object} util.Response{data=model.Patient}
// @Failure 404 {object} util.Response
// @Router /api/v1/patients/{noRkmMedis}/restore [post]
func (h *PatientHandler) RestorePatient(c *gin.Context) {
	noRkmMedis := c.Param("noRkmMedis")
	if noRkmMedis == "" {
		util.Error(c, http.StatusBadRequest, "Medical record number is required", "INVALID_ID")
		return
	}

	if err := h.patientService.RestorePatient(c.Request.Context(), noRkmMedis); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to restore patient", "RESTORE_ERROR")
		return
	}

	// Get the restored patient
	patient, err := h.patientService.GetPatient(c.Request.Context(), noRkmMedis)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Patient not found after restore", "PATIENT_NOT_FOUND")
		return
	}

	util.Success(c, patient)
}

// GetPatientHistory handles retrieving a patient's visit history
// @Summary Get patient visit history
// @Description Get patient visit history by medical record number
// @Tags patients
// @Produce json
// @Security BearerAuth
// @Param noRkmMedis path string true "Medical Record Number"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/patients/{noRkmMedis}/history [get]
func (h *PatientHandler) GetPatientHistory(c *gin.Context) {
	noRkmMedis := c.Param("noRkmMedis")
	if noRkmMedis == "" {
		util.Error(c, http.StatusBadRequest, "Medical record number is required", "INVALID_ID")
		return
	}

	patient, history, err := h.patientService.GetPatientWithHistory(c.Request.Context(), noRkmMedis)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Patient not found", "PATIENT_NOT_FOUND")
		return
	}

	util.Success(c, gin.H{
		"patient": patient,
		"history": history,
	})
}

// GeneratePatientID handles generating a new medical record number
// @Summary Generate medical record number
// @Description Generate a new medical record number
// @Tags patients
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Router /api/v1/patients/generate-id [post]
func (h *PatientHandler) GeneratePatientID(c *gin.Context) {
	noRkmMedis, err := h.patientService.GenerateMedicalRecordNumber(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to generate medical record number", "GENERATE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"no_rkm_medis": noRkmMedis,
	})
}
