// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure MySQLLabRepository implements LabRepository interface
var _ LabRepository = (*MySQLLabRepository)(nil)
var _ LabResultRepository = (*MySQLLabResultRepository)(nil)
var _ LabServiceTypeRepository = (*MySQLLabServiceTypeRepository)(nil)
var _ LabTemplateRepository = (*MySQLLabTemplateRepository)(nil)

// MySQLLabRepository implements LabRepository for MySQL database
type MySQLLabRepository struct {
	db *gorm.DB
}

// NewMySQLLabRepository creates a new MySQL lab repository instance
func NewMySQLLabRepository(db *gorm.DB) *MySQLLabRepository {
	return &MySQLLabRepository{db: db}
}

// Create creates a new lab request in the database
func (r *MySQLLabRepository) Create(ctx context.Context, request *model.LabRequest) error {
	if err := r.db.WithContext(ctx).Create(request).Error; err != nil {
		return fmt.Errorf("failed to create lab request: %w", err)
	}
	return nil
}

// GetByNoOrder retrieves a lab request by order number from the database
func (r *MySQLLabRepository) GetByNoOrder(ctx context.Context, noOrder string) (*model.LabRequest, error) {
	var request model.LabRequest
	if err := r.db.WithContext(ctx).Where("noorder = ?", noOrder).First(&request).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("lab request not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get lab request: %w", err)
	}
	return &request, nil
}

// GetByNoRawat retrieves lab requests by visit number from the database
func (r *MySQLLabRepository) GetByNoRawat(ctx context.Context, noRawat string) ([]model.LabRequest, error) {
	var requests []model.LabRequest
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("tgl_permintaan DESC, jam_permintaan DESC").Find(&requests).Error; err != nil {
		return nil, fmt.Errorf("failed to get lab requests: %w", err)
	}
	return requests, nil
}

// GetByNoRawatWithDetails retrieves lab request with full details by visit number
func (r *MySQLLabRepository) GetByNoRawatWithDetails(ctx context.Context, noRawat string) (*model.LabRequestWithDetails, error) {
	// Get lab requests
	requests, err := r.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, err
	}

	if len(requests) == 0 {
		return nil, fmt.Errorf("no lab requests found")
	}

	// Use the latest request
	request := requests[0]

	result := &model.LabRequestWithDetails{
		LabRequest: request,
	}

	// Get examinations for this request
	exams, err := r.GetExaminationsByNoOrder(ctx, request.NoOrder)
	if err == nil {
		for i := range exams {
			var serviceType model.LabServiceType
			if err := r.db.WithContext(ctx).Where("kd_jenis_prw = ?", exams[i].KdJenisPrw).First(&serviceType).Error; err == nil {
				exams[i].LabServiceType = &serviceType
			}
			result.Examinations = append(result.Examinations, model.LabExaminationWithDetails{
				LabExamination: exams[i],
				LabServiceType: exams[i].LabServiceType,
			})
		}
	}

	// Get patient info
	var patient model.Patient
	if err := r.db.WithContext(ctx).Where("no_rkm_medis = (SELECT no_rkm_medis FROM reg_periksa WHERE no_rawat = ?)", noRawat).First(&patient).Error; err == nil {
		result.Patient = &patient
	}

	// Get doctor info
	var doctor model.Doctor
	if err := r.db.WithContext(ctx).Where("kd_dokter = ?", request.DokterPerujuk).First(&doctor).Error; err == nil {
		result.Doctor = &doctor
	}

	return result, nil
}

// Update updates an existing lab request in the database
func (r *MySQLLabRepository) Update(ctx context.Context, request *model.LabRequest) error {
	if err := r.db.WithContext(ctx).Save(request).Error; err != nil {
		return fmt.Errorf("failed to update lab request: %w", err)
	}
	return nil
}

// Delete soft-deletes a lab request from the database
func (r *MySQLLabRepository) Delete(ctx context.Context, noOrder string) error {
	if err := r.db.WithContext(ctx).Where("noorder = ?", noOrder).Delete(&model.LabRequest{}).Error; err != nil {
		return fmt.Errorf("failed to delete lab request: %w", err)
	}
	return nil
}

// List retrieves lab requests with pagination and filters
func (r *MySQLLabRepository) List(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo, status string) ([]model.LabRequest, int64, error) {
	var requests []model.LabRequest
	var total int64

	query := r.db.WithContext(ctx).Model(&model.LabRequest{})

	// Apply noRawat filter
	if noRawat != "" {
		query = query.Where("no_rawat = ?", noRawat)
	}

	// Apply date range filter
	if tglFrom != "" {
		query = query.Where("tgl_permintaan >= ?", tglFrom)
	}
	if tglTo != "" {
		query = query.Where("tgl_permintaan <= ?", tglTo)
	}

	// Apply status filter
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count lab requests: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("tgl_permintaan DESC, jam_permintaan DESC").Find(&requests).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list lab requests: %w", err)
	}

	return requests, total, nil
}

// ExistsByNoOrder checks if a lab request exists
func (r *MySQLLabRepository) ExistsByNoOrder(ctx context.Context, noOrder string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.LabRequest{}).Where("noorder = ?", noOrder).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check lab request existence: %w", err)
	}
	return count > 0, nil
}

// Count counts lab requests matching optional filters
func (r *MySQLLabRepository) Count(ctx context.Context, noRawat string) (int64, error) {
	var total int64

	query := r.db.WithContext(ctx).Model(&model.LabRequest{})

	if noRawat != "" {
		query = query.Where("no_rawat = ?", noRawat)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count lab requests: %w", err)
	}

	return total, nil
}

// CreateExamination creates a new lab examination entry
func (r *MySQLLabRepository) CreateExamination(ctx context.Context, exam *model.LabExamination) error {
	if err := r.db.WithContext(ctx).Create(exam).Error; err != nil {
		return fmt.Errorf("failed to create lab examination: %w", err)
	}
	return nil
}

// GetExaminationsByNoOrder retrieves examinations for a lab request
func (r *MySQLLabRepository) GetExaminationsByNoOrder(ctx context.Context, noOrder string) ([]model.LabExamination, error) {
	var exams []model.LabExamination
	if err := r.db.WithContext(ctx).Where("noorder = ?", noOrder).Find(&exams).Error; err != nil {
		return nil, fmt.Errorf("failed to get lab examinations: %w", err)
	}
	return exams, nil
}

// DeleteExamination deletes a lab examination
func (r *MySQLLabRepository) DeleteExamination(ctx context.Context, noOrder, kdJenisPrw string) error {
	if err := r.db.WithContext(ctx).Where("noorder = ? AND kd_jenis_prw = ?", noOrder, kdJenisPrw).Delete(&model.LabExamination{}).Error; err != nil {
		return fmt.Errorf("failed to delete lab examination: %w", err)
	}
	return nil
}

// MySQLLabResultRepository implements LabResultRepository for MySQL database
type MySQLLabResultRepository struct {
	db *gorm.DB
}

// NewMySQLLabResultRepository creates a new MySQL lab result repository instance
func NewMySQLLabResultRepository(db *gorm.DB) *MySQLLabResultRepository {
	return &MySQLLabResultRepository{db: db}
}

// Create creates a new lab result in the database
func (r *MySQLLabResultRepository) Create(ctx context.Context, result *model.LabResult) error {
	if err := r.db.WithContext(ctx).Create(result).Error; err != nil {
		return fmt.Errorf("failed to create lab result: %w", err)
	}
	return nil
}

// GetByNoRawat retrieves lab results by visit number
func (r *MySQLLabResultRepository) GetByNoRawat(ctx context.Context, noRawat string) ([]model.LabResult, error) {
	var results []model.LabResult
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("tgl_periksa DESC, jam DESC").Find(&results).Error; err != nil {
		return nil, fmt.Errorf("failed to get lab results: %w", err)
	}
	return results, nil
}

// GetByNoRawatWithDetails retrieves lab results with details by visit number
func (r *MySQLLabResultRepository) GetByNoRawatWithDetails(ctx context.Context, noRawat string) ([]model.LabResultWithDetails, error) {
	results, err := r.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, err
	}

	var resultsWithDetails []model.LabResultWithDetails
	for _, res := range results {
		details, err := r.GetDetailsByResult(ctx, res.NoRawat, res.TglPeriksa, res.Jam, res.KdJenisPrw)
		if err != nil {
			details = []model.LabResultDetail{}
		}

		var detailsWithTemplate []model.LabResultDetailWithTemplate
		for i := range details {
			var template model.LabTemplate
			if err := r.db.WithContext(ctx).Where("id_template = ?", details[i].IDTemplate).First(&template).Error; err == nil {
				details[i].Template = &template
			}
			detailsWithTemplate = append(detailsWithTemplate, model.LabResultDetailWithTemplate{
				LabResultDetail: details[i],
				Template:        details[i].Template,
			})
		}

		// Load service type
		var serviceType model.LabServiceType
		if err := r.db.WithContext(ctx).Where("kd_jenis_prw = ?", res.KdJenisPrw).First(&serviceType).Error; err == nil {
			res.LabServiceType = &serviceType
		}

		resultsWithDetails = append(resultsWithDetails, model.LabResultWithDetails{
			LabResult: res,
			Details:   detailsWithTemplate,
		})
	}

	return resultsWithDetails, nil
}

// GetByID retrieves a single lab result by composite key
func (r *MySQLLabResultRepository) GetByID(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) (*model.LabResult, error) {
	var result model.LabResult
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND tgl_periksa = ? AND jam = ? AND kd_jenis_prw = ?", noRawat, tglPeriksa, jam, kdJenisPrw).First(&result).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("lab result not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get lab result: %w", err)
	}
	return &result, nil
}

// Update updates an existing lab result in the database
func (r *MySQLLabResultRepository) Update(ctx context.Context, result *model.LabResult) error {
	if err := r.db.WithContext(ctx).Save(result).Error; err != nil {
		return fmt.Errorf("failed to update lab result: %w", err)
	}
	return nil
}

// Delete soft-deletes a lab result from the database
func (r *MySQLLabResultRepository) Delete(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) error {
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND tgl_periksa = ? AND jam = ? AND kd_jenis_prw = ?", noRawat, tglPeriksa, jam, kdJenisPrw).Delete(&model.LabResult{}).Error; err != nil {
		return fmt.Errorf("failed to delete lab result: %w", err)
	}
	return nil
}

// List retrieves lab results with pagination and filters
func (r *MySQLLabResultRepository) List(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo string) ([]model.LabResult, int64, error) {
	var results []model.LabResult
	var total int64

	query := r.db.WithContext(ctx).Model(&model.LabResult{})

	// Apply noRawat filter
	if noRawat != "" {
		query = query.Where("no_rawat = ?", noRawat)
	}

	// Apply date range filter
	if tglFrom != "" {
		query = query.Where("tgl_periksa >= ?", tglFrom)
	}
	if tglTo != "" {
		query = query.Where("tgl_periksa <= ?", tglTo)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count lab results: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("tgl_periksa DESC, jam DESC").Find(&results).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list lab results: %w", err)
	}

	return results, total, nil
}

// CreateDetail creates a new lab result detail entry
func (r *MySQLLabResultRepository) CreateDetail(ctx context.Context, detail *model.LabResultDetail) error {
	if err := r.db.WithContext(ctx).Create(detail).Error; err != nil {
		return fmt.Errorf("failed to create lab result detail: %w", err)
	}
	return nil
}

// GetDetailsByNoRawat retrieves lab result details by visit number
func (r *MySQLLabResultRepository) GetDetailsByNoRawat(ctx context.Context, noRawat string) ([]model.LabResultDetail, error) {
	var details []model.LabResultDetail
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("tgl_periksa DESC, jam DESC").Find(&details).Error; err != nil {
		return nil, fmt.Errorf("failed to get lab result details: %w", err)
	}
	return details, nil
}

// GetDetailsByResult retrieves lab result details for a specific result
func (r *MySQLLabResultRepository) GetDetailsByResult(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) ([]model.LabResultDetail, error) {
	var details []model.LabResultDetail
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND tgl_periksa = ? AND jam = ? AND kd_jenis_prw = ?", noRawat, tglPeriksa, jam, kdJenisPrw).Find(&details).Error; err != nil {
		return nil, fmt.Errorf("failed to get lab result details: %w", err)
	}
	return details, nil
}

// UpdateDetail updates a lab result detail
func (r *MySQLLabResultRepository) UpdateDetail(ctx context.Context, detail *model.LabResultDetail) error {
	if err := r.db.WithContext(ctx).Save(detail).Error; err != nil {
		return fmt.Errorf("failed to update lab result detail: %w", err)
	}
	return nil
}

// DeleteDetail deletes a lab result detail
func (r *MySQLLabResultRepository) DeleteDetail(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw, idTemplate string) error {
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND tgl_periksa = ? AND jam = ? AND kd_jenis_prw = ? AND id_template = ?", noRawat, tglPeriksa, jam, kdJenisPrw, idTemplate).Delete(&model.LabResultDetail{}).Error; err != nil {
		return fmt.Errorf("failed to delete lab result detail: %w", err)
	}
	return nil
}

// MySQLLabServiceTypeRepository implements LabServiceTypeRepository for MySQL database
type MySQLLabServiceTypeRepository struct {
	db *gorm.DB
}

// NewMySQLLabServiceTypeRepository creates a new MySQL lab service type repository instance
func NewMySQLLabServiceTypeRepository(db *gorm.DB) *MySQLLabServiceTypeRepository {
	return &MySQLLabServiceTypeRepository{db: db}
}

// GetAll retrieves all active lab service types
func (r *MySQLLabServiceTypeRepository) GetAll(ctx context.Context) ([]model.LabServiceType, error) {
	var serviceTypes []model.LabServiceType
	if err := r.db.WithContext(ctx).Where("status = ?", "1").Find(&serviceTypes).Error; err != nil {
		return nil, fmt.Errorf("failed to get lab service types: %w", err)
	}
	return serviceTypes, nil
}

// GetByKdJenisPrw retrieves a lab service type by code
func (r *MySQLLabServiceTypeRepository) GetByKdJenisPrw(ctx context.Context, kdJenisPrw string) (*model.LabServiceType, error) {
	var serviceType model.LabServiceType
	if err := r.db.WithContext(ctx).Where("kd_jenis_prw = ?", kdJenisPrw).First(&serviceType).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("lab service type not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get lab service type: %w", err)
	}
	return &serviceType, nil
}

// Search searches lab service types by name or code
func (r *MySQLLabServiceTypeRepository) Search(ctx context.Context, query string, limit int) ([]model.LabServiceType, error) {
	var serviceTypes []model.LabServiceType
	searchPattern := "%" + query + "%"

	q := r.db.WithContext(ctx).Where("status = ?", "1").
		Where("kd_jenis_prw LIKE ? OR nm_perawatan LIKE ?", searchPattern, searchPattern)

	if limit > 0 {
		q = q.Limit(limit)
	}

	if err := q.Find(&serviceTypes).Error; err != nil {
		return nil, fmt.Errorf("failed to search lab service types: %w", err)
	}
	return serviceTypes, nil
}

// MySQLLabTemplateRepository implements LabTemplateRepository for MySQL database
type MySQLLabTemplateRepository struct {
	db *gorm.DB
}

// NewMySQLLabTemplateRepository creates a new MySQL lab template repository instance
func NewMySQLLabTemplateRepository(db *gorm.DB) *MySQLLabTemplateRepository {
	return &MySQLLabTemplateRepository{db: db}
}

// GetAll retrieves all active lab templates
func (r *MySQLLabTemplateRepository) GetAll(ctx context.Context) ([]model.LabTemplate, error) {
	var templates []model.LabTemplate
	if err := r.db.WithContext(ctx).Find(&templates).Error; err != nil {
		return nil, fmt.Errorf("failed to get lab templates: %w", err)
	}
	return templates, nil
}

// GetByIDTemplate retrieves a lab template by ID
func (r *MySQLLabTemplateRepository) GetByIDTemplate(ctx context.Context, idTemplate string) (*model.LabTemplate, error) {
	var template model.LabTemplate
	if err := r.db.WithContext(ctx).Where("id_template = ?", idTemplate).First(&template).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("lab template not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get lab template: %w", err)
	}
	return &template, nil
}

// GetByKdJenisPrw retrieves lab templates by service type code
func (r *MySQLLabTemplateRepository) GetByKdJenisPrw(ctx context.Context, kdJenisPrw string) ([]model.LabTemplate, error) {
	var templates []model.LabTemplate
	if err := r.db.WithContext(ctx).Where("kd_jenis_prw = ?", kdJenisPrw).Find(&templates).Error; err != nil {
		return nil, fmt.Errorf("failed to get lab templates: %w", err)
	}
	return templates, nil
}

// Search searches lab templates by examination name
func (r *MySQLLabTemplateRepository) Search(ctx context.Context, query string, limit int) ([]model.LabTemplate, error) {
	var templates []model.LabTemplate
	searchPattern := "%" + query + "%"

	q := r.db.WithContext(ctx).Where("nm_pemeriksaan LIKE ?", searchPattern)

	if limit > 0 {
		q = q.Limit(limit)
	}

	if err := q.Find(&templates).Error; err != nil {
		return nil, fmt.Errorf("failed to search lab templates: %w", err)
	}
	return templates, nil
}
