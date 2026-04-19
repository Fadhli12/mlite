// Package benchmark provides performance benchmarks for mLITE API
package benchmark

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/basoro/mlite-api/internal/config"
	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
	"github.com/basoro/mlite-api/internal/router"
	"github.com/basoro/mlite-api/internal/service/auth"
)

// Benchmark configuration
var (
	benchmarkDB     *gorm.DB
	benchmarkRouter *gin.Engine
	benchmarkToken  string
)

// setupBenchmark initializes the benchmark environment
func setupBenchmark(b *testing.B) (*gin.Engine, *gorm.DB, string) {
	gin.SetMode(gin.TestMode)

	// Create in-memory SQLite database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		b.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate models
	err = db.AutoMigrate(&model.User{}, &model.Patient{})
	if err != nil {
		b.Fatalf("Failed to migrate database: %v", err)
	}

	// Create config
	cfg := &config.Config{
		JWTSecret:   "benchmark-secret-key",
		DBDriver:    "sqlite",
		CORSOrigins: []string{"*"},
		UploadDir:   "./test-uploads",
	}

	// Create router
	r := gin.New()
	routerInstance, err := router.New(cfg, db)
	if err != nil {
		b.Fatalf("Failed to create router: %v", err)
	}
	routerInstance.Setup(r)

	// Create test user
	password := "password123"
	hashedPassword, _ := auth.HashPassword(password)
	user := &model.User{
		Username: "benchmark_user",
		Password: hashedPassword,
		Email:    "benchmark@test.com",
		Nama:     "Benchmark User",
		Aktif:    true,
		DeptID:   1,
	}

	repo := repository.NewSQLiteUserRepository(db)
	_ = repo.Create(nil, user)

	// Get auth token
	loginReq := map[string]string{
		"username": "benchmark_user",
		"password": password,
	}
	body, _ := json.Marshal(loginReq)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var response map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &response)
	data := response["data"].(map[string]interface{})
	token := data["token"].(string)

	return r, db, token
}

// createBenchmarkPatients creates test patients for benchmarking
func createBenchmarkPatients(db *gorm.DB, count int) error {
	repo := repository.NewSQLitePatientRepository(db)

	for i := 0; i < count; i++ {
		patient := &model.Patient{
			NoRkmMedis: fmt.Sprintf("%06d", i+1),
			NmPasien:   fmt.Sprintf("Patient %d", i+1),
			JK:         "L",
			TglLahir:   "1990-01-01",
			Alamat:     fmt.Sprintf("Address %d", i+1),
			TglDaftar:  "2024-01-01",
		}
		if err := repo.Create(nil, patient); err != nil {
			return err
		}
	}
	return nil
}

// BenchmarkHealthEndpoint benchmarks the health check endpoint
func BenchmarkHealthEndpoint(b *testing.B) {
	r, _, _ := setupBenchmark(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}
}

// BenchmarkLoginEndpoint benchmarks the login endpoint
func BenchmarkLoginEndpoint(b *testing.B) {
	r, _, _ := setupBenchmark(b)

	loginReq := map[string]string{
		"username": "benchmark_user",
		"password": "password123",
	}
	body, _ := json.Marshal(loginReq)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}
}

// BenchmarkTokenValidation benchmarks token validation middleware
func BenchmarkTokenValidation(b *testing.B) {
	r, _, token := setupBenchmark(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}
}

// BenchmarkListPatients_10 benchmarks listing 10 patients
func BenchmarkListPatients_10(b *testing.B) {
	r, db, token := setupBenchmark(b)
	_ = createBenchmarkPatients(db, 10)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/patients?page=1&per_page=10", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}
}

// BenchmarkListPatients_100 benchmarks listing 100 patients
func BenchmarkListPatients_100(b *testing.B) {
	r, db, token := setupBenchmark(b)
	_ = createBenchmarkPatients(db, 100)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/patients?page=1&per_page=100", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}
}

// BenchmarkListPatients_1000 benchmarks listing 1000 patients
func BenchmarkListPatients_1000(b *testing.B) {
	r, db, token := setupBenchmark(b)
	_ = createBenchmarkPatients(db, 1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/patients?page=1&per_page=100", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}
}

// BenchmarkCreatePatient benchmarks patient creation endpoint
func BenchmarkCreatePatient(b *testing.B) {
	r, _, token := setupBenchmark(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		patientReq := map[string]interface{}{
			"nm_pasien":  fmt.Sprintf("Benchmark Patient %d", i),
			"jk":         "L",
			"tgl_lahir":  "1990-01-01",
			"alamat":     "123 Test St",
			"tgl_daftar": "2024-01-01",
		}
		body, _ := json.Marshal(patientReq)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/patients", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}
}

// BenchmarkGetPatient benchmarks retrieving a single patient
func BenchmarkGetPatient(b *testing.B) {
	r, db, token := setupBenchmark(b)
	_ = createBenchmarkPatients(db, 1)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/patients/000001", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}
}

// BenchmarkUpdatePatient benchmarks patient update endpoint
func BenchmarkUpdatePatient(b *testing.B) {
	r, db, token := setupBenchmark(b)
	_ = createBenchmarkPatients(db, 1)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		updateReq := map[string]interface{}{
			"nm_pasien": fmt.Sprintf("Updated Patient %d", i),
			"alamat":    "Updated Address",
		}
		body, _ := json.Marshal(updateReq)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/patients/000001", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}
}

// BenchmarkParallelLogin benchmarks concurrent login requests
func BenchmarkParallelLogin(b *testing.B) {
	r, _, _ := setupBenchmark(b)

	loginReq := map[string]string{
		"username": "benchmark_user",
		"password": "password123",
	}
	body, _ := json.Marshal(loginReq)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
		}
	})
}

// BenchmarkParallelListPatients benchmarks concurrent patient listing
func BenchmarkParallelListPatients(b *testing.B) {
	r, db, token := setupBenchmark(b)
	_ = createBenchmarkPatients(db, 100)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/patients?page=1&per_page=10", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
		}
	})
}

// BenchmarkParallelCreatePatient benchmarks concurrent patient creation
func BenchmarkParallelCreatePatient(b *testing.B) {
	r, _, token := setupBenchmark(b)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			patientReq := map[string]interface{}{
				"nm_pasien":  fmt.Sprintf("Parallel Patient %d-%d", time.Now().UnixNano(), i),
				"jk":         "L",
				"tgl_lahir":  "1990-01-01",
				"alamat":     "Test Address",
				"tgl_daftar": "2024-01-01",
			}
			body, _ := json.Marshal(patientReq)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/patients", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			i++
		}
	})
}

// RunBenchmarks executes benchmark suite
func RunBenchmarks() {
	fmt.Println("=== mLITE API Performance Benchmark ===")
	fmt.Println("Running all benchmark tests...")
	fmt.Println()

	// Run benchmarks and output results
	result := testing.Benchmark(BenchmarkHealthEndpoint)
	printBenchmarkResult("Health Endpoint", result)

	result = testing.Benchmark(BenchmarkLoginEndpoint)
	printBenchmarkResult("Login Endpoint", result)

	result = testing.Benchmark(BenchmarkTokenValidation)
	printBenchmarkResult("Token Validation", result)

	result = testing.Benchmark(BenchmarkListPatients_10)
	printBenchmarkResult("List Patients (10)", result)

	result = testing.Benchmark(BenchmarkListPatients_100)
	printBenchmarkResult("List Patients (100)", result)

	result = testing.Benchmark(BenchmarkListPatients_1000)
	printBenchmarkResult("List Patients (1000)", result)

	result = testing.Benchmark(BenchmarkCreatePatient)
	printBenchmarkResult("Create Patient", result)

	result = testing.Benchmark(BenchmarkGetPatient)
	printBenchmarkResult("Get Patient", result)

	result = testing.Benchmark(BenchmarkUpdatePatient)
	printBenchmarkResult("Update Patient", result)

	result = testing.Benchmark(BenchmarkParallelLogin)
	printBenchmarkResult("Parallel Login", result)

	result = testing.Benchmark(BenchmarkParallelListPatients)
	printBenchmarkResult("Parallel List Patients", result)

	result = testing.Benchmark(BenchmarkParallelCreatePatient)
	printBenchmarkResult("Parallel Create Patient", result)

	fmt.Println()
	fmt.Println("=== Benchmark Complete ===")
}

func printBenchmarkResult(name string, result testing.BenchmarkResult) {
	fmt.Printf("%-30s %10d ops/sec  %10.2f ms/op  %10d iterations\n",
		name,
		result.N,
		float64(result.T.Nanoseconds())/float64(result.N)/1e6,
		result.N,
	)
}

func main() {
	// This can be used to run benchmarks outside of go test
	if len(os.Args) > 1 && os.Args[1] == "--run" {
		RunBenchmarks()
	}
}
