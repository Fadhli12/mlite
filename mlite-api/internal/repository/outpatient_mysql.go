// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure MySQLOutpatientRepository implements OutpatientRepository interface
var _ OutpatientRepository = (*MySQLOutpatientRepository)(nil)
var _ DiagnosisRepository = (*MySQLDiagnosisRepository)(nil)
var _ ProcedureRepository = (*MySQLProcedureRepository)(nil)
var _ DiseaseRepository = (*MySQLDiseaseRepository)(nil)

// MySQLOutpatientRepository implements OutpatientRepository for MySQL database
type MySQLOutpatientRepository struct {
	db *gorm.DB
}

// NewMySQLOutpatientRepository creates a new MySQL outpatient repository instance
func NewMySQLOutpatientRepository(db *gorm.DB) *MySQLOutpatientRepository {
	return &MySQLOutpatientRepository{db: db}
}

// Create creates a new outpatient record in the database
func (r *MySQLOutpatientRepository) Create(ctx context.Context, record *model.OutpatientRecord) error {
	if err := r.db.WithContext(ctx).Create(record).Error; err != nil {
		return fmt.Errorf("failed to create outpatient record: %w", err)
	}
	return nil
}

// GetByNoRawat retrieves outpatient records by visit number from the database
func (r *MySQLOutpatientRepository) GetByNoRawat(ctx context.Context, noRawat string) ([]model.OutpatientRecord, error) {
	var records []model.OutpatientRecord
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("tgl_perawatan DESC, jam_rawat DESC").Find(&records).Error; err != nil {
		return nil, fmt.Errorf("failed to get outpatient records: %w", err)
	}
	return records, nil
}

// GetByNoRawatWithDetails retrieves outpatient records with diagnoses and procedures
func (r *MySQLOutpatientRepository) GetByNoRawatWithDetails(ctx context.Context, noRawat string) (*model.OutpatientRecordWithDetails, error) {
	// Get outpatient records
	records, err := r.GetByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("no outpatient records found")
	}

	// Get diagnoses
	var diagnoses []model.Diagnosis
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("prioritas ASC").Find(&diagnoses).Error; err != nil {
		return nil, fmt.Errorf("failed to get diagnoses: %w", err)
	}

	// Get procedures
	var procedures []model.Procedure
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("prioritas ASC").Find(&procedures).Error; err != nil {
		return nil, fmt.Errorf("failed to get procedures: %w", err)
	}

	// Build response with latest outpatient record
	result := &model.OutpatientRecordWithDetails{
		OutpatientRecord: records[0],
	}

	// Load disease details for diagnoses
	for i := range diagnoses {
		var penyakit model.Disease
		if err := r.db.WithContext(ctx).Where("kd_penyakit = ?", diagnoses[i].KdPenyakit).First(&penyakit).Error; err == nil {
			p := penyakit
			d := model.DiagnosisWithDisease{
				Diagnosis: diagnoses[i],
				Penyakit:  &p,
			}
			result.Diagnoses = append(result.Diagnoses, d)
		} else {
			result.Diagnoses = append(result.Diagnoses, model.DiagnosisWithDisease{
				Diagnosis: diagnoses[i],
			})
		}
	}

	// Load ICD9 details for procedures
	for i := range procedures {
		var icd9 model.ICD9
		if err := r.db.WithContext(ctx).Where("kode = ?", procedures[i].Kode).First(&icd9).Error; err == nil {
			p := model.ProcedureWithICD9{
				Procedure: procedures[i],
				ICD9:      &icd9,
			}
			result.Procedures = append(result.Procedures, p)
		} else {
			result.Procedures = append(result.Procedures, model.ProcedureWithICD9{
				Procedure: procedures[i],
			})
		}
	}

	return result, nil
}

// GetByID retrieves a single outpatient record by composite key
func (r *MySQLOutpatientRepository) GetByID(ctx context.Context, noRawat, tglPerawatan, jamRawat string) (*model.OutpatientRecord, error) {
	var record model.OutpatientRecord
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND tgl_perawatan = ? AND jam_rawat = ?", noRawat, tglPerawatan, jamRawat).First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("outpatient record not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get outpatient record: %w", err)
	}
	return &record, nil
}

// Update updates an existing outpatient record in the database
func (r *MySQLOutpatientRepository) Update(ctx context.Context, record *model.OutpatientRecord) error {
	if err := r.db.WithContext(ctx).Save(record).Error; err != nil {
		return fmt.Errorf("failed to update outpatient record: %w", err)
	}
	return nil
}

// Delete soft-deletes an outpatient record from the database
func (r *MySQLOutpatientRepository) Delete(ctx context.Context, noRawat, tglPerawatan, jamRawat string) error {
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND tgl_perawatan = ? AND jam_rawat = ?", noRawat, tglPerawatan, jamRawat).Delete(&model.OutpatientRecord{}).Error; err != nil {
		return fmt.Errorf("failed to delete outpatient record: %w", err)
	}
	return nil
}

// Restore restores a soft-deleted outpatient record
func (r *MySQLOutpatientRepository) Restore(ctx context.Context, noRawat, tglPerawatan, jamRawat string) error {
	if err := r.db.WithContext(ctx).Model(&model.OutpatientRecord{}).Unscoped().Where("no_rawat = ? AND tgl_perawatan = ? AND jam_rawat = ?", noRawat, tglPerawatan, jamRawat).Update("deleted_at", nil).Error; err != nil {
		return fmt.Errorf("failed to restore outpatient record: %w", err)
	}
	return nil
}

// HardDelete permanently deletes an outpatient record from the database
func (r *MySQLOutpatientRepository) HardDelete(ctx context.Context, noRawat, tglPerawatan, jamRawat string) error {
	if err := r.db.WithContext(ctx).Unscoped().Where("no_rawat = ? AND tgl_perawatan = ? AND jam_rawat = ?", noRawat, tglPerawatan, jamRawat).Delete(&model.OutpatientRecord{}).Error; err != nil {
		return fmt.Errorf("failed to hard delete outpatient record: %w", err)
	}
	return nil
}

// List retrieves outpatient records with pagination and filters
func (r *MySQLOutpatientRepository) List(ctx context.Context, page, perPage int, noRawat, tglFrom, tglTo string) ([]model.OutpatientRecord, int64, error) {
	var records []model.OutpatientRecord
	var total int64

	query := r.db.WithContext(ctx).Model(&model.OutpatientRecord{})

	// Apply noRawat filter
	if noRawat != "" {
		query = query.Where("no_rawat = ?", noRawat)
	}

	// Apply date range filter
	if tglFrom != "" {
		query = query.Where("tgl_perawatan >= ?", tglFrom)
	}
	if tglTo != "" {
		query = query.Where("tgl_perawatan <= ?", tglTo)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count outpatient records: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("tgl_perawatan DESC, jam_rawat DESC").Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list outpatient records: %w", err)
	}

	return records, total, nil
}

// ExistsByID checks if an outpatient record exists
func (r *MySQLOutpatientRepository) ExistsByID(ctx context.Context, noRawat, tglPerawatan, jamRawat string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.OutpatientRecord{}).Where("no_rawat = ? AND tgl_perawatan = ? AND jam_rawat = ?", noRawat, tglPerawatan, jamRawat).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check outpatient record existence: %w", err)
	}
	return count > 0, nil
}

// Count counts all outpatient records matching optional filters
func (r *MySQLOutpatientRepository) Count(ctx context.Context, noRawat string) (int64, error) {
	var total int64

	query := r.db.WithContext(ctx).Model(&model.OutpatientRecord{})

	if noRawat != "" {
		query = query.Where("no_rawat = ?", noRawat)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count outpatient records: %w", err)
	}

	return total, nil
}

// MySQLDiagnosisRepository implements DiagnosisRepository for MySQL database
type MySQLDiagnosisRepository struct {
	db *gorm.DB
}

// NewMySQLDiagnosisRepository creates a new MySQL diagnosis repository instance
func NewMySQLDiagnosisRepository(db *gorm.DB) *MySQLDiagnosisRepository {
	return &MySQLDiagnosisRepository{db: db}
}

// Create creates a new diagnosis in the database
func (r *MySQLDiagnosisRepository) Create(ctx context.Context, diagnosis *model.Diagnosis) error {
	if err := r.db.WithContext(ctx).Create(diagnosis).Error; err != nil {
		return fmt.Errorf("failed to create diagnosis: %w", err)
	}
	return nil
}

// GetByNoRawat retrieves all diagnoses for a visit
func (r *MySQLDiagnosisRepository) GetByNoRawat(ctx context.Context, noRawat string) ([]model.Diagnosis, error) {
	var diagnoses []model.Diagnosis
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("prioritas ASC").Find(&diagnoses).Error; err != nil {
		return nil, fmt.Errorf("failed to get diagnoses: %w", err)
	}
	return diagnoses, nil
}

// GetByNoRawatWithDetails retrieves diagnoses with disease details
func (r *MySQLDiagnosisRepository) GetByNoRawatWithDetails(ctx context.Context, noRawat string) ([]model.Diagnosis, error) {
	var diagnoses []model.Diagnosis
	if err := r.db.WithContext(ctx).Preload("Penyakit").Where("no_rawat = ?", noRawat).Order("prioritas ASC").Find(&diagnoses).Error; err != nil {
		return nil, fmt.Errorf("failed to get diagnoses with details: %w", err)
	}
	return diagnoses, nil
}

// Update updates an existing diagnosis in the database
func (r *MySQLDiagnosisRepository) Update(ctx context.Context, diagnosis *model.Diagnosis) error {
	if err := r.db.WithContext(ctx).Save(diagnosis).Error; err != nil {
		return fmt.Errorf("failed to update diagnosis: %w", err)
	}
	return nil
}

// Delete soft-deletes a diagnosis from the database
func (r *MySQLDiagnosisRepository) Delete(ctx context.Context, noRawat, kdPenyakit string) error {
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND kd_penyakit = ?", noRawat, kdPenyakit).Delete(&model.Diagnosis{}).Error; err != nil {
		return fmt.Errorf("failed to delete diagnosis: %w", err)
	}
	return nil
}

// HardDelete permanently deletes a diagnosis from the database
func (r *MySQLDiagnosisRepository) HardDelete(ctx context.Context, noRawat, kdPenyakit string) error {
	if err := r.db.WithContext(ctx).Unscoped().Where("no_rawat = ? AND kd_penyakit = ?", noRawat, kdPenyakit).Delete(&model.Diagnosis{}).Error; err != nil {
		return fmt.Errorf("failed to hard delete diagnosis: %w", err)
	}
	return nil
}

// Exists checks if a diagnosis exists
func (r *MySQLDiagnosisRepository) Exists(ctx context.Context, noRawat, kdPenyakit string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Diagnosis{}).Where("no_rawat = ? AND kd_penyakit = ?", noRawat, kdPenyakit).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check diagnosis existence: %w", err)
	}
	return count > 0, nil
}

// GetPrimaryDiagnosis retrieves the primary (prioritas=1) diagnosis for a visit
func (r *MySQLDiagnosisRepository) GetPrimaryDiagnosis(ctx context.Context, noRawat string) (*model.Diagnosis, error) {
	var diagnosis model.Diagnosis
	if err := r.db.WithContext(ctx).Preload("Penyakit").Where("no_rawat = ? AND prioritas = 1", noRawat).First(&diagnosis).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get primary diagnosis: %w", err)
	}
	return &diagnosis, nil
}

// MySQLProcedureRepository implements ProcedureRepository for MySQL database
type MySQLProcedureRepository struct {
	db *gorm.DB
}

// NewMySQLProcedureRepository creates a new MySQL procedure repository instance
func NewMySQLProcedureRepository(db *gorm.DB) *MySQLProcedureRepository {
	return &MySQLProcedureRepository{db: db}
}

// Create creates a new procedure in the database
func (r *MySQLProcedureRepository) Create(ctx context.Context, procedure *model.Procedure) error {
	if err := r.db.WithContext(ctx).Create(procedure).Error; err != nil {
		return fmt.Errorf("failed to create procedure: %w", err)
	}
	return nil
}

// GetByNoRawat retrieves all procedures for a visit
func (r *MySQLProcedureRepository) GetByNoRawat(ctx context.Context, noRawat string) ([]model.Procedure, error) {
	var procedures []model.Procedure
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Order("prioritas ASC").Find(&procedures).Error; err != nil {
		return nil, fmt.Errorf("failed to get procedures: %w", err)
	}
	return procedures, nil
}

// Update updates an existing procedure in the database
func (r *MySQLProcedureRepository) Update(ctx context.Context, procedure *model.Procedure) error {
	if err := r.db.WithContext(ctx).Save(procedure).Error; err != nil {
		return fmt.Errorf("failed to update procedure: %w", err)
	}
	return nil
}

// Delete soft-deletes a procedure from the database
func (r *MySQLProcedureRepository) Delete(ctx context.Context, noRawat, kode string) error {
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND kode = ?", noRawat, kode).Delete(&model.Procedure{}).Error; err != nil {
		return fmt.Errorf("failed to delete procedure: %w", err)
	}
	return nil
}

// HardDelete permanently deletes a procedure from the database
func (r *MySQLProcedureRepository) HardDelete(ctx context.Context, noRawat, kode string) error {
	if err := r.db.WithContext(ctx).Unscoped().Where("no_rawat = ? AND kode = ?", noRawat, kode).Delete(&model.Procedure{}).Error; err != nil {
		return fmt.Errorf("failed to hard delete procedure: %w", err)
	}
	return nil
}

// Exists checks if a procedure exists
func (r *MySQLProcedureRepository) Exists(ctx context.Context, noRawat, kode string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Procedure{}).Where("no_rawat = ? AND kode = ?", noRawat, kode).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check procedure existence: %w", err)
	}
	return count > 0, nil
}

// MySQLDiseaseRepository implements DiseaseRepository for MySQL database
type MySQLDiseaseRepository struct {
	db *gorm.DB
}

// NewMySQLDiseaseRepository creates a new MySQL disease repository instance
func NewMySQLDiseaseRepository(db *gorm.DB) *MySQLDiseaseRepository {
	return &MySQLDiseaseRepository{db: db}
}

// GetAll retrieves all active diseases
func (r *MySQLDiseaseRepository) GetAll(ctx context.Context) ([]model.Disease, error) {
	var diseases []model.Disease
	if err := r.db.WithContext(ctx).Where("status = ?", "1").Find(&diseases).Error; err != nil {
		return nil, fmt.Errorf("failed to get diseases: %w", err)
	}
	return diseases, nil
}

// GetByKdPenyakit retrieves a disease by code
func (r *MySQLDiseaseRepository) GetByKdPenyakit(ctx context.Context, kdPenyakit string) (*model.Disease, error) {
	var disease model.Disease
	if err := r.db.WithContext(ctx).Where("kd_penyakit = ?", kdPenyakit).First(&disease).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("disease not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get disease: %w", err)
	}
	return &disease, nil
}

// Search searches diseases by name or code
func (r *MySQLDiseaseRepository) Search(ctx context.Context, query string, limit int) ([]model.Disease, error) {
	var diseases []model.Disease
	searchPattern := "%" + query + "%"

	q := r.db.WithContext(ctx).Where("status = ?", "1").
		Where("kd_penyakit LIKE ? OR nm_penyakit LIKE ?", searchPattern, searchPattern)

	if limit > 0 {
		q = q.Limit(limit)
	}

	if err := q.Find(&diseases).Error; err != nil {
		return nil, fmt.Errorf("failed to search diseases: %w", err)
	}
	return diseases, nil
}
