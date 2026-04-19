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
)

// MockPatientRepository is a mock implementation of PatientRepository for testing
type MockPatientRepository struct {
	mock.Mock
}

func (m *MockPatientRepository) Create(ctx context.Context, patient *model.Patient) error {
	args := m.Called(ctx, patient)
	return args.Error(0)
}

func (m *MockPatientRepository) GetByNoRkmMedis(ctx context.Context, noRkmMedis string) (*model.Patient, error) {
	args := m.Called(ctx, noRkmMedis)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Patient), args.Error(1)
}

func (m *MockPatientRepository) Update(ctx context.Context, patient *model.Patient) error {
	args := m.Called(ctx, patient)
	return args.Error(0)
}

func (m *MockPatientRepository) Delete(ctx context.Context, noRkmMedis string) error {
	args := m.Called(ctx, noRkmMedis)
	return args.Error(0)
}

func (m *MockPatientRepository) Restore(ctx context.Context, noRkmMedis string) error {
	args := m.Called(ctx, noRkmMedis)
	return args.Error(0)
}

func (m *MockPatientRepository) HardDelete(ctx context.Context, noRkmMedis string) error {
	args := m.Called(ctx, noRkmMedis)
	return args.Error(0)
}

func (m *MockPatientRepository) List(ctx context.Context, page, perPage int, search, kdPj, tglDaftarFrom, tglDaftarTo string) ([]model.Patient, int64, error) {
	args := m.Called(ctx, page, perPage, search, kdPj, tglDaftarFrom, tglDaftarTo)
	return args.Get(0).([]model.Patient), args.Get(1).(int64), args.Error(2)
}

func (m *MockPatientRepository) ExistsByNoRkmMedis(ctx context.Context, noRkmMedis string) (bool, error) {
	args := m.Called(ctx, noRkmMedis)
	return args.Bool(0), args.Error(1)
}

func (m *MockPatientRepository) Count(ctx context.Context, search string) (int64, error) {
	args := m.Called(ctx, search)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockPatientRepository) GenerateNoRkmMedis(ctx context.Context) (string, error) {
	args := m.Called(ctx)
	return args.String(0), args.Error(1)
}

// MockPayerRepository is a mock implementation of PayerRepository for testing
type MockPayerRepository struct {
	mock.Mock
}

func (m *MockPayerRepository) GetAll(ctx context.Context) ([]model.Payer, error) {
	args := m.Called(ctx)
	return args.Get(0).([]model.Payer), args.Error(1)
}

func (m *MockPayerRepository) GetByKdPj(ctx context.Context, kdPj string) (*model.Payer, error) {
	args := m.Called(ctx, kdPj)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Payer), args.Error(1)
}

func setupTestPatientService(t *testing.T) (*PatientService, *MockPatientRepository, *MockPayerRepository) {
	mockPatientRepo := new(MockPatientRepository)
	mockPayerRepo := new(MockPayerRepository)

	service := NewPatientService(mockPatientRepo, mockPayerRepo)
	return service, mockPatientRepo, mockPayerRepo
}

func TestNewPatientService(t *testing.T) {
	mockPatientRepo := new(MockPatientRepository)
	mockPayerRepo := new(MockPayerRepository)

	service := NewPatientService(mockPatientRepo, mockPayerRepo)
	assert.NotNil(t, service)
}

func TestPatientService_CreatePatient(t *testing.T) {
	service, mockRepo, _ := setupTestPatientService(t)
	ctx := context.Background()

	tests := []struct {
		name    string
		patient *model.Patient
		setup   func()
		wantErr error
	}{
		{
			name: "create patient with auto-generated medical record number",
			patient: &model.Patient{
				NmPasien: "John Doe",
				JK:       "L",
			},
			setup: func() {
				mockRepo.On("GenerateNoRkmMedis", ctx).Return("000001", nil)
				mockRepo.On("Create", ctx, mock.AnythingOfType("*model.Patient")).Return(nil)
			},
			wantErr: nil,
		},
		{
			name: "create patient with custom medical record number",
			patient: &model.Patient{
				NoRkmMedis: "000002",
				NmPasien:   "Jane Doe",
				JK:         "P",
			},
			setup: func() {
				mockRepo.On("ExistsByNoRkmMedis", ctx, "000002").Return(false, nil)
				mockRepo.On("Create", ctx, mock.AnythingOfType("*model.Patient")).Return(nil)
			},
			wantErr: nil,
		},
		{
			name: "duplicate medical record number",
			patient: &model.Patient{
				NoRkmMedis: "000001",
				NmPasien:   "Existing Patient",
			},
			setup: func() {
				mockRepo.On("ExistsByNoRkmMedis", ctx, "000001").Return(true, nil)
			},
			wantErr: ErrNoRkmMedisExists,
		},
		{
			name: "empty patient name",
			patient: &model.Patient{
				NoRkmMedis: "000003",
				NmPasien:   "",
			},
			setup: func() {
				mockRepo.On("ExistsByNoRkmMedis", ctx, "000003").Return(false, nil)
			},
			wantErr: errors.New("patient name is required"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			err := service.CreatePatient(ctx, tt.patient)

			if tt.wantErr != nil {
				assert.Error(t, err)
				if tt.wantErr.Error() != "" {
					assert.Contains(t, err.Error(), tt.wantErr.Error())
				}
			} else {
				assert.NoError(t, err)
				// Check that timestamps are set
				assert.NotZero(t, tt.patient.CreatedAt)
				assert.NotZero(t, tt.patient.UpdatedAt)
			}
		})
	}
}

func TestPatientService_GetPatient(t *testing.T) {
	service, mockRepo, _ := setupTestPatientService(t)
	ctx := context.Background()

	testPatient := &model.Patient{
		NoRkmMedis: "000001",
		NmPasien:   "John Doe",
		JK:         "L",
	}

	tests := []struct {
		name       string
		noRkmMedis string
		setup      func()
		wantErr    error
	}{
		{
			name:       "patient found",
			noRkmMedis: "000001",
			setup: func() {
				mockRepo.On("GetByNoRkmMedis", ctx, "000001").Return(testPatient, nil)
			},
			wantErr: nil,
		},
		{
			name:       "patient not found",
			noRkmMedis: "999999",
			setup: func() {
				mockRepo.On("GetByNoRkmMedis", ctx, "999999").Return(nil, errors.New("not found"))
			},
			wantErr: ErrPatientNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			patient, err := service.GetPatient(ctx, tt.noRkmMedis)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, patient)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, patient)
				assert.Equal(t, tt.noRkmMedis, patient.NoRkmMedis)
			}
		})
	}
}

func TestPatientService_UpdatePatient(t *testing.T) {
	service, mockRepo, _ := setupTestPatientService(t)
	ctx := context.Background()

	existingPatient := &model.Patient{
		NoRkmMedis: "000001",
		NmPasien:   "Old Name",
		JK:         "L",
		CreatedAt:  time.Now().Add(-24 * time.Hour),
		UpdatedAt:  time.Now().Add(-24 * time.Hour),
	}

	tests := []struct {
		name    string
		patient *model.Patient
		setup   func()
		wantErr error
	}{
		{
			name: "update patient successfully",
			patient: &model.Patient{
				NoRkmMedis: "000001",
				NmPasien:   "New Name",
				JK:         "L",
			},
			setup: func() {
				mockRepo.On("GetByNoRkmMedis", ctx, "000001").Return(existingPatient, nil)
				mockRepo.On("Update", ctx, mock.AnythingOfType("*model.Patient")).Return(nil)
			},
			wantErr: nil,
		},
		{
			name: "patient not found",
			patient: &model.Patient{
				NoRkmMedis: "999999",
				NmPasien:   "Test",
			},
			setup: func() {
				mockRepo.On("GetByNoRkmMedis", ctx, "999999").Return(nil, errors.New("not found"))
			},
			wantErr: ErrPatientNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			err := service.UpdatePatient(ctx, tt.patient)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
				// Verify timestamps are preserved
				assert.Equal(t, existingPatient.CreatedAt, tt.patient.CreatedAt)
				assert.True(t, tt.patient.UpdatedAt.After(existingPatient.UpdatedAt) || tt.patient.UpdatedAt.Equal(existingPatient.UpdatedAt))
			}
		})
	}
}

func TestPatientService_DeletePatient(t *testing.T) {
	service, mockRepo, _ := setupTestPatientService(t)
	ctx := context.Background()

	testPatient := &model.Patient{
		NoRkmMedis: "000001",
		NmPasien:   "Test Patient",
	}

	tests := []struct {
		name       string
		noRkmMedis string
		setup      func()
		wantErr    error
	}{
		{
			name:       "delete patient successfully",
			noRkmMedis: "000001",
			setup: func() {
				mockRepo.On("GetByNoRkmMedis", ctx, "000001").Return(testPatient, nil)
				mockRepo.On("Delete", ctx, "000001").Return(nil)
			},
			wantErr: nil,
		},
		{
			name:       "patient not found",
			noRkmMedis: "999999",
			setup: func() {
				mockRepo.On("GetByNoRkmMedis", ctx, "999999").Return(nil, errors.New("not found"))
			},
			wantErr: ErrPatientNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			err := service.DeletePatient(ctx, tt.noRkmMedis)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestPatientService_ListPatients(t *testing.T) {
	service, mockRepo, _ := setupTestPatientService(t)
	ctx := context.Background()

	testPatients := []model.Patient{
		{NoRkmMedis: "000001", NmPasien: "Patient 1"},
		{NoRkmMedis: "000002", NmPasien: "Patient 2"},
	}

	tests := []struct {
		name          string
		page          int
		perPage       int
		search        string
		kdPj          string
		tglDaftarFrom string
		tglDaftarTo   string
		setup         func()
		wantErr       bool
		expectedCount int
	}{
		{
			name:          "list patients successfully",
			page:          1,
			perPage:       10,
			search:        "",
			kdPj:          "",
			tglDaftarFrom: "",
			tglDaftarTo:   "",
			setup: func() {
				mockRepo.On("List", ctx, 1, 10, "", "", "", "").Return(testPatients, int64(2), nil)
			},
			wantErr:       false,
			expectedCount: 2,
		},
		{
			name:          "list with pagination defaults",
			page:          0,
			perPage:       0,
			search:        "",
			kdPj:          "",
			tglDaftarFrom: "",
			tglDaftarTo:   "",
			setup: func() {
				mockRepo.On("List", ctx, 1, 10, "", "", "", "").Return(testPatients, int64(2), nil)
			},
			wantErr:       false,
			expectedCount: 2,
		},
		{
			name:          "list with search filter",
			page:          1,
			perPage:       10,
			search:        "John",
			kdPj:          "",
			tglDaftarFrom: "",
			tglDaftarTo:   "",
			setup: func() {
				mockRepo.On("List", ctx, 1, 10, "John", "", "", "").Return(testPatients[:1], int64(1), nil)
			},
			wantErr:       false,
			expectedCount: 1,
		},
		{
			name:          "large perPage - capped at 100",
			page:          1,
			perPage:       200,
			search:        "",
			kdPj:          "",
			tglDaftarFrom: "",
			tglDaftarTo:   "",
			setup: func() {
				mockRepo.On("List", ctx, 1, 100, "", "", "", "").Return(testPatients, int64(2), nil)
			},
			wantErr:       false,
			expectedCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			tt.setup()

			patients, total, err := service.ListPatients(ctx, tt.page, tt.perPage, tt.search, tt.kdPj, tt.tglDaftarFrom, tt.tglDaftarTo)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, patients, tt.expectedCount)
				assert.Equal(t, int64(tt.expectedCount), total)
			}
		})
	}
}

func TestPatientService_SearchPatients(t *testing.T) {
	service, mockRepo, _ := setupTestPatientService(t)
	ctx := context.Background()

	testPatients := []model.Patient{
		{NoRkmMedis: "000001", NmPasien: "John Doe"},
	}

	t.Run("search patients successfully", func(t *testing.T) {
		mockRepo.On("List", ctx, 1, 10, "John", "", "", "").Return(testPatients, int64(1), nil)

		patients, total, err := service.SearchPatients(ctx, "John", 1, 10)

		assert.NoError(t, err)
		assert.Len(t, patients, 1)
		assert.Equal(t, int64(1), total)
	})
}

func TestPatientService_GenerateMedicalRecordNumber(t *testing.T) {
	service, mockRepo, _ := setupTestPatientService(t)
	ctx := context.Background()

	t.Run("generate medical record number successfully", func(t *testing.T) {
		mockRepo.On("GenerateNoRkmMedis", ctx).Return("000001", nil)

		noRkmMedis, err := service.GenerateMedicalRecordNumber(ctx)

		assert.NoError(t, err)
		assert.Equal(t, "000001", noRkmMedis)
	})

	t.Run("failed to generate medical record number", func(t *testing.T) {
		mockRepo.ExpectedCalls = nil
		mockRepo.On("GenerateNoRkmMedis", ctx).Return("", errors.New("generation failed"))

		_, err := service.GenerateMedicalRecordNumber(ctx)

		assert.Error(t, err)
	})
}

func TestPatientService_CountPatients(t *testing.T) {
	service, mockRepo, _ := setupTestPatientService(t)
	ctx := context.Background()

	t.Run("count patients successfully", func(t *testing.T) {
		mockRepo.On("Count", ctx, "").Return(int64(100), nil)

		count, err := service.CountPatients(ctx, "")

		assert.NoError(t, err)
		assert.Equal(t, int64(100), count)
	})

	t.Run("count patients with search", func(t *testing.T) {
		mockRepo.ExpectedCalls = nil
		mockRepo.On("Count", ctx, "John").Return(int64(5), nil)

		count, err := service.CountPatients(ctx, "John")

		assert.NoError(t, err)
		assert.Equal(t, int64(5), count)
	})
}

func TestPatientService_GetPatientWithHistory(t *testing.T) {
	service, mockRepo, _ := setupTestPatientService(t)
	ctx := context.Background()

	testPatient := &model.Patient{
		NoRkmMedis: "000001",
		NmPasien:   "John Doe",
	}

	t.Run("get patient with history successfully", func(t *testing.T) {
		mockRepo.On("GetByNoRkmMedis", ctx, "000001").Return(testPatient, nil)

		patient, history, err := service.GetPatientWithHistory(ctx, "000001")

		assert.NoError(t, err)
		assert.NotNil(t, patient)
		assert.Equal(t, "000001", patient.NoRkmMedis)
		// History is a placeholder for now
		assert.NotNil(t, history)
	})

	t.Run("patient not found", func(t *testing.T) {
		mockRepo.ExpectedCalls = nil
		mockRepo.On("GetByNoRkmMedis", ctx, "999999").Return(nil, errors.New("not found"))

		_, _, err := service.GetPatientWithHistory(ctx, "999999")

		assert.ErrorIs(t, err, ErrPatientNotFound)
	})
}

func TestPatientService_RestorePatient(t *testing.T) {
	service, mockRepo, _ := setupTestPatientService(t)
	ctx := context.Background()

	t.Run("restore patient successfully", func(t *testing.T) {
		mockRepo.On("Restore", ctx, "000001").Return(nil)

		err := service.RestorePatient(ctx, "000001")

		assert.NoError(t, err)
	})
}

// Benchmark tests
func BenchmarkPatientService_CreatePatient(b *testing.B) {
	mockRepo := new(MockPatientRepository)
	mockPayerRepo := new(MockPayerRepository)
	service := NewPatientService(mockRepo, mockPayerRepo)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mockRepo.ExpectedCalls = nil
		mockRepo.On("GenerateNoRkmMedis", ctx).Return("000001", nil)
		mockRepo.On("Create", ctx, mock.AnythingOfType("*model.Patient")).Return(nil)

		_ = service.CreatePatient(ctx, &model.Patient{
			NmPasien: "Benchmark Patient",
		})
	}
}

func BenchmarkPatientService_GetPatient(b *testing.B) {
	mockRepo := new(MockPatientRepository)
	mockPayerRepo := new(MockPayerRepository)
	service := NewPatientService(mockRepo, mockPayerRepo)
	ctx := context.Background()

	testPatient := &model.Patient{
		NoRkmMedis: "000001",
		NmPasien:   "Test Patient",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mockRepo.ExpectedCalls = nil
		mockRepo.On("GetByNoRkmMedis", ctx, "000001").Return(testPatient, nil)

		_, _ = service.GetPatient(ctx, "000001")
	}
}

func BenchmarkPatientService_ListPatients(b *testing.B) {
	mockRepo := new(MockPatientRepository)
	mockPayerRepo := new(MockPayerRepository)
	service := NewPatientService(mockRepo, mockPayerRepo)
	ctx := context.Background()

	testPatients := []model.Patient{
		{NoRkmMedis: "000001", NmPasien: "Patient 1"},
		{NoRkmMedis: "000002", NmPasien: "Patient 2"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mockRepo.ExpectedCalls = nil
		mockRepo.On("List", ctx, 1, 10, "", "", "", "").Return(testPatients, int64(2), nil)

		_, _, _ = service.ListPatients(ctx, 1, 10, "", "", "", "")
	}
}
