// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// ModuleHandler handles module management requests
type ModuleHandler struct {
	moduleService *service.ModuleService
}

// NewModuleHandler creates a new ModuleHandler instance
func NewModuleHandler(moduleService *service.ModuleService) *ModuleHandler {
	return &ModuleHandler{
		moduleService: moduleService,
	}
}

// ModulePublic represents the public module data for API responses
type ModulePublic struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName,omitempty"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
	Author      string `json:"author,omitempty"`
	Category    string `json:"category"`
	Enabled     bool   `json:"enabled"`
	InstalledAt string `json:"installedAt,omitempty"`
}

// toModulePublic converts model.Module to ModulePublic
func toModulePublic(module *model.Module) *ModulePublic {
	displayName := module.Name
	// Convert snake_case to Title Case for display
	// This could be enhanced to use a display name stored in DB if available

	return &ModulePublic{
		ID:          module.ID,
		Name:        module.Name,
		DisplayName: displayName,
		Version:     module.Version,
		Description: module.Description,
		Author:      module.Author,
		Category:    module.Category,
		Enabled:     module.Enabled,
		InstalledAt: module.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

// ListModules handles listing all modules
// @Summary List modules
// @Description List all installed modules
// @Tags admin/modules
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]ModulePublic}
// @Failure 500 {object} util.Response
// @Router /api/v1/admin/modules [get]
func (h *ModuleHandler) ListModules(c *gin.Context) {
	modules, err := h.moduleService.List(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch modules", "FETCH_ERROR")
		return
	}

	// Convert to public format
	publicModules := make([]ModulePublic, len(modules))
	for i, module := range modules {
		publicModules[i] = *toModulePublic(&module)
	}

	util.Success(c, publicModules)
}

// GetModule handles retrieving a module by name
// @Summary Get module
// @Description Get module details by name
// @Tags admin/modules
// @Produce json
// @Security BearerAuth
// @Param name path string true "Module name"
// @Success 200 {object} util.Response{data=ModulePublic}
// @Failure 404 {object} util.Response
// @Router /api/v1/admin/modules/{name} [get]
func (h *ModuleHandler) GetModule(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		util.Error(c, http.StatusBadRequest, "Module name is required", "INVALID_NAME")
		return
	}

	module, err := h.moduleService.GetByName(c.Request.Context(), name)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Module not found", "MODULE_NOT_FOUND")
		return
	}

	util.Success(c, toModulePublic(module))
}

// EnableModule handles enabling a module
// @Summary Enable module
// @Description Enable a module by name
// @Tags admin/modules
// @Produce json
// @Security BearerAuth
// @Param name path string true "Module name"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/admin/modules/{name}/enable [post]
func (h *ModuleHandler) EnableModule(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		util.Error(c, http.StatusBadRequest, "Module name is required", "INVALID_NAME")
		return
	}

	if err := h.moduleService.Enable(c.Request.Context(), name); err != nil {
		if err == service.ErrModuleNotFound {
			util.Error(c, http.StatusNotFound, "Module not found", "MODULE_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to enable module", "ENABLE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Module enabled successfully",
	})
}

// DisableModule handles disabling a module
// @Summary Disable module
// @Description Disable a module by name
// @Tags admin/modules
// @Produce json
// @Security BearerAuth
// @Param name path string true "Module name"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/admin/modules/{name}/disable [post]
func (h *ModuleHandler) DisableModule(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		util.Error(c, http.StatusBadRequest, "Module name is required", "INVALID_NAME")
		return
	}

	if err := h.moduleService.Disable(c.Request.Context(), name); err != nil {
		if err == service.ErrModuleNotFound {
			util.Error(c, http.StatusNotFound, "Module not found", "MODULE_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to disable module", "DISABLE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Module disabled successfully",
	})
}
