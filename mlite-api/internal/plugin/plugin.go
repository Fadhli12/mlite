// Package plugin provides the plugin interface for mLITE modules
package plugin

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PluginModule defines the interface for all mLITE plugin modules
type PluginModule interface {
	// Name returns the module identifier (directory name)
	Name() string

	// Version returns the module version string
	Version() string

	// Description returns a human-readable description
	Description() string

	// Author returns the module author name
	Author() string

	// Category returns the module category (layanan, bridging, main, admin)
	Category() string

	// Install performs initial setup for the module
	// This is called once when the module is first added
	// db: database connection for creating tables or seeding data
	Install(db *gorm.DB) error

	// Uninstall removes all module data
	// This is called when the module is permanently removed
	// db: database connection for dropping tables or cleaning data
	Uninstall(db *gorm.DB) error

	// Enable activates the module
	// This is called when an admin enables the module
	Enable(db *gorm.DB) error

	// Disable deactivates the module
	// This is called when an admin disables the module
	Disable(db *gorm.DB) error

	// Routes returns the Gin router group for this module
	// All routes will be prefixed with the module name
	// router: the main Gin engine or router group to attach to
	// db: database connection for repository access
	Routes(router *gin.RouterGroup, db *gorm.DB)

	// Init initializes the module
	// This is called when the module is loaded
	// db: database connection for initial data queries
	Init(db *gorm.DB) error
}

// PluginInfo contains metadata about a plugin
type PluginInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Category    string `json:"category"`
	Enabled     bool   `json:"enabled"`
	Installed   bool   `json:"installed"`
}

// Category constants
const (
	CategoryLayanan  = "layanan"
	CategoryBridging = "bridging"
	CategoryMain     = "main"
	CategoryAdmin    = "admin"
)

// IsValidCategory checks if a category is valid
func IsValidCategory(category string) bool {
	switch category {
	case CategoryLayanan, CategoryBridging, CategoryMain, CategoryAdmin:
		return true
	default:
		return false
	}
}

// BasePlugin provides a partial implementation of PluginModule
// Modules can embed this to avoid implementing all methods
type BasePlugin struct {
	name        string
	version     string
	description string
	author      string
	category    string
}

// NewBasePlugin creates a new BasePlugin instance
func NewBasePlugin(name, version, description, author, category string) *BasePlugin {
	return &BasePlugin{
		name:        name,
		version:     version,
		description: description,
		author:      author,
		category:    category,
	}
}

// Name returns the module name
func (p *BasePlugin) Name() string {
	return p.name
}

// Version returns the module version
func (p *BasePlugin) Version() string {
	return p.version
}

// Description returns the module description
func (p *BasePlugin) Description() string {
	return p.description
}

// Author returns the module author
func (p *BasePlugin) Author() string {
	return p.author
}

// Category returns the module category
func (p *BasePlugin) Category() string {
	return p.category
}

// Install default implementation (no-op)
func (p *BasePlugin) Install(db *gorm.DB) error {
	return nil
}

// Uninstall default implementation (no-op)
func (p *BasePlugin) Uninstall(db *gorm.DB) error {
	return nil
}

// Enable default implementation (no-op)
func (p *BasePlugin) Enable(db *gorm.DB) error {
	return nil
}

// Disable default implementation (no-op)
func (p *BasePlugin) Disable(db *gorm.DB) error {
	return nil
}

// Init default implementation (no-op)
func (p *BasePlugin) Init(db *gorm.DB) error {
	return nil
}

// Routes must be implemented by the module
func (p *BasePlugin) Routes(router *gin.RouterGroup, db *gorm.DB) {
	// Override in implementing struct
}

// GetInfo returns PluginInfo for the module
func GetInfo(p PluginModule, enabled, installed bool) PluginInfo {
	return PluginInfo{
		Name:        p.Name(),
		Version:     p.Version(),
		Description: p.Description(),
		Author:      p.Author(),
		Category:    p.Category(),
		Enabled:     enabled,
		Installed:   installed,
	}
}
