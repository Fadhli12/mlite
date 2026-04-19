// Package integration provides integration tests for mLITE API
package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/basoro/mlite-api/internal/config"
	"github.com/basoro/mlite-api/internal/database"
	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
	"github.com/basoro/mlite-api/internal/router"
	"github.com/basoro/mlite-api/internal/service/auth"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Test fixtures
var (
	testJWTSecret = "test-secret-key-for-integration-tests"
	testDB        *gorm.DB
	testRouter    *gin.Engine
)

// setupTest initializes test database and router
func setupAuthTest(t *testing.T) (*gin.Engine, *gorm.DB, func()) {
	gin.SetMode(gin.TestMode)

	// Create in-memory SQLite database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogLevel(logger.Silent),
	})
	require.NoError(t, err)

	// Auto-migrate models
	err = db.AutoMigrate(&model.User{})
	require.NoError(t, err)

	// Create config
	cfg := &config.Config{
		JWTSecret:   testJWTSecret,
		DBDriver:    "sqlite",
		CORSOrigins: []string{"*"},
		UploadDir:   "./test-uploads",
	}

	// Create router
	r := gin.New()
	routerInstance, err := router.New(cfg, db)
	require.NoError(t, err)
	routerInstance.Setup(r)

	cleanup := func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	}

	return r, db, cleanup
}

// createTestUser creates a test user in the database
func createTestUser(db *gorm.DB, username, password string) (*model.User, error) {
	hashedPassword, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: username,
		Password: hashedPassword,
		Email:    username + "@test.com",
		Nama:     "Test User",
		Aktif:    true,
		DeptID:   1,
	}

	repo := repository.NewSQLiteUserRepository(db)
	if err := repo.Create(nil, user); err != nil {
		return nil, err
	}

	return user, nil
}

// loginTestUser logs in a test user and returns the token
func loginTestUser(t *testing.T, r *gin.Engine, username, password string) string {
	loginReq := map[string]string{
		"username": username,
		"password": password,
	}
	body, _ := json.Marshal(loginReq)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	data, ok := response["data"].(map[string]interface{})
	require.True(t, ok)

	token, ok := data["token"].(string)
	require.True(t, ok)

	return token
}

// TestLogin_Success tests successful login
func TestLogin_Success(t *testing.T) {
	r, db, cleanup := setupAuthTest(t)
	defer cleanup()

	// Create test user
	password := "testpassword123"
	_, err := createTestUser(db, "testuser", password)
	require.NoError(t, err)

	// Login request
	loginReq := map[string]string{
		"username": "testuser",
		"password": password,
	}
	body, _ := json.Marshal(loginReq)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	data := response["data"].(map[string]interface{})
	assert.NotEmpty(t, data["token"])
	assert.Contains(t, data, "user")
}

// TestLogin_InvalidCredentials tests login with invalid credentials
func TestLogin_InvalidCredentials(t *testing.T) {
	r, db, cleanup := setupAuthTest(t)
	defer cleanup()

	// Create test user
	_, err := createTestUser(db, "testuser", "correctpassword")
	require.NoError(t, err)

	tests := []struct {
		name     string
		username string
		password string
	}{
		{
			name:     "wrong password",
			username: "testuser",
			password: "wrongpassword",
		},
		{
			name:     "non-existent user",
			username: "nonexistent",
			password: "anypassword",
		},
		{
			name:     "empty username",
			username: "",
			password: "anypassword",
		},
		{
			name:     "empty password",
			username: "testuser",
			password: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loginReq := map[string]string{
				"username": tt.username,
				"password": tt.password,
			}
			body, _ := json.Marshal(loginReq)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			// Should fail authentication
			assert.NotEqual(t, http.StatusOK, w.Code)
		})
	}
}

// TestLogin_InactiveUser tests login with inactive user
func TestLogin_InactiveUser(t *testing.T) {
	r, db, cleanup := setupAuthTest(t)
	defer cleanup()

	// Create inactive user
	hashedPassword, err := auth.HashPassword("testpassword123")
	require.NoError(t, err)

	user := &model.User{
		Username: "inactiveuser",
		Password: hashedPassword,
		Email:    "inactive@test.com",
		Nama:     "Inactive User",
		Aktif:    false, // Inactive user
		DeptID:   1,
	}

	repo := repository.NewSQLiteUserRepository(db)
	err = repo.Create(nil, user)
	require.NoError(t, err)

	// Login request
	loginReq := map[string]string{
		"username": "inactiveuser",
		"password": "testpassword123",
	}
	body, _ := json.Marshal(loginReq)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Should fail authentication
	assert.NotEqual(t, http.StatusOK, w.Code)
}

// TestRefreshToken_Success tests token refresh
func TestRefreshToken_Success(t *testing.T) {
	r, db, cleanup := setupAuthTest(t)
	defer cleanup()

	// Create test user
	password := "testpassword123"
	_, err := createTestUser(db, "testuser", password)
	require.NoError(t, err)

	// Login first to get token
	token := loginTestUser(t, r, "testuser", password)

	// Refresh token
	refreshReq := map[string]string{
		"token": token,
	}
	body, _ := json.Marshal(refreshReq)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	data := response["data"].(map[string]interface{})
	assert.NotEmpty(t, data["token"])
	// New token should be different from old token
	assert.NotEqual(t, token, data["token"])
}

// TestRefreshToken_InvalidToken tests refresh with invalid token
func TestRefreshToken_InvalidToken(t *testing.T) {
	r, _, cleanup := setupAuthTest(t)
	defer cleanup()

	refreshReq := map[string]string{
		"token": "invalid-token-string",
	}
	body, _ := json.Marshal(refreshReq)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Should fail
	assert.NotEqual(t, http.StatusOK, w.Code)
}

// TestProtectedEndpoint_ValidToken tests accessing protected endpoint with valid token
func TestProtectedEndpoint_ValidToken(t *testing.T) {
	r, db, cleanup := setupAuthTest(t)
	defer cleanup()

	// Create test user
	password := "testpassword123"
	_, err := createTestUser(db, "testuser", password)
	require.NoError(t, err)

	// Login to get token
	token := loginTestUser(t, r, "testuser", password)

	// Access protected endpoint
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
}

// TestProtectedEndpoint_InvalidToken tests accessing protected endpoint with invalid token
func TestProtectedEndpoint_InvalidToken(t *testing.T) {
	r, _, cleanup := setupAuthTest(t)
	defer cleanup()

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
	}{
		{
			name:           "no token",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid token format",
			authHeader:     "InvalidFormat",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid token",
			authHeader:     "Bearer invalid-token",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "empty bearer token",
			authHeader:     "Bearer ",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// TestProtectedEndpoint_ExpiredToken tests accessing protected endpoint with expired token
func TestProtectedEndpoint_ExpiredToken(t *testing.T) {
	r, _, cleanup := setupAuthTest(t)
	defer cleanup()

	// Create JWT service with very short expiry
	jwtService, err := auth.NewJWTService(testJWTSecret, 1*time.Millisecond)
	require.NoError(t, err)

	// Generate token that will expire immediately
	token, err := jwtService.GenerateToken(1, "testuser", "test@test.com", 1, "user")
	require.NoError(t, err)

	// Wait for token to expire
	time.Sleep(10 * time.Millisecond)

	// Try to access protected endpoint
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Should fail with unauthorized
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestLogout tests user logout
func TestLogout(t *testing.T) {
	r, db, cleanup := setupAuthTest(t)
	defer cleanup()

	// Create test user
	password := "testpassword123"
	_, err := createTestUser(db, "testuser", password)
	require.NoError(t, err)

	// Login to get token
	token := loginTestUser(t, r, "testuser", password)

	// Logout
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
}

// TestHealthEndpoint tests the health check endpoint
func TestHealthEndpoint(t *testing.T) {
	r, _, cleanup := setupAuthTest(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Contains(t, response, "status")
	assert.Equal(t, "healthy", response["status"])
}

// TestReadinessEndpoint tests the readiness check endpoint
func TestReadyEndpoint(t *testing.T) {
	r, _, cleanup := setupAuthTest(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// TestLivenessEndpoint tests the liveness check endpoint
func TestLiveEndpoint(t *testing.T) {
	r, _, cleanup := setupAuthTest(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/live", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
