// Package siranap provides SIRANAP (Sistem Informasi Rawat Inap) integration handlers for mLITE API
package siranap

import (
	"net/http"

	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// Handler handles SIRANAP integration requests
// This module provides bridging to SIRANAP external hospital bed info service
type Handler struct {
	// Future: SIRANAP API client connection
	baseURL string
	apiKey  string
}

// NewHandler creates a new SIRANAP module handler
func NewHandler(baseURL, apiKey string) *Handler {
	return &Handler{
		baseURL: baseURL,
		apiKey:  apiKey,
	}
}

// RumahSakit represents hospital information
type RumahSakit struct {
	KodeRS      string `json:"kode_rs"`
	NamaRS      string `json:"nama_rs"`
	Alamat      string `json:"alamat"`
	Telepon     string `json:"telepon"`
	Kota        string `json:"kota"`
	Provinsi    string `json:"provinsi"`
	JenisRS     string `json:"jenis_rs"`
	KelasRS     string `json:"kelas_rs"`
	StatusAktif string `json:"status_aktif"`
}

// BedAvailability represents bed availability information
type BedAvailability struct {
	KodeRS     string `json:"kode_rs"`
	NamaRS     string `json:"nama_rs"`
	Kelas      string `json:"kelas"`
	TotalBed   int    `json:"total_bed"`
	Tersedia   int    `json:"tersedia"`
	Terisi     int    `json:"terisi"`
	LastUpdate string `json:"last_update"`
}

// BedDetail represents detailed bed information
type BedDetail struct {
	KodeRS    string         `json:"kode_rs"`
	NamaRS    string         `json:"nama_rs"`
	Kelas     string         `json:"kelas"`
	RuangList []RuangBedInfo `json:"ruang_list"`
}

// RuangBedInfo represents room bed information
type RuangBedInfo struct {
	KodeRuang  string `json:"kode_ruang"`
	NamaRuang  string `json:"nama_ruang"`
	Kapasitas  int    `json:"kapasitas"`
	Tersedia   int    `json:"tersedia"`
	Terisi     int    `json:"terisi"`
	LastUpdate string `json:"last_update"`
}

// RujukanResponse represents referral hospital response
type RujukanResponse struct {
	KodeRSRujuk  string `json:"kode_rs_rujuk"`
	NamaRSRujuk  string `json:"nama_rs_rujuk"`
	Kelas        string `json:"kelas"`
	ICD10        string `json:"icd_10"`
	NamaDiagnosa string `json:"nama_diagnosa"`
}

// GetBedAvailability handles retrieving bed availability from SIRANAP
// @Summary Get bed availability
// @Description Get hospital bed availability from SIRANAP
// @Tags siranap
// @Produce json
// @Security BearerAuth
// @Param kodeRS query string false "Hospital code filter"
// @Param kelas query string false "Bed class filter"
// @Param provinsi query string false "Province filter"
// @Param kabKota query string false "City/district filter"
// @Success 200 {object} util.Response{data=[]BedAvailability}
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/siranap/beds [get]
func (h *Handler) GetBedAvailability(c *gin.Context) {
	kodeRS := c.Query("kodeRS")
	kelas := c.Query("kelas")
	provinsi := c.Query("provinsi")
	kabKota := c.Query("kabKota")

	// TODO: Implement actual SIRANAP API call
	_ = kodeRS
	_ = kelas
	_ = provinsi
	_ = kabKota

	response := []BedAvailability{
		{
			KodeRS:     "RS001",
			NamaRS:     "Stub Hospital - SIRANAP Not Connected",
			Kelas:      "KELAS_III",
			TotalBed:   100,
			Tersedia:   50,
			Terisi:     50,
			LastUpdate: "2026-04-19 06:00:00",
		},
	}

	util.Success(c, response)
}

// GetBedDetail handles retrieving detailed bed information from SIRANAP
// @Summary Get bed detail
// @Description Get detailed bed information for a specific hospital
// @Tags siranap
// @Produce json
// @Security BearerAuth
// @Param kodeRS path string true "Hospital Code"
// @Success 200 {object} util.Response{data=BedDetail}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/siranap/beds/{kodeRS} [get]
func (h *Handler) GetBedDetail(c *gin.Context) {
	kodeRS := c.Param("kodeRS")

	if kodeRS == "" {
		util.Error(c, http.StatusBadRequest, "Hospital code is required", "INVALID_ID")
		return
	}

	// TODO: Implement actual SIRANAP API call
	response := BedDetail{
		KodeRS: kodeRS,
		NamaRS: "Stub Hospital - SIRANAP Not Connected",
		Kelas:  "KELAS_III",
		RuangList: []RuangBedInfo{
			{
				KodeRuang:  "R001",
				NamaRuang:  "Ruang Melati",
				Kapasitas:  10,
				Tersedia:   5,
				Terisi:     5,
				LastUpdate: "2026-04-19 06:00:00",
			},
		},
	}

	util.Success(c, response)
}

// GetHospitalList handles retrieving hospital list from SIRANAP
// @Summary Get hospital list
// @Description Get list of hospitals from SIRANAP
// @Tags siranap
// @Produce json
// @Security BearerAuth
// @Param provinsi query string false "Province filter"
// @Param kabKota query string false "City/district filter"
// @Param jenis query string false "Hospital type filter"
// @Param kelas query string false "Hospital class filter"
// @Success 200 {object} util.Response{data=[]RumahSakit}
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/siranap/hospitals [get]
func (h *Handler) GetHospitalList(c *gin.Context) {
	provinsi := c.Query("provinsi")
	kabKota := c.Query("kabKota")
	jenis := c.Query("jenis")
	kelas := c.Query("kelas")

	// TODO: Implement actual SIRANAP API call
	_ = provinsi
	_ = kabKota
	_ = jenis
	_ = kelas

	response := []RumahSakit{
		{
			KodeRS:      "RS001",
			NamaRS:      "Stub Hospital - SIRANAP Not Connected",
			Alamat:      "Jl. Stub No. 1",
			Telepon:     "021-12345678",
			Kota:        "Jakarta",
			Provinsi:    "DKI Jakarta",
			JenisRS:     "RSU",
			KelasRS:     "B",
			StatusAktif: "Aktif",
		},
	}

	util.Success(c, response)
}

// GetRujukanList handles retrieving referral hospitals from SIRANAP
// @Summary Get referral hospitals
// @Description Get list of hospitals that accept referrals from SIRANAP
// @Tags siranap
// @Produce json
// @Security BearerAuth
// @Param icd10 query string false "ICD-10 code filter"
// @Param provinsi query string false "Province filter"
// @Param kelas query string false "Hospital class filter"
// @Success 200 {object} util.Response{data=[]RujukanResponse}
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/siranap/rujukan [get]
func (h *Handler) GetRujukanList(c *gin.Context) {
	icd10 := c.Query("icd10")
	provinsi := c.Query("provinsi")
	kelas := c.Query("kelas")

	// TODO: Implement actual SIRANAP API call
	_ = icd10
	_ = provinsi
	_ = kelas

	response := []RujukanResponse{
		{
			KodeRSRujuk:  "RS002",
			NamaRSRujuk:  "Stub Referral Hospital - SIRANAP Not Connected",
			Kelas:        "A",
			ICD10:        icd10,
			NamaDiagnosa: "Stub Diagnosis",
		},
	}

	util.Success(c, response)
}

// UpdateBedAvailability handles updating bed availability to SIRANAP
// @Summary Update bed availability
// @Description Update hospital bed availability to SIRANAP
// @Tags siranap
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body BedAvailability true "Bed availability data"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/siranap/beds [put]
func (h *Handler) UpdateBedAvailability(c *gin.Context) {
	var req BedAvailability
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// TODO: Implement actual SIRANAP API call

	util.Success(c, gin.H{
		"message":   "Bed availability updated successfully (stub)",
		"kode_rs":   req.KodeRS,
		"kelas":     req.Kelas,
		"total_bed": req.TotalBed,
		"tersedia":  req.Tersedia,
	})
}

// GetStatus handles checking SIRANAP API connection status
// @Summary Get SIRANAP status
// @Description Check SIRANAP API connection status
// @Tags siranap
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Router /api/v1/modules/siranap/status [get]
func (h *Handler) GetStatus(c *gin.Context) {
	// TODO: Implement actual SIRANAP API connectivity check
	status := map[string]interface{}{
		"status":   "disconnected",
		"base_url": h.baseURL,
		"message":  "SIRANAP API not configured - stub mode",
	}

	util.Success(c, status)
}
