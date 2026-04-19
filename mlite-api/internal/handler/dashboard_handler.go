// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"
	"strconv"

	"github.com/basoro/mlite-api/internal/repository"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// DashboardHandler handles dashboard related requests
type DashboardHandler struct {
	dashboardService *service.DashboardService
}

// NewDashboardHandler creates a new DashboardHandler instance
func NewDashboardHandler(dashboardService *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{
		dashboardService: dashboardService,
	}
}

// GetStats handles retrieving overall dashboard statistics
// @Summary Get dashboard statistics
// @Description Get overall statistics (patients, registrations, doctors, etc.)
// @Tags dashboard
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=repository.DashboardStats}
// @Failure 500 {object} util.Response
// @Router /api/v1/dashboard/stats [get]
func (h *DashboardHandler) GetStats(c *gin.Context) {
	stats, err := h.dashboardService.GetStats(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to get dashboard statistics", "STATS_ERROR")
		return
	}

	util.Success(c, stats)
}

// GetRegistrationTrends handles retrieving registration trends
// @Summary Get registration trends
// @Description Get registration trends over a date range
// @Tags dashboard
// @Produce json
// @Security BearerAuth
// @Param date_from query string false "Start date (YYYY-MM-DD, defaults to 30 days ago)"
// @Param date_to query string false "End date (YYYY-MM-DD, defaults to today)"
// @Success 200 {object} util.Response{data=[]repository.RegistrationTrend}
// @Failure 500 {object} util.Response
// @Router /api/v1/dashboard/registrations [get]
func (h *DashboardHandler) GetRegistrationTrends(c *gin.Context) {
	dateFrom := c.Query("date_from")
	dateTo := c.Query("date_to")

	trends, err := h.dashboardService.GetRegistrationTrends(c.Request.Context(), dateFrom, dateTo)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to get registration trends", "TRENDS_ERROR")
		return
	}

	util.Success(c, trends)
}

// GetPatientStats handles retrieving patient statistics
// @Summary Get patient statistics
// @Description Get patient demographic statistics (gender, age groups, payers)
// @Tags dashboard
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=repository.PatientStats}
// @Failure 500 {object} util.Response
// @Router /api/v1/dashboard/patients [get]
func (h *DashboardHandler) GetPatientStats(c *gin.Context) {
	stats, err := h.dashboardService.GetPatientStats(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to get patient statistics", "PATIENT_STATS_ERROR")
		return
	}

	util.Success(c, stats)
}

// GetRegistrationsByPoliklinik handles retrieving registration counts per polyclinic
// @Summary Get registrations by polyclinic
// @Description Get registration counts per polyclinic for a date range
// @Tags dashboard
// @Produce json
// @Security BearerAuth
// @Param date_from query string false "Start date (YYYY-MM-DD, defaults to today)"
// @Param date_to query string false "End date (YYYY-MM-DD, defaults to today)"
// @Success 200 {object} util.Response{data=[]repository.PoliklinikStats}
// @Failure 500 {object} util.Response
// @Router /api/v1/dashboard/polikliniks [get]
func (h *DashboardHandler) GetRegistrationsByPoliklinik(c *gin.Context) {
	dateFrom := c.Query("date_from")
	dateTo := c.Query("date_to")

	stats, err := h.dashboardService.GetRegistrationsByPoliklinik(c.Request.Context(), dateFrom, dateTo)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to get polyclinic statistics", "POLIKLINIK_STATS_ERROR")
		return
	}

	util.Success(c, stats)
}

// GetRegistrationsByDoctor handles retrieving registration counts per doctor
// @Summary Get registrations by doctor
// @Description Get registration counts per doctor for a date range
// @Tags dashboard
// @Produce json
// @Security BearerAuth
// @Param date_from query string false "Start date (YYYY-MM-DD, defaults to today)"
// @Param date_to query string false "End date (YYYY-MM-DD, defaults to today)"
// @Success 200 {object} util.Response{data=[]model.Doctor}
// @Failure 500 {object} util.Response
// @Router /api/v1/dashboard/doctors [get]
func (h *DashboardHandler) GetRegistrationsByDoctor(c *gin.Context) {
	dateFrom := c.Query("date_from")
	dateTo := c.Query("date_to")

	doctors, err := h.dashboardService.GetRegistrationsByDoctor(c.Request.Context(), dateFrom, dateTo)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to get doctor statistics", "DOCTOR_STATS_ERROR")
		return
	}

	util.Success(c, doctors)
}

// GetTodayRegistrations handles retrieving today's registration list
// @Summary Get today's registrations
// @Description Get list of today's registrations with pagination
// @Tags dashboard
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(20)
// @Success 200 {object} util.PaginatedResponse{data=[]model.Registration}
// @Failure 500 {object} util.Response
// @Router /api/v1/dashboard/today [get]
func (h *DashboardHandler) GetTodayRegistrations(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	perPage, _ := strconv.Atoi(c.Query("perPage"))

	// Set defaults
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	registrations, total, err := h.dashboardService.GetTodayRegistrations(c.Request.Context(), page, perPage)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to get today's registrations", "TODAY_ERROR")
		return
	}

	util.Paginated(c, registrations, page, perPage, int(total))
}

// GetOverview handles retrieving a summary overview for the dashboard
// @Summary Get dashboard overview
// @Description Get a comprehensive overview combining key metrics
// @Tags dashboard
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/dashboard/overview [get]
func (h *DashboardHandler) GetOverview(c *gin.Context) {
	ctx := c.Request.Context()

	// Get stats
	stats, err := h.dashboardService.GetStats(ctx)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to get dashboard statistics", "STATS_ERROR")
		return
	}

	// Get patient stats
	patientStats, err := h.dashboardService.GetPatientStats(ctx)
	if err != nil {
		// Log but continue with partial data
		patientStats = &repository.PatientStats{}
	}

	// Get today's registrations (first 5)
	todayRegs, _, err := h.dashboardService.GetTodayRegistrations(ctx, 1, 5)
	if err != nil {
		todayRegs = nil
	}

	// Get poliklinik stats for today
	poliStats, err := h.dashboardService.GetRegistrationsByPoliklinik(ctx, "", "")
	if err != nil {
		poliStats = nil
	}

	util.Success(c, gin.H{
		"stats":               stats,
		"patient_stats":       patientStats,
		"today_registrations": todayRegs,
		"poliklinik_stats":    poliStats,
	})
}
