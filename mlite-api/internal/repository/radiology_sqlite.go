// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure SQLiteRadiologyRepository implements RadiologyRepository interface
var _ RadiologyRepository = (*SQLiteRadiologyRepository)(nil)
var _ RadiologyResultRepository = (*SQLiteRadiologyResultRepository)(nil)
var _ RadiologyServiceTypeRepository = (*SQLiteRadiologyServiceTypeRepository)(nil)

// SQLiteRadiologyRepository implements RadiologyRepository for SQLite database
type SQLiteRadiologyRepository struct {
	db *gorm.DB
}

// NewSQLiteRadiologyRepository creates a new SQLite radiology repository instance
func NewSQLiteRadiologyRepository(db *gorm.DB) *SQLiteRadiologyRepository {
	return &SQLiteRadiologyRepository{db: db}
}

// Create creates a new radiology request in the database
func (r *SQLiteRadiologyRepository) Create(ctx context.Context, request *model.RadiologyRequest) error {
	if err := r.db.WithContext(ctx).Create(request).Error; err != nil {
		return fmt.Errorf("failed to create radiology request: %w", err)
	}
	return nil
}

// GetByNoOrder retrieves a radiology request by order number from the database
func (r *SQLiteRadiologyRepository) GetByNoOrder(ctx context.Context, noOrder string) (*model.RadiologyRequest, error) {
	var request model.RadiologyRequest
	if err := r.db.WithContext(ctx).Where("noorder = ?", noOrder).First(&request).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("radiology request not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get radiology request: %w", err)
	}
	return &request, nil
}

// GetByNoRawat retrieves radiology requests by visit number from the database
func (r *SQLiteRadiologyRepository) GetByNoRawat(ctx context.Context, noRawat string) ([]model.RadiologyRequest, error) {
	var requests []model.RadiologyRequest
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("tgl_permintaan DESC, jam_permintaan DESC").Find(&requests).Error; err != nil {
		return nil, fmt.Errorf("failed to get radiology requests: %w", err)
	}
	return requests, nil
}

// GetByNoRawatWithDetails retrieves radiology request with full details by visit number
func (r *SQLiteRadiologyRepository) GetByNoRawatWithDetails(ctx context.Context, noRawat string) (*model.RadiologyRequestWithDetails, error) {
	// Get radiology requests
	requests, err := r.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, err
	}

	if len(requests) == 0 {
		return nil, fmt.Errorf("no radiology requests found")
	}

	// Use the latest request
	request := requests[0]

	result := &model.RadiologyRequestWithDetails{
		RadiologyRequest: request,
	}

	// Get examinations for this request
	items, err := r.GetExamItemsByNoOrder(ctx, request.NoOrder)
	if err == nil {
		for i := range items {
			var serviceType model.RadiologyServiceType
			if err := r.db.WithContext(ctx).Where("kd_jenis_prw = ?", items[i].KdJenisPrw).First(&serviceType).Error; err == nil {
				items[i].RadiologyServiceType = &serviceType
			}
			result.Examinations = append(result.Examinations, model.RadiologyExamItemWithDetails{
				RadiologyExamItem:    items[i],
				RadiologyServiceType: items[i].RadiologyServiceType,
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

// Update updates an existing radiology request in the database
func (r *SQLiteRadiologyRepository) Update(ctx context.Context, request *model.RadiologyRequest) error {
	if err := r.db.WithContext(ctx).Save(request).Error; err != nil {
		return fmt.Errorf("failed to update radiology request: %w", err)
	}
	return nil
}

// Delete soft-deletes a radiology request from the database
func (r *SQLiteRadiologyRepository) Delete(ctx context.Context, noOrder string) error {
	if err := r.db.WithContext(ctx).Where("noorder = ?", noOrder).Delete(&model.RadiologyRequest{}).Error; err != nil {
		return fmt.Errorf("failed to delete radiology request: %w", err)
	}
	return nil
}

// List retrieves radiology requests with pagination and filters
func (r *SQLiteRadiologyRepository) List(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo, status string) ([]model.RadiologyRequest, int64, error) {
	var requests []model.RadiologyRequest
	var total int64

	query := r.db.WithContext(ctx).Model(&model.RadiologyRequest{})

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
		return nil, 0, fmt.Errorf("failed to count radiology requests: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("tgl_permintaan DESC, jam_permintaan DESC").Find(&requests).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list radiology requests: %w", err)
	}

	return requests, total, nil
}

// ExistsByNoOrder checks if a radiology request exists
func (r *SQLiteRadiologyRepository) ExistsByNoOrder(ctx context.Context, noOrder string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.RadiologyRequest{}).Where("noorder = ?", noOrder).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check radiology request existence: %w", err)
	}
	return count > 0, nil
}

// Count counts radiology requests matching optional filters
func (r *SQLiteRadiologyRepository) Count(ctx context.Context, noRawat string) (int64, error) {
	var total int64

	query := r.db.WithContext(ctx).Model(&model.RadiologyRequest{})

	if noRawat != "" {
		query = query.Where("no_rawat = ?", noRawat)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count radiology requests: %w", err)
	}

	return total, nil
}

// CreateExamItem creates a new radiology examination item entry
func (r *SQLiteRadiologyRepository) CreateExamItem(ctx context.Context, item *model.RadiologyExamItem) error {
	if err := r.db.WithContext(ctx).Create(item).Error; err != nil {
		return fmt.Errorf("failed to create radiology exam item: %w", err)
	}
	return nil
}

// GetExamItemsByNoOrder retrieves examination items for a radiology request
func (r *SQLiteRadiologyRepository) GetExamItemsByNoOrder(ctx context.Context, noOrder string) ([]model.RadiologyExamItem, error) {
	var items []model.RadiologyExamItem
	if err := r.db.WithContext(ctx).Where("noorder = ?", noOrder).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("failed to get radiology exam items: %w", err)
	}
	return items, nil
}

// DeleteExamItem deletes a radiology examination item
func (r *SQLiteRadiologyRepository) DeleteExamItem(ctx context.Context, noOrder, kdJenisPrw string) error {
	if err := r.db.WithContext(ctx).Where("noorder = ? AND kd_jenis_prw = ?", noOrder, kdJenisPrw).Delete(&model.RadiologyExamItem{}).Error; err != nil {
		return fmt.Errorf("failed to delete radiology exam item: %w", err)
	}
	return nil
}

// SQLiteRadiologyResultRepository implements RadiologyResultRepository for SQLite database
type SQLiteRadiologyResultRepository struct {
	db *gorm.DB
}

// NewSQLiteRadiologyResultRepository creates a new SQLite radiology result repository instance
func NewSQLiteRadiologyResultRepository(db *gorm.DB) *SQLiteRadiologyResultRepository {
	return &SQLiteRadiologyResultRepository{db: db}
}

// Create creates a new radiology result in the database
func (r *SQLiteRadiologyResultRepository) Create(ctx context.Context, result *model.RadiologyResult) error {
	if err := r.db.WithContext(ctx).Create(result).Error; err != nil {
		return fmt.Errorf("failed to create radiology result: %w", err)
	}
	return nil
}

// GetByNoRawat retrieves radiology results by visit number
func (r *SQLiteRadiologyResultRepository) GetByNoRawat(ctx context.Context, noRawat string) ([]model.RadiologyResult, error) {
	var results []model.RadiologyResult
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("tgl_periksa DESC, jam DESC").Find(&results).Error; err != nil {
		return nil, fmt.Errorf("failed to get radiology results: %w", err)
	}
	return results, nil
}

// GetByNoRawatWithDetails retrieves radiology results with details by visit number
func (r *SQLiteRadiologyResultRepository) GetByNoRawatWithDetails(ctx context.Context, noRawat string) ([]model.RadiologyResultWithImages, error) {
	results, err := r.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, err
	}

	var resultsWithDetails []model.RadiologyResultWithImages
	for _, res := range results {
		// Get finding
		finding, _ := r.GetFindingByResult(ctx, res.NoRawat, res.TglPeriksa, res.Jam)

		// Get images
		images, _ := r.GetImagesByResult(ctx, res.NoRawat, res.TglPeriksa, res.Jam)

		// Load service type
		var serviceType model.RadiologyServiceType
		if err := r.db.WithContext(ctx).Where("kd_jenis_prw = ?", res.KdJenisPrw).First(&serviceType).Error; err == nil {
			res.RadiologyServiceType = &serviceType
		}

		resultsWithDetails = append(resultsWithDetails, model.RadiologyResultWithImages{
			RadiologyResult: res,
			Finding:         finding,
			Images:          images,
		})
	}

	return resultsWithDetails, nil
}

// GetByID retrieves a single radiology result by composite key
func (r *SQLiteRadiologyResultRepository) GetByID(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) (*model.RadiologyResult, error) {
	var result model.RadiologyResult
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND tgl_periksa = ? AND jam = ? AND kd_jenis_prw = ?", noRawat, tglPeriksa, jam, kdJenisPrw).First(&result).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("radiology result not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get radiology result: %w", err)
	}
	return &result, nil
}

// Update updates an existing radiology result in the database
func (r *SQLiteRadiologyResultRepository) Update(ctx context.Context, result *model.RadiologyResult) error {
	if err := r.db.WithContext(ctx).Save(result).Error; err != nil {
		return fmt.Errorf("failed to update radiology result: %w", err)
	}
	return nil
}

// Delete soft-deletes a radiology result from the database
func (r *SQLiteRadiologyResultRepository) Delete(ctx context.Context, noRawat, tglPeriksa, jam, kdJenisPrw string) error {
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND tgl_periksa = ? AND jam = ? AND kd_jenis_prw = ?", noRawat, tglPeriksa, jam, kdJenisPrw).Delete(&model.RadiologyResult{}).Error; err != nil {
		return fmt.Errorf("failed to delete radiology result: %w", err)
	}
	return nil
}

// List retrieves radiology results with pagination and filters
func (r *SQLiteRadiologyResultRepository) List(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo string) ([]model.RadiologyResult, int64, error) {
	var results []model.RadiologyResult
	var total int64

	query := r.db.WithContext(ctx).Model(&model.RadiologyResult{})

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
		return nil, 0, fmt.Errorf("failed to count radiology results: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("tgl_periksa DESC, jam DESC").Find(&results).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list radiology results: %w", err)
	}

	return results, total, nil
}

// CreateFinding creates a new radiology finding in the database
func (r *SQLiteRadiologyResultRepository) CreateFinding(ctx context.Context, finding *model.RadiologyFinding) error {
	if err := r.db.WithContext(ctx).Create(finding).Error; err != nil {
		return fmt.Errorf("failed to create radiology finding: %w", err)
	}
	return nil
}

// GetFindingByNoRawat retrieves radiology findings by visit number
func (r *SQLiteRadiologyResultRepository) GetFindingByNoRawat(ctx context.Context, noRawat string) ([]model.RadiologyFinding, error) {
	var findings []model.RadiologyFinding
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("tgl_periksa DESC, jam DESC").Find(&findings).Error; err != nil {
		return nil, fmt.Errorf("failed to get radiology findings: %w", err)
	}
	return findings, nil
}

// GetFindingByResult retrieves radiology finding for a specific result
func (r *SQLiteRadiologyResultRepository) GetFindingByResult(ctx context.Context, noRawat, tglPeriksa, jam string) (*model.RadiologyFinding, error) {
	var finding model.RadiologyFinding
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND tgl_periksa = ? AND jam = ?", noRawat, tglPeriksa, jam).First(&finding).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Finding not found is not an error
		}
		return nil, fmt.Errorf("failed to get radiology finding: %w", err)
	}
	return &finding, nil
}

// UpdateFinding updates a radiology finding
func (r *SQLiteRadiologyResultRepository) UpdateFinding(ctx context.Context, finding *model.RadiologyFinding) error {
	if err := r.db.WithContext(ctx).Save(finding).Error; err != nil {
		return fmt.Errorf("failed to update radiology finding: %w", err)
	}
	return nil
}

// DeleteFinding deletes a radiology finding
func (r *SQLiteRadiologyResultRepository) DeleteFinding(ctx context.Context, noRawat, tglPeriksa, jam string) error {
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND tgl_periksa = ? AND jam = ?", noRawat, tglPeriksa, jam).Delete(&model.RadiologyFinding{}).Error; err != nil {
		return fmt.Errorf("failed to delete radiology finding: %w", err)
	}
	return nil
}

// CreateImage creates a new radiology image entry
func (r *SQLiteRadiologyResultRepository) CreateImage(ctx context.Context, image *model.RadiologyImage) error {
	if err := r.db.WithContext(ctx).Create(image).Error; err != nil {
		return fmt.Errorf("failed to create radiology image: %w", err)
	}
	return nil
}

// GetImagesByNoRawat retrieves radiology images by visit number
func (r *SQLiteRadiologyResultRepository) GetImagesByNoRawat(ctx context.Context, noRawat string) ([]model.RadiologyImage, error) {
	var images []model.RadiologyImage
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("tgl_periksa DESC, jam DESC").Find(&images).Error; err != nil {
		return nil, fmt.Errorf("failed to get radiology images: %w", err)
	}
	return images, nil
}

// GetImagesByResult retrieves radiology images for a specific result
func (r *SQLiteRadiologyResultRepository) GetImagesByResult(ctx context.Context, noRawat, tglPeriksa, jam string) ([]model.RadiologyImage, error) {
	var images []model.RadiologyImage
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND tgl_periksa = ? AND jam = ?", noRawat, tglPeriksa, jam).Find(&images).Error; err != nil {
		return nil, fmt.Errorf("failed to get radiology images: %w", err)
	}
	return images, nil
}

// DeleteImage deletes a radiology image
func (r *SQLiteRadiologyResultRepository) DeleteImage(ctx context.Context, id uint) error {
	if err := r.db.WithContext(ctx).Delete(&model.RadiologyImage{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete radiology image: %w", err)
	}
	return nil
}

// SQLiteRadiologyServiceTypeRepository implements RadiologyServiceTypeRepository for SQLite database
type SQLiteRadiologyServiceTypeRepository struct {
	db *gorm.DB
}

// NewSQLiteRadiologyServiceTypeRepository creates a new SQLite radiology service type repository instance
func NewSQLiteRadiologyServiceTypeRepository(db *gorm.DB) *SQLiteRadiologyServiceTypeRepository {
	return &SQLiteRadiologyServiceTypeRepository{db: db}
}

// GetAll retrieves all active radiology service types
func (r *SQLiteRadiologyServiceTypeRepository) GetAll(ctx context.Context) ([]model.RadiologyServiceType, error) {
	var serviceTypes []model.RadiologyServiceType
	if err := r.db.WithContext(ctx).Where("status = ?", "1").Find(&serviceTypes).Error; err != nil {
		return nil, fmt.Errorf("failed to get radiology service types: %w", err)
	}
	return serviceTypes, nil
}

// GetByKdJenisPrw retrieves a radiology service type by code
func (r *SQLiteRadiologyServiceTypeRepository) GetByKdJenisPrw(ctx context.Context, kdJenisPrw string) (*model.RadiologyServiceType, error) {
	var serviceType model.RadiologyServiceType
	if err := r.db.WithContext(ctx).Where("kd_jenis_prw = ?", kdJenisPrw).First(&serviceType).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("radiology service type not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get radiology service type: %w", err)
	}
	return &serviceType, nil
}

// Search searches radiology service types by name or code
func (r *SQLiteRadiologyServiceTypeRepository) Search(ctx context.Context, query string, limit int) ([]model.RadiologyServiceType, error) {
	var serviceTypes []model.RadiologyServiceType
	searchPattern := "%" + query + "%"

	q := r.db.WithContext(ctx).Where("status = ?", "1").
		Where("kd_jenis_prw LIKE ? OR nm_perawatan LIKE ?", searchPattern, searchPattern)

	if limit > 0 {
		q = q.Limit(limit)
	}

	if err := q.Find(&serviceTypes).Error; err != nil {
		return nil, fmt.Errorf("failed to search radiology service types: %w", err)
	}
	return serviceTypes, nil
}
