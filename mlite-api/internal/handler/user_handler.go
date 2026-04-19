// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/internal/service/auth"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// UserHandler handles user management requests
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler creates a new UserHandler instance
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// CreateUserRequest represents the create user request body
type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6"`
	Nama     string `json:"nama" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	NoTelp   string `json:"no_telp"`
	Jk       string `json:"jk"`      // Jenis Kelamin: L/P
	DeptID   uint   `json:"dept_id"` // Department ID
	Aktif    *bool  `json:"aktif"`   // Active status (pointer for optional)
}

// UpdateUserRequest represents the update user request body
type UpdateUserRequest struct {
	Username string `json:"username" binding:"omitempty,min=3,max=50"`
	Password string `json:"password" binding:"omitempty,min=6"`
	Nama     string `json:"nama"`
	Email    string `json:"email" binding:"omitempty,email"`
	NoTelp   string `json:"no_telp"`
	Jk       string `json:"jk"`
	DeptID   *uint  `json:"dept_id"`
	Aktif    *bool  `json:"aktif"`
}

// UserListQuery represents query parameters for listing users
type UserListQuery struct {
	Page    int    `form:"page,default=1"`
	PerPage int    `form:"perPage,default=10"`
	Search  string `form:"search"`
}

// CreateUser handles creating a new user
// @Summary Create user
// @Description Create a new user
// @Tags admin/users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateUserRequest true "User data"
// @Success 201 {object} util.Response{data=UserPublic}
// @Failure 400 {object} util.Response
// @Failure 409 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/admin/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	user := &model.User{
		Username: req.Username,
		Password: req.Password,
		Nama:     req.Nama,
		Email:    req.Email,
		NoTelp:   req.NoTelp,
		Jk:       req.Jk,
		DeptID:   req.DeptID,
	}

	// Set default active status
	if req.Aktif != nil {
		user.Aktif = *req.Aktif
	} else {
		user.Aktif = true
	}

	if err := h.userService.CreateUser(c.Request.Context(), user); err != nil {
		if err == service.ErrUsernameExists {
			util.Error(c, http.StatusConflict, "Username already exists", "USERNAME_EXISTS")
			return
		}
		if err == service.ErrEmailExists {
			util.Error(c, http.StatusConflict, "Email already exists", "EMAIL_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create user: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    toUserPublic(user),
		Message: "User created successfully",
	})
}

// GetUser handles retrieving a user by ID
// @Summary Get user
// @Description Get user by ID
// @Tags admin/users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} util.Response{data=UserPublic}
// @Failure 404 {object} util.Response
// @Router /api/v1/admin/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid user ID", "INVALID_ID")
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		util.Error(c, http.StatusNotFound, "User not found", "USER_NOT_FOUND")
		return
	}

	util.Success(c, toUserPublic(user))
}

// ListUsers handles listing users with pagination and search
// @Summary List users
// @Description List users with pagination and search
// @Tags admin/users
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param search query string false "Search term"
// @Success 200 {object} util.PaginatedResponse{data=[]UserPublic}
// @Router /api/v1/admin/users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	var query UserListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid query parameters", "INVALID_QUERY")
		return
	}

	// Set defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 || query.PerPage > 100 {
		query.PerPage = 10
	}

	users, total, err := h.userService.ListUsers(c.Request.Context(), query.Page, query.PerPage, query.Search)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch users", "FETCH_ERROR")
		return
	}

	// Convert to public format
	publicUsers := make([]UserPublic, len(users))
	for i, user := range users {
		publicUsers[i] = *toUserPublic(&user)
	}

	util.Paginated(c, publicUsers, query.Page, query.PerPage, int(total))
}

// UpdateUser handles updating a user
// @Summary Update user
// @Description Update user by ID
// @Tags admin/users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Param request body UpdateUserRequest true "User data"
// @Success 200 {object} util.Response{data=UserPublic}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Failure 409 {object} util.Response
// @Router /api/v1/admin/users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid user ID", "INVALID_ID")
		return
	}

	// Get existing user
	user, err := h.userService.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		util.Error(c, http.StatusNotFound, "User not found", "USER_NOT_FOUND")
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update fields if provided
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Password != "" {
		user.Password = req.Password // Will be hashed in service
	}
	if req.Nama != "" {
		user.Nama = req.Nama
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.NoTelp != "" {
		user.NoTelp = req.NoTelp
	}
	if req.Jk != "" {
		user.Jk = req.Jk
	}
	if req.DeptID != nil {
		user.DeptID = *req.DeptID
	}
	if req.Aktif != nil {
		user.Aktif = *req.Aktif
	}

	if err := h.userService.UpdateUser(c.Request.Context(), user); err != nil {
		if err == service.ErrUsernameExists {
			util.Error(c, http.StatusConflict, "Username already exists", "USERNAME_EXISTS")
			return
		}
		if err == service.ErrEmailExists {
			util.Error(c, http.StatusConflict, "Email already exists", "EMAIL_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to update user: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, toUserPublic(user))
}

// DeleteUser handles deleting a user
// @Summary Delete user
// @Description Soft delete user by ID
// @Tags admin/users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/admin/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid user ID", "INVALID_ID")
		return
	}

	if err := h.userService.DeleteUser(c.Request.Context(), uint(id)); err != nil {
		if err == service.ErrUserNotFound {
			util.Error(c, http.StatusNotFound, "User not found", "USER_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete user", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "User deleted successfully",
	})
}

// RestoreUser handles restoring a soft-deleted user
// @Summary Restore user
// @Description Restore soft-deleted user by ID
// @Tags admin/users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} util.Response{data=UserPublic}
// @Failure 404 {object} util.Response
// @Router /api/v1/admin/users/{id}/restore [post]
func (h *UserHandler) RestoreUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid user ID", "INVALID_ID")
		return
	}

	if err := h.userService.RestoreUser(c.Request.Context(), uint(id)); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to restore user", "RESTORE_ERROR")
		return
	}

	// Get the restored user
	user, err := h.userService.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		util.Error(c, http.StatusNotFound, "User not found after restore", "USER_NOT_FOUND")
		return
	}

	util.Success(c, toUserPublic(user))
}

// GetProfile handles retrieving the current user's profile
// @Summary Get user profile
// @Description Get authenticated user's profile
// @Tags user
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=UserPublic}
// @Failure 401 {object} util.Response
// @Router /api/v1/user/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	claims, exists := auth.GetClaims(c)
	if !exists {
		util.Error(c, http.StatusUnauthorized, "Unauthorized", "UNAUTHORIZED")
		return
	}

	user, err := h.userService.GetUserProfile(c.Request.Context(), claims.UserID)
	if err != nil {
		util.Error(c, http.StatusNotFound, "User not found", "USER_NOT_FOUND")
		return
	}

	util.Success(c, toUserPublic(user))
}

// UpdateProfileRequest represents the update profile request body
type UpdateProfileRequest struct {
	Nama   string `json:"nama"`
	Email  string `json:"email" binding:"omitempty,email"`
	NoTelp string `json:"no_telp"`
	Jk     string `json:"jk"`
}

// UpdateProfile handles updating the current user's profile
// @Summary Update user profile
// @Description Update authenticated user's profile
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateProfileRequest true "Profile data"
// @Success 200 {object} util.Response{data=UserPublic}
// @Failure 400 {object} util.Response
// @Failure 401 {object} util.Response
// @Router /api/v1/user/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	claims, exists := auth.GetClaims(c)
	if !exists {
		util.Error(c, http.StatusUnauthorized, "Unauthorized", "UNAUTHORIZED")
		return
	}

	// Get existing user
	user, err := h.userService.GetByID(c.Request.Context(), claims.UserID)
	if err != nil {
		util.Error(c, http.StatusNotFound, "User not found", "USER_NOT_FOUND")
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Update fields if provided
	if req.Nama != "" {
		user.Nama = req.Nama
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.NoTelp != "" {
		user.NoTelp = req.NoTelp
	}
	if req.Jk != "" {
		user.Jk = req.Jk
	}

	// Update timestamp
	user.UpdatedAt = time.Now()

	if err := h.userService.UpdateUser(c.Request.Context(), user); err != nil {
		if err == service.ErrEmailExists {
			util.Error(c, http.StatusConflict, "Email already exists", "EMAIL_EXISTS")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to update profile: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, toUserPublic(user))
}

// ChangePasswordRequest represents the change password request body
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

// ChangePassword handles changing the current user's password
// @Summary Change password
// @Description Change authenticated user's password
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ChangePasswordRequest true "Password data"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 401 {object} util.Response
// @Router /api/v1/user/password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	claims, exists := auth.GetClaims(c)
	if !exists {
		util.Error(c, http.StatusUnauthorized, "Unauthorized", "UNAUTHORIZED")
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Get user
	user, err := h.userService.GetByID(c.Request.Context(), claims.UserID)
	if err != nil {
		util.Error(c, http.StatusNotFound, "User not found", "USER_NOT_FOUND")
		return
	}

	// Verify current password
	if err := auth.VerifyPassword(req.CurrentPassword, user.Password); err != nil {
		util.Error(c, http.StatusBadRequest, "Current password is incorrect", "INVALID_PASSWORD")
		return
	}

	// Update password
	if err := h.userService.UpdatePassword(c.Request.Context(), claims.UserID, req.NewPassword); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update password", "UPDATE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Password changed successfully",
	})
}
