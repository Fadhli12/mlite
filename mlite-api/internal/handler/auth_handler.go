// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/internal/service/auth"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication requests
type AuthHandler struct {
	userService *service.UserService
	jwtService  *auth.JWTService
}

// NewAuthHandler creates a new AuthHandler instance
func NewAuthHandler(userService *service.UserService, jwtService *auth.JWTService) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		jwtService:  jwtService,
	}
}

// LoginRequest represents the login request body
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents the login response
type LoginResponse struct {
	Token     string      `json:"token"`
	ExpiresAt time.Time   `json:"expires_at"`
	User      *UserPublic `json:"user"`
}

// UserPublic represents user data safe for public exposure
type UserPublic struct {
	ID        uint   `json:"id"`
	Username  string `json:"username"`
	Nama      string `json:"nama"`
	Email     string `json:"email"`
	NoTelp    string `json:"no_telp,omitempty"`
	Jk        string `json:"jk,omitempty"`
	DeptID    uint   `json:"dept_id,omitempty"`
	Aktif     bool   `json:"aktif"`
	LastLogin string `json:"last_login,omitempty"`
}

// Login handles user login
// @Summary User login
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} util.Response{data=LoginResponse}
// @Failure 400 {object} util.Response
// @Failure 401 {object} util.Response
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload", "INVALID_REQUEST")
		return
	}

	token, user, err := h.userService.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		if err == service.ErrInvalidCredentials {
			util.Error(c, http.StatusUnauthorized, "Invalid username or password", "INVALID_CREDENTIALS")
			return
		}
		if err == service.ErrUserInactive {
			util.Error(c, http.StatusForbidden, "User account is inactive", "USER_INACTIVE")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Login failed", "LOGIN_ERROR")
		return
	}

	// Parse token to get expiry time
	claims, err := h.jwtService.ValidateToken(token)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to validate token", "TOKEN_ERROR")
		return
	}

	expiresAt := time.Unix(claims.ExpiresAt.Unix(), 0)

	response := LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      toUserPublic(user),
	}

	util.Success(c, response)
}

// Logout handles user logout
// @Summary User logout
// @Description Logout user (client-side token discard)
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	// JWT tokens are stateless, so logout is handled client-side
	// In a real implementation, you might want to blacklist the token

	util.Success(c, gin.H{
		"message": "Successfully logged out",
	})
}

// RefreshRequest represents the refresh token request body
type RefreshRequest struct {
	Token string `json:"token" binding:"required"`
}

// RefreshToken handles token refresh
// @Summary Refresh token
// @Description Refresh JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RefreshRequest true "Refresh token"
// @Success 200 {object} util.Response{data=map[string]string}
// @Failure 400 {object} util.Response
// @Failure 401 {object} util.Response
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload", "INVALID_REQUEST")
		return
	}

	newToken, err := h.userService.RefreshToken(c.Request.Context(), req.Token)
	if err != nil {
		util.Error(c, http.StatusUnauthorized, "Invalid or expired token", "INVALID_TOKEN")
		return
	}

	// Parse token to get expiry time
	claims, err := h.jwtService.ValidateToken(newToken)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to validate token", "TOKEN_ERROR")
		return
	}

	expiresAt := time.Unix(claims.ExpiresAt.Unix(), 0)

	util.Success(c, gin.H{
		"token":      newToken,
		"expires_at": expiresAt,
	})
}

// GetMe returns current user information
// @Summary Get current user
// @Description Get authenticated user information
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=UserPublic}
// @Failure 401 {object} util.Response
// @Router /api/v1/auth/me [get]
func (h *AuthHandler) GetMe(c *gin.Context) {
	claims, exists := auth.GetClaims(c)
	if !exists {
		util.Error(c, http.StatusUnauthorized, "Unauthorized", "UNAUTHORIZED")
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), claims.UserID)
	if err != nil {
		util.Error(c, http.StatusNotFound, "User not found", "USER_NOT_FOUND")
		return
	}

	util.Success(c, toUserPublic(user))
}

// toUserPublic converts model.User to UserPublic (safe for JSON response)
func toUserPublic(user *model.User) *UserPublic {
	var lastLogin string
	if user.LastLogin != nil {
		lastLogin = user.LastLogin.Format(time.RFC3339)
	}
	return &UserPublic{
		ID:        user.ID,
		Username:  user.Username,
		Nama:      user.Nama,
		Email:     user.Email,
		NoTelp:    user.NoTelp,
		Jk:        user.Jk,
		DeptID:    user.DeptID,
		Aktif:     user.Aktif,
		LastLogin: lastLogin,
	}
}
