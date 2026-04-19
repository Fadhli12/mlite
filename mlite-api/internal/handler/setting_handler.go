// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"

	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// SettingHandler handles setting management requests
type SettingHandler struct {
	settingService *service.SettingService
}

// NewSettingHandler creates a new SettingHandler instance
func NewSettingHandler(settingService *service.SettingService) *SettingHandler {
	return &SettingHandler{
		settingService: settingService,
	}
}

// SettingsQuery represents query parameters for listing settings
type SettingsQuery struct {
	Module string `form:"module"`
	Key    string `form:"key"`
}

// SettingsUpdateRequest represents the request body for batch updating settings
type SettingsUpdateRequest struct {
	Settings map[string]string `json:"settings" binding:"required"`
}

// GetSettings handles listing all settings or filtering by module/key
// @Summary Get settings
// @Description Get all settings or filter by module/key query parameters
// @Tags admin/settings
// @Produce json
// @Security BearerAuth
// @Param module query string false "Filter by module name"
// @Param key query string false "Get specific setting by key"
// @Success 200 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/admin/settings [get]
func (h *SettingHandler) GetSettings(c *gin.Context) {
	var query SettingsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid query parameters", "INVALID_QUERY")
		return
	}

	ctx := c.Request.Context()

	// If a specific key is requested, get that single setting
	if query.Key != "" {
		module := query.Module
		if module == "" {
			util.Error(c, http.StatusBadRequest, "Module parameter is required when specifying a key", "MISSING_MODULE")
			return
		}

		setting, err := h.settingService.Get(ctx, module, query.Key)
		if err != nil {
			util.Error(c, http.StatusNotFound, "Setting not found", "SETTING_NOT_FOUND")
			return
		}

		// Return single setting
		settingData := gin.H{
			"value":  setting.Value,
			"type":   setting.Type,
			"module": setting.Module,
		}
		if setting.Options.Valid {
			settingData["options"] = setting.Options.String
		}

		util.Success(c, settingData)
		return
	}

	// Get all settings, optionally filtered by module
	settingsMap, err := h.settingService.GetSettingsMap(ctx, query.Module)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch settings", "FETCH_ERROR")
		return
	}

	// If filtering by module, flatten the response
	if query.Module != "" {
		if moduleSettings, ok := settingsMap[query.Module]; ok {
			util.Success(c, moduleSettings)
			return
		}
		// Module not found, return empty object
		util.Success(c, gin.H{})
		return
	}

	// Return all settings grouped by module
	util.Success(c, settingsMap)
}

// UpdateSettings handles batch updating settings
// @Summary Update settings
// @Description Batch update settings
// @Tags admin/settings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SettingsUpdateRequest true "Settings to update"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/admin/settings [patch]
func (h *SettingHandler) UpdateSettings(c *gin.Context) {
	var req SettingsUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	if len(req.Settings) == 0 {
		util.Error(c, http.StatusBadRequest, "No settings provided", "EMPTY_SETTINGS")
		return
	}

	// Convert map to SettingInput slice
	// Settings are in format: "module.key": "value"
	// We need to parse the module from the key
	var settings []service.SettingInput
	for fullKey, value := range req.Settings {
		// Parse module.key format
		module, key := parseSettingKey(fullKey)

		settings = append(settings, service.SettingInput{
			Module: module,
			Key:    key,
			Value:  value,
			Type:   "text", // Default type
		})
	}

	if err := h.settingService.SetBatch(c.Request.Context(), settings); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update settings: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Settings updated successfully",
	})
}

// parseSettingKey parses a setting key in format "module.key" or returns default values
// If the key doesn't contain a dot, it uses "core" as the default module
func parseSettingKey(fullKey string) (module, key string) {
	// Split by first dot
	var dotPos int
	for i, c := range fullKey {
		if c == '.' {
			dotPos = i
			break
		}
	}

	if dotPos > 0 {
		module = fullKey[:dotPos]
		key = fullKey[dotPos+1:]
	} else {
		// No dot found, use core as default module
		module = "core"
		key = fullKey
	}

	return
}
