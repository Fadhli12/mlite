// Package dashboard provides dashboard widget handlers for mLITE API
package dashboard

import (
	"net/http"

	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// Handler handles dashboard widget requests
// This module extends the core dashboard with additional widget functionality
type Handler struct {
	// Future: External service connections can be added here
}

// NewHandler creates a new dashboard module handler
func NewHandler() *Handler {
	return &Handler{}
}

// Widget represents a dashboard widget configuration
type Widget struct {
	ID       string                 `json:"id"`
	Title    string                 `json:"title"`
	Type     string                 `json:"type"` // chart, table, counter, etc.
	Position int                    `json:"position"`
	Config   map[string]interface{} `json:"config"`
	Enabled  bool                   `json:"enabled"`
}

// GetWidgets handles retrieving available dashboard widgets
// @Summary Get dashboard widgets
// @Description Get available dashboard widget configurations
// @Tags dashboard-module
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]Widget}
// @Router /api/v1/modules/dashboard/widgets [get]
func (h *Handler) GetWidgets(c *gin.Context) {
	// TODO: Implement actual widget storage
	widgets := []Widget{
		{
			ID:       "registrations_chart",
			Title:    "Registrations Overview",
			Type:     "chart",
			Position: 1,
			Config: map[string]interface{}{
				"chartType":  "line",
				"dataSource": "registrations",
			},
			Enabled: true,
		},
		{
			ID:       "patient_count",
			Title:    "Total Patients",
			Type:     "counter",
			Position: 2,
			Config: map[string]interface{}{
				"dataSource": "patients",
				"icon":       "users",
			},
			Enabled: true,
		},
		{
			ID:       "today_schedule",
			Title:    "Today's Schedule",
			Type:     "table",
			Position: 3,
			Config: map[string]interface{}{
				"dataSource": "registrations",
				"columns":    []string{"time", "patient", "doctor", "status"},
			},
			Enabled: true,
		},
	}

	util.Success(c, widgets)
}

// CreateWidget handles creating a new dashboard widget
// @Summary Create dashboard widget
// @Description Create a new dashboard widget configuration
// @Tags dashboard-module
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body Widget true "Widget configuration"
// @Success 201 {object} util.Response{data=Widget}
// @Failure 400 {object} util.Response
// @Router /api/v1/modules/dashboard/widgets [post]
func (h *Handler) CreateWidget(c *gin.Context) {
	var widget Widget
	if err := c.ShouldBindJSON(&widget); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// TODO: Implement actual widget storage

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    widget,
		Message: "Widget created successfully",
	})
}

// UpdateWidget handles updating a dashboard widget
// @Summary Update dashboard widget
// @Description Update a dashboard widget configuration
// @Tags dashboard-module
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Widget ID"
// @Param request body Widget true "Widget configuration"
// @Success 200 {object} util.Response{data=Widget}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/modules/dashboard/widgets/{id} [put]
func (h *Handler) UpdateWidget(c *gin.Context) {
	widgetID := c.Param("id")
	if widgetID == "" {
		util.Error(c, http.StatusBadRequest, "Widget ID is required", "INVALID_ID")
		return
	}

	var widget Widget
	if err := c.ShouldBindJSON(&widget); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	widget.ID = widgetID

	// TODO: Implement actual widget storage

	util.Success(c, widget)
}

// DeleteWidget handles deleting a dashboard widget
// @Summary Delete dashboard widget
// @Description Delete a dashboard widget configuration
// @Tags dashboard-module
// @Produce json
// @Security BearerAuth
// @Param id path string true "Widget ID"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/modules/dashboard/widgets/{id} [delete]
func (h *Handler) DeleteWidget(c *gin.Context) {
	widgetID := c.Param("id")
	if widgetID == "" {
		util.Error(c, http.StatusBadRequest, "Widget ID is required", "INVALID_ID")
		return
	}

	// TODO: Implement actual widget storage

	util.Success(c, gin.H{
		"message": "Widget deleted successfully",
	})
}

// GetQuickStats handles retrieving quick statistics for dashboard
// @Summary Get quick stats
// @Description Get quick statistics for dashboard summary
// @Tags dashboard-module
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Router /api/v1/modules/dashboard/quick-stats [get]
func (h *Handler) GetQuickStats(c *gin.Context) {
	// TODO: Implement actual statistics retrieval
	stats := map[string]interface{}{
		"total_patients":      0,
		"today_registrations": 0,
		"pending_lab_results": 0,
		"active_inpatients":   0,
	}

	util.Success(c, stats)
}
