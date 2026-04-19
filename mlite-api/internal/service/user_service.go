// Package service provides business logic layer for mLITE API
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
	"github.com/basoro/mlite-api/internal/service/auth"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrUsernameExists     = errors.New("username already exists")
	ErrEmailExists        = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserInactive       = errors.New("user account is inactive")
)

// UserService provides business logic for user operations
type UserService struct {
	repo       repository.UserRepository
	jwtService *auth.JWTService
}

// NewUserService creates a new UserService instance
func NewUserService(repo repository.UserRepository, jwtService *auth.JWTService) *UserService {
	return &UserService{
		repo:       repo,
		jwtService: jwtService,
	}
}

// CreateUser creates a new user with hashed password
func (s *UserService) CreateUser(ctx context.Context, user *model.User) error {
	// Validate required fields
	if user.Username == "" {
		return errors.New("username is required")
	}
	if user.Password == "" {
		return errors.New("password is required")
	}

	// Check if username already exists
	exists, err := s.repo.ExistsByUsername(ctx, user.Username)
	if err != nil {
		return fmt.Errorf("failed to check username existence: %w", err)
	}
	if exists {
		return ErrUsernameExists
	}

	// Check if email already exists (if provided)
	if user.Email != "" {
		exists, err = s.repo.ExistsByEmail(ctx, user.Email)
		if err != nil {
			return fmt.Errorf("failed to check email existence: %w", err)
		}
		if exists {
			return ErrEmailExists
		}
	}

	// Hash the password
	hashedPassword, err := auth.HashPassword(user.Password)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	user.Password = hashedPassword

	// Set default values
	if user.Aktif == false && user.ID == 0 {
		// Default to active for new users unless explicitly set
		user.Aktif = true
	}

	return s.repo.Create(ctx, user)
}

// Login authenticates a user and returns a JWT token
func (s *UserService) Login(ctx context.Context, username, password string) (string, *model.User, error) {
	// Get user by username
	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}

	// Check if user is active
	if !user.Aktif {
		return "", nil, ErrUserInactive
	}

	// Verify password
	if err := auth.VerifyPassword(password, user.Password); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	// Determine role based on department or other criteria
	role := s.determineRole(user)

	// Generate JWT token
	token, err := s.jwtService.GenerateToken(user.ID, user.Username, user.Email, user.DeptID, role)
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Update last login
	if err := s.repo.UpdateLastLogin(ctx, user.ID); err != nil {
		// Log the error but don't fail the login
		// In a real application, you'd want proper logging
	}

	return token, user, nil
}

// Logout handles user logout (client-side token discard)
func (s *UserService) Logout(ctx context.Context, userID uint) error {
	// JWT tokens are stateless, so logout is handled client-side
	// This method exists for future extensions like token blacklisting
	return nil
}

// RefreshToken generates a new token from a valid token
func (s *UserService) RefreshToken(ctx context.Context, token string) (string, error) {
	newToken, err := s.jwtService.RefreshToken(token)
	if err != nil {
		return "", fmt.Errorf("failed to refresh token: %w", err)
	}
	return newToken, nil
}

// GetByID retrieves a user by ID
func (s *UserService) GetByID(ctx context.Context, id uint) (*model.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// GetByUsername retrieves a user by username
func (s *UserService) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// UpdateUser updates user information
func (s *UserService) UpdateUser(ctx context.Context, user *model.User) error {
	// Check if user exists
	existingUser, err := s.repo.GetByID(ctx, user.ID)
	if err != nil {
		return ErrUserNotFound
	}

	// Check if username is changed and if new username is taken
	if user.Username != existingUser.Username {
		exists, err := s.repo.ExistsByUsernameExcludeID(ctx, user.Username, user.ID)
		if err != nil {
			return fmt.Errorf("failed to check username existence: %w", err)
		}
		if exists {
			return ErrUsernameExists
		}
	}

	// Check if email is changed and if new email is taken
	if user.Email != "" && user.Email != existingUser.Email {
		exists, err := s.repo.ExistsByEmailExcludeID(ctx, user.Email, user.ID)
		if err != nil {
			return fmt.Errorf("failed to check email existence: %w", err)
		}
		if exists {
			return ErrEmailExists
		}
	}

	// Preserve password if not provided
	if user.Password == "" {
		user.Password = existingUser.Password
	} else {
		// Hash new password
		hashedPassword, err := auth.HashPassword(user.Password)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}
		user.Password = hashedPassword
	}

	return s.repo.Update(ctx, user)
}

// UpdatePassword updates user password
func (s *UserService) UpdatePassword(ctx context.Context, userID uint, newPassword string) error {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	hashedPassword, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user.Password = hashedPassword
	return s.repo.Update(ctx, user)
}

// DeleteUser soft-deletes a user
func (s *UserService) DeleteUser(ctx context.Context, id uint) error {
	// Check if user exists
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return ErrUserNotFound
	}

	return s.repo.Delete(ctx, id)
}

// RestoreUser restores a soft-deleted user
func (s *UserService) RestoreUser(ctx context.Context, id uint) error {
	return s.repo.Restore(ctx, id)
}

// ListUsers retrieves users with pagination
func (s *UserService) ListUsers(ctx context.Context, page, perPage int, search string) ([]model.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	return s.repo.List(ctx, page, perPage, search)
}

// GetUserProfile retrieves user profile by ID (without sensitive data)
func (s *UserService) GetUserProfile(ctx context.Context, id uint) (*model.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrUserNotFound
	}
	// Password is already excluded via JSON tag "-"
	return user, nil
}

// ValidateToken validates a JWT token and returns claims
func (s *UserService) ValidateToken(token string) (*auth.Claims, error) {
	return s.jwtService.ValidateToken(token)
}

// determineRole determines user role based on attributes
// This is a simplified implementation - extend based on actual requirements
func (s *UserService) determineRole(user *model.User) string {
	// Default role assignment logic
	// In a real system, this might come from a role table or permissions
	if user.DeptID == 0 {
		return "admin" // Department 0 might be admin
	}
	return "user"
}

// SetUserActive sets user active status
func (s *UserService) SetUserActive(ctx context.Context, id uint, active bool) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return ErrUserNotFound
	}

	user.Aktif = active
	return s.repo.Update(ctx, user)
}

// GetActiveUsers retrieves all active users
func (s *UserService) GetActiveUsers(ctx context.Context) ([]model.User, error) {
	// Using List with perPage=-1 to get all users
	// In production, consider adding a dedicated method
	users, _, err := s.repo.List(ctx, 1, 1000, "")
	if err != nil {
		return nil, fmt.Errorf("failed to get active users: %w", err)
	}

	// Filter active users
	var activeUsers []model.User
	for _, u := range users {
		if u.Aktif {
			activeUsers = append(activeUsers, u)
		}
	}

	return activeUsers, nil
}

// GetLastLogin retrieves user's last login time
func (s *UserService) GetLastLogin(ctx context.Context, id uint) (*time.Time, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user.LastLogin, nil
}
