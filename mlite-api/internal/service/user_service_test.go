// Package service provides business logic layer for mLITE API
package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
	"github.com/basoro/mlite-api/internal/service/auth"
)

// MockUserRepository is a mock implementation of UserRepository for testing
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uint) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) Restore(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) HardDelete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, page, perPage int, search string) ([]model.User, int64, error) {
	args := m.Called(ctx, page, perPage, search)
	return args.Get(0).([]model.User), args.Get(1).(int64), args.Error(2)
}

func (m *MockUserRepository) Count(ctx context.Context, search string) (int64, error) {
	args := m.Called(ctx, search)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockUserRepository) UpdateLastLogin(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	args := m.Called(ctx, username)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	args := m.Called(ctx, email)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepository) ExistsByUsernameExcludeID(ctx context.Context, username string, excludeID uint) (bool, error) {
	args := m.Called(ctx, username, excludeID)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepository) ExistsByEmailExcludeID(ctx context.Context, email string, excludeID uint) (bool, error) {
	args := m.Called(ctx, email, excludeID)
	return args.Bool(0), args.Error(1)
}

func setupTestUserService(t *testing.T) (*UserService, *MockUserRepository, *auth.JWTService) {
	mockRepo := new(MockUserRepository)
	jwtService, err := auth.NewJWTService("test-secret-key", 24*time.Hour)
	require.NoError(t, err)

	service := NewUserService(mockRepo, jwtService)
	return service, mockRepo, jwtService
}

func TestNewUserService(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtService, _ := auth.NewJWTService("test-secret-key", 24*time.Hour)

	service := NewUserService(mockRepo, jwtService)
	assert.NotNil(t, service)
}

func TestUserService_CreateUser(t *testing.T) {
	service, mockRepo, _ := setupTestUserService(t)
	ctx := context.Background()

	tests := []struct {
		name    string
		user    *model.User
		setup   func()
		wantErr error
	}{
		{
			name: "create user successfully",
			user: &model.User{
				Username: "testuser",
				Password: "password123",
				Email:    "test@example.com",
				Nama:     "Test User",
			},
			setup: func() {
				mockRepo.On("ExistsByUsername", ctx, "testuser").Return(false, nil)
				mockRepo.On("ExistsByEmail", ctx, "test@example.com").Return(false, nil)
				mockRepo.On("Create", ctx, mock.AnythingOfType("*model.User")).Return(nil)
			},
			wantErr: nil,
		},
		{
			name: "username already exists",
			user: &model.User{
				Username: "existinguser",
				Password: "password123",
			},
			setup: func() {
				mockRepo.On("ExistsByUsername", ctx, "existinguser").Return(true, nil)
			},
			wantErr: ErrUsernameExists,
		},
		{
			name: "email already exists",
			user: &model.User{
				Username: "newuser",
				Password: "password123",
				Email:    "existing@example.com",
			},
			setup: func() {
				mockRepo.On("ExistsByUsername", ctx, "newuser").Return(false, nil)
				mockRepo.On("ExistsByEmail", ctx, "existing@example.com").Return(true, nil)
			},
			wantErr: ErrEmailExists,
		},
		{
			name: "empty username",
			user: &model.User{
				Username: "",
				Password: "password123",
			},
			setup:   func() {},
			wantErr: errors.New("username is required"),
		},
		{
			name: "empty password",
			user: &model.User{
				Username: "testuser",
				Password: "",
			},
			setup:   func() {},
			wantErr: errors.New("password is required"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			err := service.CreateUser(ctx, tt.user)

			if tt.wantErr != nil {
				assert.Error(t, err)
				if tt.wantErr.Error() != "" {
					assert.Contains(t, err.Error(), tt.wantErr.Error())
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestUserService_Login(t *testing.T) {
	service, mockRepo, _ := setupTestUserService(t)
	ctx := context.Background()

	// Create a test user with hashed password
	password := "password123"
	hashedPassword, err := auth.HashPassword(password)
	require.NoError(t, err)

	testUser := &model.User{
		ID:       1,
		Username: "testuser",
		Password: hashedPassword,
		Email:    "test@example.com",
		Aktif:    true,
		DeptID:   1,
	}

	tests := []struct {
		name     string
		username string
		password string
		setup    func()
		wantErr  error
	}{
		{
			name:     "successful login",
			username: "testuser",
			password: password,
			setup: func() {
				mockRepo.On("GetByUsername", ctx, "testuser").Return(testUser, nil)
				mockRepo.On("UpdateLastLogin", ctx, uint(1)).Return(nil)
			},
			wantErr: nil,
		},
		{
			name:     "user not found",
			username: "nonexistent",
			password: "password123",
			setup: func() {
				mockRepo.On("GetByUsername", ctx, "nonexistent").Return(nil, errors.New("not found"))
			},
			wantErr: ErrInvalidCredentials,
		},
		{
			name:     "incorrect password",
			username: "testuser",
			password: "wrongpassword",
			setup: func() {
				mockRepo.On("GetByUsername", ctx, "testuser").Return(testUser, nil)
			},
			wantErr: ErrInvalidCredentials,
		},
		{
			name:     "inactive user",
			username: "inactiveuser",
			password: password,
			setup: func() {
				inactiveUser := &model.User{
					ID:       2,
					Username: "inactiveuser",
					Password: hashedPassword,
					Aktif:    false,
				}
				mockRepo.On("GetByUsername", ctx, "inactiveuser").Return(inactiveUser, nil)
			},
			wantErr: ErrUserInactive,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			token, user, err := service.Login(ctx, tt.username, tt.password)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, token)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
				assert.NotNil(t, user)
				assert.Equal(t, testUser.ID, user.ID)
			}
		})
	}
}

func TestUserService_GetByID(t *testing.T) {
	service, mockRepo, _ := setupTestUserService(t)
	ctx := context.Background()

	testUser := &model.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
	}

	tests := []struct {
		name    string
		userID  uint
		setup   func()
		wantErr error
	}{
		{
			name:   "user found",
			userID: 1,
			setup: func() {
				mockRepo.On("GetByID", ctx, uint(1)).Return(testUser, nil)
			},
			wantErr: nil,
		},
		{
			name:   "user not found",
			userID: 999,
			setup: func() {
				mockRepo.On("GetByID", ctx, uint(999)).Return(nil, errors.New("not found"))
			},
			wantErr: ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			user, err := service.GetByID(ctx, tt.userID)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.userID, user.ID)
			}
		})
	}
}

func TestUserService_GetByUsername(t *testing.T) {
	service, mockRepo, _ := setupTestUserService(t)
	ctx := context.Background()

	testUser := &model.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
	}

	tests := []struct {
		name     string
		username string
		setup    func()
		wantErr  error
	}{
		{
			name:     "user found",
			username: "testuser",
			setup: func() {
				mockRepo.On("GetByUsername", ctx, "testuser").Return(testUser, nil)
			},
			wantErr: nil,
		},
		{
			name:     "user not found",
			username: "nonexistent",
			setup: func() {
				mockRepo.On("GetByUsername", ctx, "nonexistent").Return(nil, errors.New("not found"))
			},
			wantErr: ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			user, err := service.GetByUsername(ctx, tt.username)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, user)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.username, user.Username)
			}
		})
	}
}

func TestUserService_UpdateUser(t *testing.T) {
	service, mockRepo, _ := setupTestUserService(t)
	ctx := context.Background()

	existingUser := &model.User{
		ID:       1,
		Username: "oldusername",
		Email:    "old@example.com",
		Password: "hashedpassword",
	}

	tests := []struct {
		name    string
		user    *model.User
		setup   func()
		wantErr error
	}{
		{
			name: "update user successfully",
			user: &model.User{
				ID:       1,
				Username: "newusername",
				Email:    "new@example.com",
			},
			setup: func() {
				mockRepo.On("GetByID", ctx, uint(1)).Return(existingUser, nil)
				mockRepo.On("ExistsByUsernameExcludeID", ctx, "newusername", uint(1)).Return(false, nil)
				mockRepo.On("ExistsByEmailExcludeID", ctx, "new@example.com", uint(1)).Return(false, nil)
				mockRepo.On("Update", ctx, mock.AnythingOfType("*model.User")).Return(nil)
			},
			wantErr: nil,
		},
		{
			name: "user not found",
			user: &model.User{
				ID:       999,
				Username: "testuser",
			},
			setup: func() {
				mockRepo.On("GetByID", ctx, uint(999)).Return(nil, errors.New("not found"))
			},
			wantErr: ErrUserNotFound,
		},
		{
			name: "username already taken",
			user: &model.User{
				ID:       1,
				Username: "existingusername",
			},
			setup: func() {
				mockRepo.On("GetByID", ctx, uint(1)).Return(existingUser, nil)
				mockRepo.On("ExistsByUsernameExcludeID", ctx, "existingusername", uint(1)).Return(true, nil)
			},
			wantErr: ErrUsernameExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			err := service.UpdateUser(ctx, tt.user)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestUserService_DeleteUser(t *testing.T) {
	service, mockRepo, _ := setupTestUserService(t)
	ctx := context.Background()

	testUser := &model.User{
		ID:       1,
		Username: "testuser",
	}

	tests := []struct {
		name    string
		userID  uint
		setup   func()
		wantErr error
	}{
		{
			name:   "delete user successfully",
			userID: 1,
			setup: func() {
				mockRepo.On("GetByID", ctx, uint(1)).Return(testUser, nil)
				mockRepo.On("Delete", ctx, uint(1)).Return(nil)
			},
			wantErr: nil,
		},
		{
			name:   "user not found",
			userID: 999,
			setup: func() {
				mockRepo.On("GetByID", ctx, uint(999)).Return(nil, errors.New("not found"))
			},
			wantErr: ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			err := service.DeleteUser(ctx, tt.userID)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestUserService_ListUsers(t *testing.T) {
	service, mockRepo, _ := setupTestUserService(t)
	ctx := context.Background()

	testUsers := []model.User{
		{ID: 1, Username: "user1"},
		{ID: 2, Username: "user2"},
	}

	tests := []struct {
		name     string
		page     int
		perPage  int
		search   string
		setup    func()
		wantErr  bool
		expected int
	}{
		{
			name:     "list users successfully",
			page:     1,
			perPage:  10,
			search:   "",
			setup:    func() {
				mockRepo.On("List", ctx, 1, 10, "").Return(testUsers, int64(2), nil)
			},
			wantErr:  false,
			expected: 2,
		},
		{
			name:     "invalid pagination - defaults applied",
			page:     0,
			perPage:  0,
			search:   "",
			setup: func() {
				mockRepo.On("List", ctx, 1, 10, "").Return(testUsers, int64(2), nil)
			},
			wantErr:  false,
			expected: 2,
		},
		{
			name:     "large perPage - capped at 100",
			page:     1,
			perPage:  200,
			search:   "",
			setup: func() {
				mockRepo.On("List", ctx, 1, 100, "").Return(testUsers, int64(2), nil)
			},
			wantErr:  false,
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			users, total, err := service.ListUsers(ctx, tt.page, tt.perPage, tt.search)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, users, tt.expected)
				assert.Equal(t, int64(2), total)
			}
		})
	}
}

func TestUserService_ValidateToken(t *testing.T) {
	service, mockRepo, jwtService := setupTestUserService(t)

	token, err := jwtService.GenerateToken(1, "testuser", "test@example.com", 1, "user")
	require.NoError(t, err)

	claims, err := service.ValidateToken(token)
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, uint(1), claims.UserID)

	// Test with invalid token
	_, err = service.ValidateToken("invalid-token")
	assert.Error(t, err)
}

// Mock repository should not be called for ValidateToken
_ = context.Background()
_ = mockRepo

func TestUserService_RefreshToken(t *testing.T) {
	service, mockRepo, jwtService := setupTestUserService(t)
	ctx := context.Background()

	t.Run("refresh valid token", func(t *testing.T) {
		token, err := jwtService.GenerateToken(1, "testuser", "test@example.com", 1, "user")
		require.NoError(t, err)

		refreshedToken, err := service.RefreshToken(ctx, token)
		assert.NoError(t, err)
		assert.NotEmpty(t, refreshedToken)
		assert.NotEqual(t, token, refreshedToken)
	})

	t.Run("refresh invalid token", func(t *testing.T) {
		_, err := service.RefreshToken(ctx, "invalid-token")
		assert.Error(t, err)
	})
}