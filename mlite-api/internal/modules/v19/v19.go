// Package v19 provides legacy v19 system compatibility handlers for mLITE API
package v19

import (
	"net/http"

	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// Handler handles legacy v19 system compatibility requests
// This module provides bridging to legacy v19 system data and migrations
type Handler struct {
	// Future: Legacy system connection/config
	legacyDBPath string
}

// NewHandler creates a new v19 module handler
func NewHandler(legacyDBPath string) *Handler {
	return &Handler{
		legacyDBPath: legacyDBPath,
	}
}

// MigrationStatus represents migration status information
type MigrationStatus struct {
	Status          string                 `json:"status"`
	MigrationDate   string                 `json:"migration_date"`
	Tables          []TableMigrationStatus `json:"tables"`
	TotalRecords    int64                  `json:"total_records"`
	MigratedRecords int64                  `json:"migrated_records"`
	Errors          []MigrationError       `json:"errors,omitempty"`
}

// TableMigrationStatus represents migration status for a single table
type TableMigrationStatus struct {
	TableName       string `json:"table_name"`
	TotalRecords    int64  `json:"total_records"`
	MigratedRecords int64  `json:"migrated_records"`
	Status          string `json:"status"`
	Message         string `json:"message,omitempty"`
}

// MigrationError represents a migration error
type MigrationError struct {
	TableName string `json:"table_name"`
	RecordID  string `json:"record_id"`
	Error     string `json:"error"`
}

// LegacyMapping represents legacy field mapping
type LegacyMapping struct {
	LegacyField string `json:"legacy_field"`
	NewField    string `json:"new_field"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
}

// GetMigrationStatus handles retrieving migration status
// @Summary Get migration status
// @Description Get legacy v19 to new system migration status
// @Tags v19
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=MigrationStatus}
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/v19/migration/status [get]
func (h *Handler) GetMigrationStatus(c *gin.Context) {
	// TODO: Implement actual migration status retrieval
	response := MigrationStatus{
		Status:        "not_started",
		MigrationDate: "",
		Tables: []TableMigrationStatus{
			{
				TableName:       "pasien",
				TotalRecords:    0,
				MigratedRecords: 0,
				Status:          "pending",
			},
			{
				TableName:       "reg_periksa",
				TotalRecords:    0,
				MigratedRecords: 0,
				Status:          "pending",
			},
			{
				TableName:       "rawat_jalan_dr",
				TotalRecords:    0,
				MigratedRecords: 0,
				Status:          "pending",
			},
		},
		TotalRecords:    0,
		MigratedRecords: 0,
	}

	util.Success(c, response)
}

// StartMigration handles starting legacy data migration
// @Summary Start migration
// @Description Start migrating data from legacy v19 system
// @Tags v19
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body MigrationConfig true "Migration configuration"
// @Success 200 {object} util.Response{data=MigrationStatus}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/v19/migration/start [post]
func (h *Handler) StartMigration(c *gin.Context) {
	var config MigrationConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// TODO: Implement actual migration process

	response := MigrationStatus{
		Status:        "in_progress",
		MigrationDate: "2026-04-19",
		Tables: []TableMigrationStatus{
			{
				TableName:       "pasien",
				TotalRecords:    int64(config.BatchSize),
				MigratedRecords: 0,
				Status:          "in_progress",
			},
		},
	}

	util.Success(c, response)
}

// MigrationConfig represents migration configuration
type MigrationConfig struct {
	Tables     []string `json:"tables"`
	BatchSize  int      `json:"batch_size"`
	SkipErrors bool     `json:"skip_errors"`
	DryRun     bool     `json:"dry_run"`
}

// GetFieldMappings handles retrieving legacy to new field mappings
// @Summary Get field mappings
// @Description Get legacy v19 to new system field mappings
// @Tags v19
// @Produce json
// @Security BearerAuth
// @Param table query string false "Table name filter"
// @Success 200 {object} util.Response{data=[]LegacyMapping}
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/v19/mappings [get]
func (h *Handler) GetFieldMappings(c *gin.Context) {
	table := c.Query("table")

	// TODO: Implement actual mapping retrieval
	_ = table

	response := []LegacyMapping{
		{
			LegacyField: "no_rkm_medis",
			NewField:    "no_rkm_medis",
			Type:        "string",
			Required:    true,
		},
		{
			LegacyField: "nm_pasien",
			NewField:    "nm_pasien",
			Type:        "string",
			Required:    true,
		},
		{
			LegacyField: "tgl_lahir",
			NewField:    "tgl_lahir",
			Type:        "date",
			Required:    true,
		},
		{
			LegacyField: "jk",
			NewField:    "jk",
			Type:        "string",
			Required:    true,
		},
		{
			LegacyField: "alamat",
			NewField:    "alamat",
			Type:        "string",
			Required:    false,
		},
	}

	util.Success(c, response)
}

// ValidateLegacyData handles validating legacy data compatibility
// @Summary Validate legacy data
// @Description Validate legacy v19 data for migration compatibility
// @Tags v19
// @Produce json
// @Security BearerAuth
// @Param table path string true "Table name"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/v19/validate/{table} [get]
func (h *Handler) ValidateLegacyData(c *gin.Context) {
	table := c.Param("table")

	if table == "" {
		util.Error(c, http.StatusBadRequest, "Table name is required", "INVALID_ID")
		return
	}

	// TODO: Implement actual validation
	validation := map[string]interface{}{
		"table":           table,
		"valid_records":   0,
		"invalid_records": 0,
		"warnings":        []string{},
		"errors":          []string{},
		"status":          "not_validated",
		"message":         "Legacy v19 validation - stub mode",
	}

	util.Success(c, validation)
}

// ExportLegacyData handles exporting data in legacy format
// @Summary Export legacy format
// @Description Export current data in legacy v19 format for compatibility
// @Tags v19
// @Produce json
// @Security BearerAuth
// @Param table path string true "Table name"
// @Param format query string false "Export format (csv, json, sql)"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/v19/export/{table} [get]
func (h *Handler) ExportLegacyData(c *gin.Context) {
	table := c.Param("table")
	format := c.DefaultQuery("format", "json")

	if table == "" {
		util.Error(c, http.StatusBadRequest, "Table name is required", "INVALID_ID")
		return
	}

	// TODO: Implement actual export
	export := map[string]interface{}{
		"table":    table,
		"format":   format,
		"records":  0,
		"file_url": "",
		"status":   "pending",
		"message":  "Legacy v19 export - stub mode",
	}

	util.Success(c, export)
}

// GetCompatibilityReport handles retrieving compatibility report
// @Summary Get compatibility report
// @Description Get compatibility report between v19 and new system
// @Tags v19
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/v19/compatibility [get]
func (h *Handler) GetCompatibilityReport(c *gin.Context) {
	// TODO: Implement actual compatibility check
	report := map[string]interface{}{
		"version":            "1.9.x",
		"compatibility_rate": 0,
		"features": map[string]bool{
			"patient_management": false,
			"registration":       false,
			"outpatient_care":    false,
			"inpatient_care":     false,
			"pharmacy":           false,
			"laboratory":         false,
			"radiology":          false,
		},
		"missing_fields":    []string{},
		"deprecated_fields": []string{},
		"recommendations": []string{
			"Run migration to transfer legacy data",
			"Review field mappings before migration",
		},
	}

	util.Success(c, report)
}

// GetSystemInfo handles retrieving legacy system information
// @Summary Get legacy system info
// @Description Get legacy v19 system information and configuration
// @Tags v19
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/modules/v19/system-info [get]
func (h *Handler) GetSystemInfo(c *gin.Context) {
	// TODO: Implement actual system info retrieval
	info := map[string]interface{}{
		"version":       "1.9.x",
		"db_path":       h.legacyDBPath,
		"db_type":       "sqlite",
		"connected":     false,
		"last_sync":     "",
		"tables_count":  0,
		"records_count": 0,
		"message":       "Legacy v19 system - stub mode",
	}

	util.Success(c, info)
}

// GetStatus handles checking v19 module status
// @Summary Get v19 module status
// @Description Check v19 module connection and configuration status
// @Tags v19
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Router /api/v1/modules/v19/status [get]
func (h *Handler) GetStatus(c *gin.Context) {
	// TODO: Implement actual status check
	status := map[string]interface{}{
		"status":    "disconnected",
		"legacy_db": h.legacyDBPath,
		"message":   "v19 legacy module not configured - stub mode",
	}

	util.Success(c, status)
}
