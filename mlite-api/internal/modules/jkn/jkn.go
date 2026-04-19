// Package jkn provides JKN (Jaminan Kesehatan Nasional) integration handlers for mLITE API
package jkn

import (
	"net/http"

	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// Handler handles JKN integration requests
// This module provides bridging to JKN/Mobile JKN external services
type Handler struct {
	// Future: JKN API client connection
	baseURL string
	apiKey  string
}

// NewHandler creates a new JKN module handler
func NewHandler(baseURL, apiKey string) *Handler {
	return &Handler{
		baseURL: baseURL,
		apiKey:  apiKey,
	}
}

// AntreanResponse represents JKN queue response
type AntreanResponse struct {
	NoAntrean     string `json:"no_antrean"`
	NamaPoli      string `json:"nama_poli"`
	KodePoli      string `json:"kode_poli"`
	Tanggal       string `json:"tanggal"`
	JamPraktek    string `json:"jam_praktek"`
	KodeDokter    string `json:"kode_dokter"`
	NamaDokter    string `json:"nama_dokter"`
	EstimasiWaktu string `json:"estimasi_waktu"`
	Status        string `json:"status"`
}

// AntreanAddRequest represents queue addition request
type AntreanAddRequest struct {
	KodePoli   string `json:"kode_poli" binding:"required"`
	KodeDokter string `json:"kode_dokter" binding:"required"`
	Tanggal    string `json:"tanggal" binding:"required"`
	JamPraktek string `json:"jam_praktek" binding:"required"`
	NoKartu    string `json:"no_kartu" binding:"required"`
	Nama       string `json:"nama" binding:"required"`
	NoTelp     string `json:"no_telp" binding:"required"`
}

// AntreanAddResponse represents queue addition response
type AntreanAddResponse struct {
	NoAntrean        string `json:"no_antrean"`
	NoKartu          string `json:"no_kartu"`
	Nama             string `json:"nama"`
	KodePoli         string `json:"kode_poli"`
	NamaPoli         string `json:"nama_poli"`
	Tanggal          string `json:"tanggal"`
	EstimasiDilayani string `json:"estimasi_dilayani"`
	JamPraktek       string `json:"jam_praktek"`
}

// JadwalDokterResponse represents doctor schedule response
type JadwalDokterResponse struct {
	KodePoli   string       `json:"kode_poli"`
	NamaPoli   string       `json:"nama_poli"`
	KodeDokter string       `json:"kode_dokter"`
	NamaDokter string       `json:"nama_dokter"`
	Jadwal     []JadwalItem `json:"jadwal"`
}

// JadwalItem represents a schedule item
type JadwalItem struct {
	Hari       string `json:"hari"`
	JamMulai   string `json:"jam_mulai"`
	JamSelesai string `json:"jam_selesai"`
	Kapasitas  int    `json:"kapasitas"`
	Tersedia   int    `json:"tersedia"`
}

// AddAntrean handles adding patient to queue via JKN API
// @Summary Add queue (Antrean)
// @Description Add patient to queue through JKN API
// @Tags jkn
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body AntreanAddRequest true "Queue data"
// @Success 201 {object} util.Response{data=AntreanAddResponse}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/jkn/antrean [post]
func (h *Handler) AddAntrean(c *gin.Context) {
	var req AntreanAddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// TODO: Implement actual JKN API call
	response := AntreanAddResponse{
		NoAntrean:        "A001",
		NoKartu:          req.NoKartu,
		Nama:             req.Nama,
		KodePoli:         req.KodePoli,
		NamaPoli:         "Stub - JKN API Not Connected",
		Tanggal:          req.Tanggal,
		EstimasiDilayani: "08:30",
		JamPraktek:       req.JamPraktek,
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    response,
		Message: "Queue added successfully (stub)",
	})
}

// CancelAntrean handles cancelling queue via JKN API
// @Summary Cancel queue (Antrean)
// @Description Cancel patient queue through JKN API
// @Tags jkn
// @Produce json
// @Security BearerAuth
// @Param noAntrean path string true "Queue Number"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/jkn/antrean/{noAntrean} [delete]
func (h *Handler) CancelAntrean(c *gin.Context) {
	noAntrean := c.Param("noAntrean")

	if noAntrean == "" {
		util.Error(c, http.StatusBadRequest, "Queue number is required", "INVALID_ID")
		return
	}

	// TODO: Implement actual JKN API call

	util.Success(c, gin.H{
		"message":    "Queue cancelled successfully (stub)",
		"no_antrean": noAntrean,
	})
}

// GetAntreanStatus handles retrieving queue status via JKN API
// @Summary Get queue status
// @Description Get patient queue status through JKN API
// @Tags jkn
// @Produce json
// @Security BearerAuth
// @Param noAntrean path string true "Queue Number"
// @Success 200 {object} util.Response{data=AntreanResponse}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/jkn/antrean/{noAntrean} [get]
func (h *Handler) GetAntreanStatus(c *gin.Context) {
	noAntrean := c.Param("noAntrean")

	if noAntrean == "" {
		util.Error(c, http.StatusBadRequest, "Queue number is required", "INVALID_ID")
		return
	}

	// TODO: Implement actual JKN API call
	response := AntreanResponse{
		NoAntrean: noAntrean,
		NamaPoli:  "Stub - JKN API Not Connected",
		KodePoli:  "POL001",
		Status:    "active",
	}

	util.Success(c, response)
}

// GetJadwalDokter handles retrieving doctor schedule via JKN API
// @Summary Get doctor schedule
// @Description Get doctor schedule through JKN API
// @Tags jkn
// @Produce json
// @Security BearerAuth
// @Param kdPoli query string false "Polyclinic code"
// @Param kdDokter query string false "Doctor code"
// @Param tanggal query string false "Date (YYYY-MM-DD)"
// @Success 200 {object} util.Response{data=[]JadwalDokterResponse}
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/jkn/jadwal-dokter [get]
func (h *Handler) GetJadwalDokter(c *gin.Context) {
	kdPoli := c.Query("kdPoli")
	kdDokter := c.Query("kdDokter")
	_ = c.Query("tanggal") // tanggal for future use

	// TODO: Implement actual JKN API call
	response := []JadwalDokterResponse{
		{
			KodePoli:   kdPoli,
			NamaPoli:   "Stub - JKN API Not Connected",
			KodeDokter: kdDokter,
			NamaDokter: "Dr. Stub",
			Jadwal: []JadwalItem{
				{
					Hari:       "Senin",
					JamMulai:   "08:00",
					JamSelesai: "12:00",
					Kapasitas:  20,
					Tersedia:   10,
				},
			},
		},
	}

	util.Success(c, response)
}

// GetRefListHandles retrieving reference list via JKN API
// @Summary Get reference list
// @Description Get reference list (poli, doctors, etc.) through JKN API
// @Tags jkn
// @Produce json
// @Security BearerAuth
// @Param type path string true "Reference type (poli, dokter, jadwal)"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/jkn/ref/{type} [get]
func (h *Handler) GetRefList(c *gin.Context) {
	refType := c.Param("type")

	if refType == "" {
		util.Error(c, http.StatusBadRequest, "Reference type is required", "INVALID_ID")
		return
	}

	// TODO: Implement actual JKN API call
	var response interface{}

	switch refType {
	case "poli":
		response = []map[string]string{
			{"kode": "POL001", "nama": "Poli Umum"},
			{"kode": "POL002", "nama": "Poli Gigi"},
		}
	case "dokter":
		response = []map[string]string{
			{"kode": "DR001", "nama": "Dr. Stub"},
			{"kode": "DR002", "nama": "Dr. Test"},
		}
	default:
		response = map[string]string{
			"message": "Stub - JKN API Not Connected",
			"type":    refType,
		}
	}

	util.Success(c, response)
}

// GetStatus handles checking JKN API connection status
// @Summary Get JKN status
// @Description Check JKN API connection status
// @Tags jkn
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Router /api/v1/modules/jkn/status [get]
func (h *Handler) GetStatus(c *gin.Context) {
	// TODO: Implement actual JKN API connectivity check
	status := map[string]interface{}{
		"status":   "disconnected",
		"base_url": h.baseURL,
		"message":  "JKN API not configured - stub mode",
	}

	util.Success(c, status)
}
