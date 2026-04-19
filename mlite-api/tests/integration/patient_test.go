// Package integration provides integration tests for mLITE API
package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
	"github.com/basoro/mlite-api/internal/service/auth"
)

// setupPatientTest initializes test environment for patient tests
func setupPatientTest(t *testing.T) (*gin.Engine, *gorm.DB, string, func()) {
	gin.SetMode(gin.TestMode)

	// Create in-memory SQLite database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	// Auto-migrate models
	err = db.AutoMigrate(&model.User{}, &model.Patient{})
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

	// Create test user and get token
	password := "testpassword123"
	_, err = createTestUser(db, "testuser", password)
	require.NoError(t, err)

	token := loginTestUser(t, r, "testuser", password)

	cleanup := func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	}

	return r, db, token, cleanup
}

// createTestPatient creates a test patient in the database
func createTestPatient(db *gorm.DB, noRkmMedis, nmPasien string) (*model.Patient, error) {
	patient := &model.Patient{
		NoRkmMedis: noRkmMedis,
		NmPasien:   nmPasien,
		JK:         "L",
		TglLahir:   "1990-01-01",
		Alamat:     "Test Address",
		TglDaftar:  "2024-01-01",
	}

	repo := repository.NewSQLitePatientRepository(db)
	err := repo.Create(nil, patient)
	if err != nil {
		return nil, err
	}

	return patient, nil
}

// TestCreatePatient_Success tests successful patient creation
func TestCreatePatient_Success(t *testing.T) {
	r, _, token, cleanup := setupPatientTest(t)
	defer cleanup()

	patientReq := map[string]interface{}{
		"nm_pasien":  "John Doe",
		"jk":         "L",
		"tgl_lahir":  "1990-01-01",
		"alamat":     "123 Main St",
		"tgl_daftar": "2024-01-01",
		"no_tlp":     "081234567890",
	}
	body, _ := json.Marshal(patientReq)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/patients", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	data := response["data"].(map[string]interface{})
	assert.NotEmpty(t, data["no_rkm_medis"])
	assert.Equal(t, "John Doe", data["nm_pasien"])
}

// TestCreatePatient_ValidationError tests patient creation with validation errors
func TestCreatePatient_ValidationError(t *testing.T) {
	r, _, token, cleanup := setupPatientTest(t)
	defer cleanup()

	tests := []struct {
		name    string
		payload map[string]interface{}
	}{
		{
			name: "missing patient name",
			payload: map[string]interface{}{
				"jk":        "L",
				"tgl_lahir": "1990-01-01",
			},
		},
		{
			name: "empty patient name",
			payload: map[string]interface{}{
				"nm_pasien": "",
				"jk":        "L",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.payload)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/patients", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			// Should fail validation
			assert.NotEqual(t, http.StatusCreated, w.Code)
		})
	}
}

// TestCreatePatient_Unauthorized tests patient creation without authentication
func TestCreatePatient_Unauthorized(t *testing.T) {
	r, _, _, cleanup := setupPatientTest(t)
	defer cleanup()

	patientReq := map[string]interface{}{
		"nm_pasien": "John Doe",
		"jk":        "L",
	}
	body, _ := json.Marshal(patientReq)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/patients", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Should return unauthorized
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestGetPatient_Success tests successful patient retrieval
func TestGetPatient_Success(t *testing.T) {
	r, db, token, cleanup := setupPatientTest(t)
	defer cleanup()

	// Create test patient
	patient, err := createTestPatient(db, "000001", "Test Patient")
	require.NoError(t, err)

	// Get patient
	req := httptest.NewRequest(http.MethodGet, "/api/v1/patients/"+patient.NoRkmMedis, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	data := response["data"].(map[string]interface{})
	assert.Equal(t, patient.NoRkmMedis, data["no_rkm_medis"])
	assert.Equal(t, patient.NmPasien, data["nm_pasien"])
}

// TestGetPatient_NotFound tests patient retrieval with non-existent ID
func TestGetPatient_NotFound(t *testing.T) {
	r, _, token, cleanup := setupPatientTest(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/patients/999999", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Should return not found
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TestListPatients_Success tests successful patient listing
func TestListPatients_Success(t *testing.T) {
	r, db, token, cleanup := setupPatientTest(t)
	defer cleanup()

	// Create multiple test patients
	for i := 1; i <= 3; i++ {
		_, err := createTestPatient(db, string(rune('0'+i))+string(rune('0'+i))+string(rune('0'+i))+string(rune('0'+i)), "Patient "+string(rune('0'+i)))
		require.NoError(t, err)
	}

	// List patients
	req := httptest.NewRequest(http.MethodGet, "/api/v1/patients?page=1&per_page=10", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	data := response["data"].([]interface{})
	assert.GreaterOrEqual(t, len(data), 3)

	// Check pagination
	meta := response["meta"].(map[string]interface{})
	assert.Contains(t, meta, "total")
	assert.Contains(t, meta, "page")
	assert.Contains(t, meta, "per_page")
}

// TestListPatients_WithSearch tests patient listing with search
func TestListPatients_WithSearch(t *testing.T) {
	r, db, token, cleanup := setupPatientTest(t)
	defer cleanup()

	// Create test patients
	_, _ = createTestPatient(db, "000001", "John Smith")
	_, _ = createTestPatient(db, "000002", "Jane Doe")
	_, _ = createTestPatient(db, "000003", "John Wick")

	// Search for patients with "John" in name
	req := httptest.NewRequest(http.MethodGet, "/api/v1/patients?search=John", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	data := response["data"].([]interface{})
	// Should only return patients with "John" in name
	for _, p := range data {
		patient := p.(map[string]interface{})
		assert.Contains(t, patient["nm_pasien"], "John")
	}
}

// TestUpdatePatient_Success tests successful patient update
func TestUpdatePatient_Success(t *testing.T) {
	r, db, token, cleanup := setupPatientTest(t)
	defer cleanup()

	// Create test patient
	patient, err := createTestPatient(db, "000001", "Original Name")
	require.NoError(t, err)

	// Update patient
	updateReq := map[string]interface{}{
		"nm_pasien": "Updated Name",
		"alamat":    "New Address",
	}
	body, _ := json.Marshal(updateReq)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/patients/"+patient.NoRkmMedis, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	data := response["data"].(map[string]interface{})
	assert.Equal(t, "Updated Name", data["nm_pasien"])
	assert.Equal(t, "New Address", data["alamat"])
}

// TestUpdatePatient_NotFound tests patient update with non-existent ID
func TestUpdatePatient_NotFound(t *testing.T) {
	r, _, token, cleanup := setupPatientTest(t)
	defer cleanup()

	updateReq := map[string]interface{}{
		"nm_pasien": "Updated Name",
	}
	body, _ := json.Marshal(updateReq)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/patients/999999", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Should return not found
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TestDeletePatient_Success tests successful patient deletion
func TestDeletePatient_Success(t *testing.T) {
	r, db, token, cleanup := setupPatientTest(t)
	defer cleanup()

	// Create test patient
	patient, err := createTestPatient(db, "000001", "To Be Deleted")
	require.NoError(t, err)

	// Delete patient
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/patients/"+patient.NoRkmMedis, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	// Verify patient is deleted (soft delete)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/patients/"+patient.NoRkmMedis, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Should return not found
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TestRestorePatient_Success tests successful patient restoration
func TestRestorePatient_Success(t *testing.T) {
	r, db, token, cleanup := setupPatientTest(t)
	defer cleanup()

	// Create and soft delete patient
	patient, err := createTestPatient(db, "000001", "To Be Restored")
	require.NoError(t, err)

	repo := repository.NewSQLitePatientRepository(db)
	err = repo.Delete(nil, patient.NoRkmMedis)
	require.NoError(t, err)

	// Restore patient
	req := httptest.NewRequest(http.MethodPost, "/api/v1/patients/"+patient.NoRkmMedis+"/restore", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	// Verify patient is restored
	req = httptest.NewRequest(http.MethodGet, "/api/v1/patients/"+patient.NoRkmMedis, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// TestGeneratePatientID_Success tests successful patient ID generation
func TestGeneratePatientID_Success(t *testing.T) {
	r, _, token, cleanup := setupPatientTest(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/patients/generate-id", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	data := response["data"].(map[string]interface{})
	assert.NotEmpty(t, data["no_rkm_medis"])
	assert.Regexp(t, "^[0-9]+$", data["no_rkm_medis"]) // Should be numeric
}

// TestPatientEndpoints_RequireAuth tests that all patient endpoints require authentication
func TestPatientEndpoints_RequireAuth(t *testing.T) {
	r, _, _, cleanup := setupPatientTest(t)
	defer cleanup()

	endpoints := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/patients"},
		{http.MethodPost, "/api/v1/patients"},
		{http.MethodPost, "/api/v1/patients/generate-id"},
		{http.MethodGet, "/api/v1/patients/000001"},
		{http.MethodPut, "/api/v1/patients/000001"},
		{http.MethodDelete, "/api/v1/patients/000001"},
		{http.MethodPost, "/api/v1/patients/000001/restore"},
	}

	for _, endpoint := range endpoints {
		t.Run(endpoint.method+" "+endpoint.path, func(t *testing.T) {
			var body bytes.Reader
			if endpoint.method == http.MethodPost || endpoint.method == http.MethodPut {
				body = *bytes.NewReader([]byte("{}"))
			}

			req := httptest.NewRequest(endpoint.method, endpoint.path, &body)
			if endpoint.method == http.MethodPost || endpoint.method == http.MethodPut {
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			// Should return unauthorized
			assert.Equal(t, http.StatusUnauthorized, w.Code, "Endpoint %s %s should require auth", endpoint.method, endpoint.path)
		})
	}
}
