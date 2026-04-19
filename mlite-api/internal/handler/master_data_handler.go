// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// MasterDataHandler handles master data requests
type MasterDataHandler struct {
	db *gorm.DB
}

// NewMasterDataHandler creates a new MasterDataHandler instance
func NewMasterDataHandler(db *gorm.DB) *MasterDataHandler {
	return &MasterDataHandler{
		db: db,
	}
}

// ========================================
// Request/Response Types
// ========================================

// DiagnosisListQuery represents query parameters for listing diagnoses
type DiagnosisListQuery struct {
	Page       int    `form:"page,default=1"`
	PerPage    int    `form:"perPage,default=20"`
	KdPenyakit string `form:"kd_penyakit"` // Filter by code
	NmPenyakit string `form:"nm_penyakit"` // Filter by name
	Status     string `form:"status"`      // Filter by status (1=active, 0=inactive)
	Search     string `form:"search"`      // General search (code or name)
}

// ProcedureListQuery represents query parameters for listing procedures
type ProcedureListQuery struct {
	Page      int    `form:"page,default=1"`
	PerPage   int    `form:"perPage,default=20"`
	Kode      string `form:"kode"`      // Filter by code
	Deskripsi string `form:"deskripsi"` // Filter by description
	Status    string `form:"status"`    // Filter by status
	Search    string `form:"search"`    // General search
}

// PayerListQuery represents query parameters for listing payers
type PayerListQuery struct {
	Page    int    `form:"page,default=1"`
	PerPage int    `form:"perPage,default=20"`
	KdPj    string `form:"kd_pj"`  // Filter by code
	NmPj    string `form:"nm_pj"`  // Filter by name
	Status  string `form:"status"` // Filter by status
	Search  string `form:"search"` // General search
}

// OperatingRoomListQuery represents query parameters for listing operating rooms
type OperatingRoomListQuery struct {
	Page    int    `form:"page,default=1"`
	PerPage int    `form:"perPage,default=20"`
	KdKamar string `form:"kd_kamar"` // Filter by room code
	NmKamar string `form:"nm_kamar"` // Filter by room name
	Status  string `form:"status"`   // Filter by status
	Search  string `form:"search"`   // General search
}

// WardListQuery represents query parameters for listing wards
type WardListQuery struct {
	Page      int    `form:"page,default=1"`
	PerPage   int    `form:"perPage,default=20"`
	KdBangsal string `form:"kd_bangsal"` // Filter by code
	NmBangsal string `form:"nm_bangsal"` // Filter by name
	Status    string `form:"status"`     // Filter by status
	Search    string `form:"search"`     // General search
}

// ========================================
// Diagnosis (ICD-10) Handlers
// ========================================

// ListDiagnoses handles listing diagnoses (ICD-10) with pagination
// @Summary List diagnoses (ICD-10)
// @Description List diagnoses (ICD-10 codes) with pagination and filters
// @Tags master
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(20)
// @Param kd_penyakit query string false "Filter by disease code"
// @Param nm_penyakit query string false "Filter by disease name"
// @Param status query string false "Filter by status (1=active, 0=inactive)"
// @Param search query string false "Search term (code or name)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.Disease}
// @Router /api/v1/master/diagnoses [get]
func (h *MasterDataHandler) ListDiagnoses(c *gin.Context) {
	var query DiagnosisListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid query parameters", "INVALID_QUERY")
		return
	}

	// Set defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 || query.PerPage > 100 {
		query.PerPage = 20
	}

	// Build query
	db := h.db.Model(&model.Disease{})

	// Apply filters
	if query.KdPenyakit != "" {
		db = db.Where("kd_penyakit LIKE ?", "%"+query.KdPenyakit+"%")
	}
	if query.NmPenyakit != "" {
		db = db.Where("nm_penyakit LIKE ?", "%"+query.NmPenyakit+"%")
	}
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	if query.Search != "" {
		searchPattern := "%" + query.Search + "%"
		db = db.Where("kd_penyakit LIKE ? OR nm_penyakit LIKE ?", searchPattern, searchPattern)
	}

	// Get total count
	var total int64
	db.Count(&total)

	// Get paginated results
	var diseases []model.Disease
	db = db.Order("kd_penyakit ASC")
	db = db.Offset((query.Page - 1) * query.PerPage).Limit(query.PerPage)
	if err := db.Find(&diseases).Error; err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch diagnoses", "FETCH_ERROR")
		return
	}

	util.Paginated(c, diseases, query.Page, query.PerPage, int(total))
}

// ========================================
// Procedure (ICD-9) Handlers
// ========================================

// ListProcedures handles listing procedures (ICD-9) with pagination
// @Summary List procedures (ICD-9)
// @Description List procedures (ICD-9 codes) with pagination and filters
// @Tags master
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(20)
// @Param kode query string false "Filter by procedure code"
// @Param deskripsi query string false "Filter by description"
// @Param status query string false "Filter by status"
// @Param search query string false "Search term (code or description)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.ICD9}
// @Router /api/v1/master/procedures [get]
func (h *MasterDataHandler) ListProcedures(c *gin.Context) {
	var query ProcedureListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid query parameters", "INVALID_QUERY")
		return
	}

	// Set defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 || query.PerPage > 100 {
		query.PerPage = 20
	}

	// Build query
	db := h.db.Model(&model.ICD9{})

	// Apply filters
	if query.Kode != "" {
		db = db.Where("kode LIKE ?", "%"+query.Kode+"%")
	}
	if query.Deskripsi != "" {
		db = db.Where("deskripsi_singkat LIKE ? OR deskripsi_panjang LIKE ?",
			"%"+query.Deskripsi+"%", "%"+query.Deskripsi+"%")
	}
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	if query.Search != "" {
		searchPattern := "%" + query.Search + "%"
		db = db.Where("kode LIKE ? OR deskripsi_singkat LIKE ? OR deskripsi_panjang LIKE ?",
			searchPattern, searchPattern, searchPattern)
	}

	// Get total count
	var total int64
	db.Count(&total)

	// Get paginated results
	var procedures []model.ICD9
	db = db.Order("kode ASC")
	db = db.Offset((query.Page - 1) * query.PerPage).Limit(query.PerPage)
	if err := db.Find(&procedures).Error; err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch procedures", "FETCH_ERROR")
		return
	}

	util.Paginated(c, procedures, query.Page, query.PerPage, int(total))
}

// ========================================
// Payer (Penjamin) Handlers
// ========================================

// ListPayers handles listing payers with pagination
// @Summary List payers (Penjamin)
// @Description List payment guarantors (payers) with pagination and filters
// @Tags master
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(20)
// @Param kd_pj query string false "Filter by payer code"
// @Param nm_pj query string false "Filter by payer name"
// @Param status query string false "Filter by status (1=active, 0=inactive)"
// @Param search query string false "Search term (code or name)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.Payer}
// @Router /api/v1/master/payers [get]
func (h *MasterDataHandler) ListPayers(c *gin.Context) {
	var query PayerListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid query parameters", "INVALID_QUERY")
		return
	}

	// Set defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 || query.PerPage > 100 {
		query.PerPage = 20
	}

	// Build query
	db := h.db.Model(&model.Payer{})

	// Apply filters
	if query.KdPj != "" {
		db = db.Where("kd_pj LIKE ?", "%"+query.KdPj+"%")
	}
	if query.NmPj != "" {
		db = db.Where("nm_pj LIKE ?", "%"+query.NmPj+"%")
	}
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	if query.Search != "" {
		searchPattern := "%" + query.Search + "%"
		db = db.Where("kd_pj LIKE ? OR nm_pj LIKE ?", searchPattern, searchPattern)
	}

	// Get total count
	var total int64
	db.Count(&total)

	// Get paginated results
	var payers []model.Payer
	db = db.Order("kd_pj ASC")
	db = db.Offset((query.Page - 1) * query.PerPage).Limit(query.PerPage)
	if err := db.Find(&payers).Error; err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch payers", "FETCH_ERROR")
		return
	}

	util.Paginated(c, payers, query.Page, query.PerPage, int(total))
}

// ========================================
// Operating Room Handlers
// ========================================

// ListOperatingRooms handles listing operating rooms with pagination
// @Summary List operating rooms
// @Description List operating rooms (Kamar Operasi) with pagination and filters
// @Tags master
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(20)
// @Param kd_kamar query string false "Filter by room code"
// @Param nm_kamar query string false "Filter by room name"
// @Param status query string false "Filter by status (KOSONG, ISI)"
// @Param search query string false "Search term (code or name)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.Room}
// @Router /api/v1/master/operating-rooms [get]
func (h *MasterDataHandler) ListOperatingRooms(c *gin.Context) {
	var query OperatingRoomListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid query parameters", "INVALID_QUERY")
		return
	}

	// Set defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 || query.PerPage > 100 {
		query.PerPage = 20
	}

	// Build query - filter for operating rooms
	// In mLITE, operating rooms are typically identified by:
	// 1. Room codes containing "OK" (Operasi Kamar)
	// 2. Or ward codes for operating rooms
	db := h.db.Model(&model.Room{}).
		Preload("Ward").
		Where("kd_kamar LIKE 'OK%' OR nm_kamar LIKE '%OK%' OR nm_kamar LIKE '%OPERASI%'")

	// Apply additional filters
	if query.KdKamar != "" {
		db = db.Where("kd_kamar LIKE ?", "%"+query.KdKamar+"%")
	}
	if query.NmKamar != "" {
		db = db.Where("nm_kamar LIKE ?", "%"+query.NmKamar+"%")
	}
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	if query.Search != "" {
		searchPattern := "%" + query.Search + "%"
		db = db.Where("kd_kamar LIKE ? OR nm_kamar LIKE ?", searchPattern, searchPattern)
	}

	// Filter only active rooms
	db = db.Where("statusdata = '1'")

	// Get total count
	var total int64
	db.Count(&total)

	// Get paginated results
	var rooms []model.Room
	db = db.Order("kd_kamar ASC")
	db = db.Offset((query.Page - 1) * query.PerPage).Limit(query.PerPage)
	if err := db.Find(&rooms).Error; err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch operating rooms", "FETCH_ERROR")
		return
	}

	util.Paginated(c, rooms, query.Page, query.PerPage, int(total))
}

// ========================================
// Ward (Bangsal) Handlers
// ========================================

// ListWards handles listing wards with pagination
// @Summary List wards (Bangsal)
// @Description List hospital wards with pagination and filters
// @Tags master
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(20)
// @Param kd_bangsal query string false "Filter by ward code"
// @Param nm_bangsal query string false "Filter by ward name"
// @Param status query string false "Filter by status (1=active, 0=inactive)"
// @Param search query string false "Search term (code or name)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.Ward}
// @Router /api/v1/master/wards [get]
func (h *MasterDataHandler) ListWards(c *gin.Context) {
	var query WardListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid query parameters", "INVALID_QUERY")
		return
	}

	// Set defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 || query.PerPage > 100 {
		query.PerPage = 20
	}

	// Build query
	db := h.db.Model(&model.Ward{})

	// Apply filters
	if query.KdBangsal != "" {
		db = db.Where("kd_bangsal LIKE ?", "%"+query.KdBangsal+"%")
	}
	if query.NmBangsal != "" {
		db = db.Where("nm_bangsal LIKE ?", "%"+query.NmBangsal+"%")
	}
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	if query.Search != "" {
		searchPattern := "%" + query.Search + "%"
		db = db.Where("kd_bangsal LIKE ? OR nm_bangsal LIKE ?", searchPattern, searchPattern)
	}

	// Get total count
	var total int64
	db.Count(&total)

	// Get paginated results
	var wards []model.Ward
	db = db.Order("kd_bangsal ASC")
	db = db.Offset((query.Page - 1) * query.PerPage).Limit(query.PerPage)
	if err := db.Find(&wards).Error; err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch wards", "FETCH_ERROR")
		return
	}

	util.Paginated(c, wards, query.Page, query.PerPage, int(total))
}
