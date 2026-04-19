// Package auth provides authentication services for mLITE API
package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewJWTService(t *testing.T) {
	tests := []struct {
		name      string
		secretKey string
		expiry    time.Duration
		wantErr   error
	}{
		{
			name:      "valid secret key",
			secretKey: "my-secret-key",
			expiry:    24 * time.Hour,
			wantErr:   nil,
		},
		{
			name:      "empty secret key",
			secretKey: "",
			expiry:    24 * time.Hour,
			wantErr:   ErrEmptySecret,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, err := NewJWTService(tt.secretKey, tt.expiry)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, service)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, service)
			}
		})
	}
}

func TestJWTService_GenerateToken(t *testing.T) {
	service, err := NewJWTService("test-secret-key", 24*time.Hour)
	require.NoError(t, err)

	tests := []struct {
		name     string
		userID   uint
		username string
		email    string
		deptID   uint
		role     string
		wantErr  bool
	}{
		{
			name:     "valid token generation",
			userID:   1,
			username: "testuser",
			email:    "test@example.com",
			deptID:   1,
			role:     "user",
			wantErr:  false,
		},
		{
			name:     "minimal fields",
			userID:   2,
			username: "minimal",
			email:    "",
			deptID:   0,
			role:     "admin",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := service.GenerateToken(tt.userID, tt.username, tt.email, tt.deptID, tt.role)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
				assert.Contains(t, token, ".") // JWT has 3 parts separated by dots
			}
		})
	}
}

func TestJWTService_ValidateToken(t *testing.T) {
	service, err := NewJWTService("test-secret-key", 24*time.Hour)
	require.NoError(t, err)

	tests := []struct {
		name        string
		setup       func() string
		wantErr     error
		checkClaims func(*testing.T, *Claims)
	}{
		{
			name: "valid token",
			setup: func() string {
				token, _ := service.GenerateToken(1, "testuser", "test@example.com", 1, "user")
				return token
			},
			wantErr: nil,
			checkClaims: func(t *testing.T, claims *Claims) {
				assert.Equal(t, uint(1), claims.UserID)
				assert.Equal(t, "testuser", claims.Username)
				assert.Equal(t, "test@example.com", claims.Email)
				assert.Equal(t, uint(1), claims.DeptID)
				assert.Equal(t, "user", claims.Role)
			},
		},
		{
			name: "empty token",
			setup: func() string {
				return ""
			},
			wantErr: ErrInvalidToken,
		},
		{
			name: "invalid token format",
			setup: func() string {
				return "invalid-token"
			},
			wantErr: ErrInvalidToken,
		},
		{
			name: "token signed with different secret",
			setup: func() string {
				otherService, _ := NewJWTService("different-secret", 24*time.Hour)
				token, _ := otherService.GenerateToken(1, "testuser", "test@example.com", 1, "user")
				return token
			},
			wantErr: ErrInvalidToken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := tt.setup()
			claims, err := service.ValidateToken(token)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, claims)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, claims)
				if tt.checkClaims != nil {
					tt.checkClaims(t, claims)
				}
			}
		})
	}
}

func TestJWTService_RefreshToken(t *testing.T) {
	service, err := NewJWTService("test-secret-key", 24*time.Hour)
	require.NoError(t, err)

	t.Run("refresh valid token", func(t *testing.T) {
		// Generate initial token
		token, err := service.GenerateToken(1, "testuser", "test@example.com", 1, "user")
		require.NoError(t, err)

		// Refresh token
		refreshedToken, err := service.RefreshToken(token)
		assert.NoError(t, err)
		assert.NotEmpty(t, refreshedToken)
		assert.NotEqual(t, token, refreshedToken)

		// Validate refreshed token
		claims, err := service.ValidateToken(refreshedToken)
		assert.NoError(t, err)
		assert.Equal(t, uint(1), claims.UserID)
		assert.Equal(t, "testuser", claims.Username)
	})

	t.Run("refresh invalid token", func(t *testing.T) {
		_, err := service.RefreshToken("invalid-token")
		assert.Error(t, err)
	})
}

func TestJWTService_SetExpiry(t *testing.T) {
	service, err := NewJWTService("test-secret-key", 24*time.Hour)
	require.NoError(t, err)

	// Change expiry
	newExpiry := 1 * time.Hour
	service.SetExpiry(newExpiry)

	// Generate token
	token, err := service.GenerateToken(1, "testuser", "test@example.com", 1, "user")
	require.NoError(t, err)

	// Validate and check expiry
	claims, err := service.ValidateToken(token)
	require.NoError(t, err)

	// Verify expiry is roughly correct (allowing some tolerance for timing)
	expectedExpiry := time.Now().Add(newExpiry)
	assert.WithinDuration(t, expectedExpiry, claims.ExpiresAt.Time, 5*time.Second)
}

func TestJWTService_SetIssuer(t *testing.T) {
	service, err := NewJWTService("test-secret-key", 24*time.Hour)
	require.NoError(t, err)

	// Change issuer
	newIssuer := "custom-issuer"
	service.SetIssuer(newIssuer)

	// Generate token
	token, err := service.GenerateToken(1, "testuser", "test@example.com", 1, "user")
	require.NoError(t, err)

	// Validate and check issuer
	claims, err := service.ValidateToken(token)
	require.NoError(t, err)

	assert.Equal(t, newIssuer, claims.Issuer)
}

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "valid password",
			password: "mypassword123",
			wantErr:  false,
		},
		{
			name:     "empty password",
			password: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashPassword(tt.password)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, hash)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, hash)
				assert.NotEqual(t, tt.password, hash)
				assert.Len(t, hash, 60) // bcrypt hashes are always 60 characters
			}
		})
	}
}

func TestHashPasswordWithCost(t *testing.T) {
	tests := []struct {
		name     string
		password string
		cost     int
		wantErr  bool
	}{
		{
			name:     "cost within range minimum",
			password: "mypassword",
			cost:     MinCost,
			wantErr:  false,
		},
		{
			name:     "cost within range maximum",
			password: "mypassword",
			cost:     MaxCost,
			wantErr:  false,
		},
		{
			name:     "cost below minimum - should use default",
			password: "mypassword",
			cost:     MinCost - 1,
			wantErr:  false,
		},
		{
			name:     "cost above maximum - should use default",
			password: "mypassword",
			cost:     MaxCost + 1,
			wantErr:  false,
		},
		{
			name:     "empty password",
			password: "",
			cost:     DefaultCost,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashPasswordWithCost(tt.password, tt.cost)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, hash)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, hash)
			}
		})
	}
}

func TestVerifyPassword(t *testing.T) {
	password := "mypassword123"
	wrongPassword := "wrongpassword"

	hash, err := HashPassword(password)
	require.NoError(t, err)

	tests := []struct {
		name     string
		password string
		hash     string
		wantErr  error
	}{
		{
			name:     "correct password",
			password: password,
			hash:     hash,
			wantErr:  nil,
		},
		{
			name:     "wrong password",
			password: wrongPassword,
			hash:     hash,
			wantErr:  ErrInvalidCredential,
		},
		{
			name:     "empty password",
			password: "",
			hash:     hash,
			wantErr:  ErrInvalidCredential,
		},
		{
			name:     "empty hash",
			password: password,
			hash:     "",
			wantErr:  ErrInvalidCredential,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := VerifyPassword(tt.password, tt.hash)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Benchmark tests
func BenchmarkJWTService_GenerateToken(b *testing.B) {
	service, _ := NewJWTService("test-secret-key", 24*time.Hour)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.GenerateToken(1, "testuser", "test@example.com", 1, "user")
	}
}

func BenchmarkJWTService_ValidateToken(b *testing.B) {
	service, _ := NewJWTService("test-secret-key", 24*time.Hour)
	token, _ := service.GenerateToken(1, "testuser", "test@example.com", 1, "user")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.ValidateToken(token)
	}
}

func BenchmarkHashPassword(b *testing.B) {
	password := "testpassword123"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = HashPassword(password)
	}
}

func BenchmarkVerifyPassword(b *testing.B) {
	password := "testpassword123"
	hash, _ := HashPassword(password)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = VerifyPassword(password, hash)
	}
}
