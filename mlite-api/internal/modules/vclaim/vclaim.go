// Package vclaim provides BPJS VClaim integration handlers for mLITE API
package vclaim

import (
	"net/http"

	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// Handler handles BPJS VClaim integration requests
// This module provides bridging to BPJS VClaim external API
type Handler struct {
	// Future: VClaim API client connection
	baseURL   string
	authKey   string
	secretKey string
}

// NewHandler creates a new VClaim module handler
func NewHandler(baseURL, authKey, secretKey string) *Handler {
	return &Handler{
		baseURL:   baseURL,
		authKey:   authKey,
		secretKey: secretKey,
	}
}

// PesertaResponse represents BPJS peserta (participant) data
type PesertaResponse struct {
	Meta MetaData       `json:"meta"`
	Data *PesertaDetail `json:"response"`
}

// MetaData represents API response metadata
type MetaData struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// PesertaDetail represents participant detail information
type PesertaDetail struct {
	NoKartu       string     `json:"noKartu"`
	NoSEP         string     `json:"noSep"`
	Nama          string     `json:"nama"`
	TglLahir      string     `json:"tglLahir"`
	Kelamin       string     `json:"kelamin"`
	Alamat        string     `json:"alamat"`
	KdProvider    string     `json:"kdProvider"`
	NmProvider    string     `json:"nmProvider"`
	KdCabang      string     `json:"kdCabang"`
	NmCabang      string     `json:"nmCabang"`
	JnsPeserta    string     `json:"jnsPeserta"`
	KdJnsPeserta  string     `json:"kdJnsPeserta"`
	KlsRawat      string     `json:"klsRawat"`
	TglTMT        string     `json:"tglTMT"`
	TglTAT        string     `json:"tglTAT"`
	StatusPeserta StatusInfo `json:"statusPeserta"`
	Tanggal       string     `json:"tanggal"`
}

// StatusInfo represents participant status information
type StatusInfo struct {
	Kode       string `json:"kode"`
	Keterangan string `json:"keterangan"`
}

// RujukanResponse represents referral data from BPJS
type RujukanResponse struct {
	Meta MetaData       `json:"meta"`
	Data *RujukanDetail `json:"response"`
}

// RujukanDetail represents referral detail information
type RujukanDetail struct {
	NoRujukan       string `json:"noRujukan"`
	TglRujukan      string `json:"tglRujukan"`
	KdPpk           string `json:"kdPpk"`
	NmPpk           string `json:"nmPpk"`
	KdPpkRujukan    string `json:"kdPpkRujukan"`
	NmPpkRujukan    string `json:"nmPpkRujukan"`
	NoKartu         string `json:"noKartu"`
	Nama            string `json:"nama"`
	TglLahir        string `json:"tglLahir"`
	Kelamin         string `json:"kelamin"`
	JnsPelayanan    string `json:"jnsPelayanan"`
	DiagRujukan     string `json:"diagRujukan"`
	NamaDiagRujukan string `json:"namaDiagRujukan"`
}

// SEPResponse represents SEP response from VClaim API
type SEPResponse struct {
	Meta MetaData   `json:"meta"`
	Data *SEPDetail `json:"response"`
}

// SEPDetail represents SEP detail from VClaim
type SEPDetail struct {
	NoSep          string        `json:"noSep"`
	TglSep         string        `json:"tglSep"`
	NoRujukan      string        `json:"noRujukan"`
	KdPpkRujukan   string        `json:"kdPpkRujukan"`
	NmPpkRujukan   string        `json:"nmPpkRujukan"`
	KdPpkPelayanan string        `json:"kdPpkPelayanan"`
	NmPpkPelayanan string        `json:"nmPpkPelayanan"`
	JnsPelayanan   string        `json:"jnsPelayanan"`
	KlsRawat       string        `json:"klsRawat"`
	Peserta        PesertaDetail `json:"peserta"`
}

// GetPeserta handles retrieving participant data from VClaim API
// @Summary Get peserta (participant)
// @Description Get BPJS participant data by kartu number
// @Tags vclaim
// @Produce json
// @Security BearerAuth
// @Param noKartu path string true "BPJS Card Number"
// @Param tglSep query string false "SEP Date (YYYY-MM-DD)"
// @Success 200 {object} util.Response{data=PesertaResponse}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/vclaim/peserta/{noKartu} [get]
func (h *Handler) GetPeserta(c *gin.Context) {
	noKartu := c.Param("noKartu")
	tglSep := c.Query("tglSep")

	if noKartu == "" {
		util.Error(c, http.StatusBadRequest, "Card number is required", "INVALID_ID")
		return
	}

	// TODO: Implement actual VClaim API call
	// Response structure for stub
	response := PesertaResponse{
		Meta: MetaData{
			Code:    200,
			Message: "OK",
		},
		Data: &PesertaDetail{
			NoKartu:  noKartu,
			Nama:     "Stub - VClaim API Not Connected",
			TglLahir: tglSep,
		},
	}

	util.Success(c, response)
}

// GetRujukan handles retrieving referral from VClaim API
// @Summary Get rujukan (referral)
// @Description Get BPJS referral data by referral number
// @Tags vclaim
// @Produce json
// @Security BearerAuth
// @Param noRujukan path string true "Referral Number"
// @Success 200 {object} util.Response{data=RujukanResponse}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/vclaim/rujukan/{noRujukan} [get]
func (h *Handler) GetRujukan(c *gin.Context) {
	noRujukan := c.Param("noRujukan")

	if noRujukan == "" {
		util.Error(c, http.StatusBadRequest, "Referral number is required", "INVALID_ID")
		return
	}

	// TODO: Implement actual VClaim API call
	response := RujukanResponse{
		Meta: MetaData{
			Code:    200,
			Message: "OK",
		},
		Data: &RujukanDetail{
			NoRujukan: noRujukan,
			NmPpk:     "Stub - VClaim API Not Connected",
		},
	}

	util.Success(c, response)
}

// GetRujukanByNoKartu handles retrieving referral by card number
// @Summary Get rujukan by card number
// @Description Get BPJS referral data by participant card number
// @Tags vclaim
// @Produce json
// @Security BearerAuth
// @Param noKartu path string true "BPJS Card Number"
// @Success 200 {object} util.Response{data=RujukanResponse}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/vclaim/rujukan/kartu/{noKartu} [get]
func (h *Handler) GetRujukanByNoKartu(c *gin.Context) {
	noKartu := c.Param("noKartu")

	if noKartu == "" {
		util.Error(c, http.StatusBadRequest, "Card number is required", "INVALID_ID")
		return
	}

	// TODO: Implement actual VClaim API call
	response := RujukanResponse{
		Meta: MetaData{
			Code:    200,
			Message: "OK",
		},
		Data: &RujukanDetail{
			NoKartu: noKartu,
			NmPpk:   "Stub - VClaim API Not Connected",
		},
	}

	util.Success(c, response)
}

// CreateSEPRequest represents SEP creation request for VClaim
type CreateSEPRequest struct {
	NoKartu      string `json:"no_kartu" binding:"required"`
	TglSep       string `json:"tgl_sep" binding:"required"`
	JnsPelayanan string `json:"jns_pelayanan" binding:"required"`
	KlsRawat     string `json:"kls_rawat" binding:"required"`
	NoRujukan    string `json:"no_rujukan"`
	KdPpkRujukan string `json:"kd_ppk_rujukan"`
	DiagAwal     string `json:"diag_awal" binding:"required"`
	KdPoli       string `json:"kd_poli" binding:"required"`
	Catatan      string `json:"catatan"`
	NoTelp       string `json:"no_telp"`
	User         string `json:"user"`
}

// CreateSEP handles creating SEP via VClaim API
// @Summary Create SEP via VClaim
// @Description Create SEP through BPJS VClaim API
// @Tags vclaim
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateSEPRequest true "SEP data"
// @Success 201 {object} util.Response{data=SEPResponse}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/vclaim/sep [post]
func (h *Handler) CreateSEP(c *gin.Context) {
	var req CreateSEPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// TODO: Implement actual VClaim API call
	response := SEPResponse{
		Meta: MetaData{
			Code:    200,
			Message: "SEP created",
		},
		Data: &SEPDetail{
			NoSep:     "STUB-" + req.NoKartu,
			TglSep:    req.TglSep,
			NoRujukan: req.NoRujukan,
		},
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    response,
		Message: "SEP created successfully (stub)",
	})
}

// DeleteSEP handles deleting SEP via VClaim API
// @Summary Delete SEP via VClaim
// @Description Delete SEP through BPJS VClaim API
// @Tags vclaim
// @Produce json
// @Security BearerAuth
// @Param noSep path string true "SEP Number"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/vclaim/sep/{noSep} [delete]
func (h *Handler) DeleteSEP(c *gin.Context) {
	noSep := c.Param("noSep")

	if noSep == "" {
		util.Error(c, http.StatusBadRequest, "SEP number is required", "INVALID_ID")
		return
	}

	// TODO: Implement actual VClaim API call

	util.Success(c, gin.H{
		"message": "SEP deleted successfully (stub)",
		"no_sep":  noSep,
	})
}

// GetStatus handles checking VClaim API connection status
// @Summary Get VClaim status
// @Description Check BPJS VClaim API connection status
// @Tags vclaim
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Router /api/v1/modules/vclaim/status [get]
func (h *Handler) GetStatus(c *gin.Context) {
	// TODO: Implement actual VClaim API connectivity check
	status := map[string]interface{}{
		"status":   "disconnected",
		"base_url": h.baseURL,
		"message":  "VClaim API not configured - stub mode",
	}

	util.Success(c, status)
}
