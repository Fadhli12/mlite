// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// AuditHandler handles audit log requests
type AuditHandler struct {
	auditService *service.AuditService
}

// NewAuditHandler creates a new AuditHandler instance
func NewAuditHandler(auditService *service.AuditService) *AuditHandler {
	return &AuditHandler{
		auditService: auditService,
	}
}

// AuditLogListQuery represents query parameters for listing audit logs
type AuditLogListQuery struct {
	Page     int    `form:"page,default=1"`
	PerPage  int    `form:"perPage,default=20"`
	UserID   *uint  `form:"user_id"`
	Action   string `form:"action"`
	Entity   string `form:"entity"`
	EntityID *uint  `form:"entity_id"`
	Module   string `form:"module"`
	From     string `form:"from"` // ISO date format: 2006-01-02
	To       string `form:"to"`   // ISO date format: 2006-01-02
}

// AuditLogPublic represents the public view of an audit log
type AuditLogPublic struct {
	ID        uint                   `json:"id"`
	Module    string                 `json:"module"`
	Action    string                 `json:"action"`
	UserID    *uint                  `json:"user_id,omitempty"`
	User      *UserPublic            `json:"user,omitempty"`
	Entity    string                 `json:"entity"`
	EntityID  *uint                  `json:"entity_id,omitempty"`
	Changes   map[string]interface{} `json:"changes,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	CreatedAt time.Time              `json:"created_at"`
}

// ListAuditLogs handles listing audit logs with filters
// @Summary List audit logs
// @Description List audit logs with pagination and filters
// @Tags admin/audit
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(20)
// @Param user_id query int false "Filter by user ID"
// @Param action query string false "Filter by action (create, update, delete, login, logout, view, export, import)"
// @Param entity query string false "Filter by entity type (patient, user, etc)"
// @Param entity_id query int false "Filter by entity ID"
// @Param module query string false "Filter by module name"
// @Param from query string false "Filter from date (YYYY-MM-DD)"
// @Param to query string false "Filter to date (YYYY-MM-DD)"
// @Success 200 {object} util.PaginatedResponse{data=[]AuditLogPublic}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/admin/audit-logs [get]
func (h *AuditHandler) ListAuditLogs(c *gin.Context) {
	var query AuditLogListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid query parameters: "+err.Error(), "INVALID_QUERY")
		return
	}

	// Build filter
	filter := repository.AuditFilter{
		Page:     query.Page,
		PerPage:  query.PerPage,
		UserID:   query.UserID,
		Action:   query.Action,
		Entity:   query.Entity,
		EntityID: query.EntityID,
		Module:   query.Module,
	}

	// Parse date filters
	if query.From != "" {
		from, err := time.Parse("2006-01-02", query.From)
		if err != nil {
			util.Error(c, http.StatusBadRequest, "Invalid 'from' date format, use YYYY-MM-DD", "INVALID_DATE")
			return
		}
		filter.From = &from
	}

	if query.To != "" {
		to, err := time.Parse("2006-01-02", query.To)
		if err != nil {
			util.Error(c, http.StatusBadRequest, "Invalid 'to' date format, use YYYY-MM-DD", "INVALID_DATE")
			return
		}
		// Set time to end of day
		endOfDay := to.Add(24*time.Hour - time.Second)
		filter.To = &endOfDay
	}

	// Get audit logs
	logs, total, err := h.auditService.ListAuditLogs(c.Request.Context(), filter)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch audit logs: "+err.Error(), "FETCH_ERROR")
		return
	}

	// Convert to public format
	publicLogs := make([]AuditLogPublic, len(logs))
	for i, log := range logs {
		publicLogs[i] = *toAuditLogPublic(&log)
	}

	util.Paginated(c, publicLogs, query.Page, query.PerPage, int(total))
}

// GetAuditLog handles retrieving a single audit log by ID
// @Summary Get audit log
// @Description Get a specific audit log by ID
// @Tags admin/audit
// @Produce json
// @Security BearerAuth
// @Param id path int true "Audit log ID"
// @Success 200 {object} util.Response{data=AuditLogPublic}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/admin/audit-logs/{id} [get]
func (h *AuditHandler) GetAuditLog(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid audit log ID", "INVALID_ID")
		return
	}

	log, err := h.auditService.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		util.Error(c, http.StatusNotFound, "Audit log not found", "NOT_FOUND")
		return
	}

	util.Success(c, toAuditLogPublic(log))
}

// GetEntityAuditLogs handles retrieving audit logs for a specific entity
// @Summary Get entity audit logs
// @Description Get audit logs for a specific entity
// @Tags admin/audit
// @Produce json
// @Security BearerAuth
// @Param entity path string true "Entity type (e.g., patient, user)"
// @Param entity_id path int true "Entity ID"
// @Success 200 {object} util.Response{data=[]AuditLogPublic}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/admin/audit-logs/entity/{entity}/{entity_id} [get]
func (h *AuditHandler) GetEntityAuditLogs(c *gin.Context) {
	entity := c.Param("entity")
	entityIDParam := c.Param("entity_id")
	entityID, err := strconv.ParseUint(entityIDParam, 10, 64)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid entity ID", "INVALID_ID")
		return
	}

	logs, err := h.auditService.GetAuditLogsByEntity(c.Request.Context(), entity, uint(entityID))
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch audit logs", "FETCH_ERROR")
		return
	}

	// Convert to public format
	publicLogs := make([]AuditLogPublic, len(logs))
	for i, log := range logs {
		publicLogs[i] = *toAuditLogPublic(&log)
	}

	util.Success(c, publicLogs)
}

// GetUserAuditLogs handles retrieving audit logs for a specific user
// @Summary Get user audit logs
// @Description Get audit logs for a specific user
// @Tags admin/audit
// @Produce json
// @Security BearerAuth
// @Param user_id path int true "User ID"
// @Param limit query int false "Maximum number of logs to return" default(50)
// @Success 200 {object} util.Response{data=[]AuditLogPublic}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/admin/audit-logs/user/{user_id} [get]
func (h *AuditHandler) GetUserAuditLogs(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDParam, 10, 64)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid user ID", "INVALID_ID")
		return
	}

	limit := 50
	if limitParam := c.Query("limit"); limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	logs, err := h.auditService.GetAuditLogsByUser(c.Request.Context(), uint(userID), limit)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch audit logs", "FETCH_ERROR")
		return
	}

	// Convert to public format
	publicLogs := make([]AuditLogPublic, len(logs))
	for i, log := range logs {
		publicLogs[i] = *toAuditLogPublic(&log)
	}

	util.Success(c, publicLogs)
}

// GetAuditStats handles retrieving statistics about audit logs
// @Summary Get audit statistics
// @Description Get statistics about audit logs
// @Tags admin/audit
// @Produce json
// @Security BearerAuth
// @Param from query string false "From date (YYYY-MM-DD)"
// @Param to query string false "To date (YYYY-MM-DD)"
// @Success 200 {object} util.Response{data=AuditStats}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/admin/audit-logs/stats [get]
func (h *AuditHandler) GetAuditStats(c *gin.Context) {
	// This is a simple implementation - in production, you'd want more detailed stats
	totalFilter := repository.AuditFilter{}

	total, err := h.auditService.CountAuditLogs(c.Request.Context(), totalFilter)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to get audit stats", "STATS_ERROR")
		return
	}

	// Get count by actions
	createFilter := repository.AuditFilter{Action: model.ActionCreate}
	updateFilter := repository.AuditFilter{Action: model.ActionUpdate}
	deleteFilter := repository.AuditFilter{Action: model.ActionDelete}
	loginFilter := repository.AuditFilter{Action: model.ActionLogin}

	createCount, _ := h.auditService.CountAuditLogs(c.Request.Context(), createFilter)
	updateCount, _ := h.auditService.CountAuditLogs(c.Request.Context(), updateFilter)
	deleteCount, _ := h.auditService.CountAuditLogs(c.Request.Context(), deleteFilter)
	loginCount, _ := h.auditService.CountAuditLogs(c.Request.Context(), loginFilter)

	util.Success(c, gin.H{
		"total": total,
		"by_action": gin.H{
			"create": createCount,
			"update": updateCount,
			"delete": deleteCount,
			"login":  loginCount,
		},
	})
}

// toAuditLogPublic converts an ActivityLog to its public representation
func toAuditLogPublic(log *model.ActivityLog) *AuditLogPublic {
	public := &AuditLogPublic{
		ID:        log.ID,
		Module:    log.Module,
		Action:    log.Action,
		Entity:    log.Entity,
		Timestamp: log.Timestamp,
		CreatedAt: log.CreatedAt,
	}

	// Set user ID
	if log.UserID.Valid {
		userID := uint(log.UserID.Int64)
		public.UserID = &userID
	}

	// Set user
	if log.User != nil {
		public.User = toUserPublic(log.User)
	}

	// Set entity ID
	if log.EntityID.Valid {
		entityID := uint(log.EntityID.Int64)
		public.EntityID = &entityID
	}

	// Parse changes JSON
	if log.Changes.Valid && log.Changes.String != "" {
		var changes map[string]interface{}
		if err := json.Unmarshal([]byte(log.Changes.String), &changes); err == nil {
			public.Changes = changes
		}
	}

	return public
}
