// Package repository provides data access layer for mLITE API
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"gorm.io/gorm"
)

// Ensure SQLiteInpatientRepository implements InpatientRepository interface
var _ InpatientRepository = (*SQLiteInpatientRepository)(nil)

// SQLiteInpatientRepository implements InpatientRepository for SQLite database
type SQLiteInpatientRepository struct {
	db *gorm.DB
}

// NewSQLiteInpatientRepository creates a new SQLite inpatient repository instance
func NewSQLiteInpatientRepository(db *gorm.DB) *SQLiteInpatientRepository {
	return &SQLiteInpatientRepository{db: db}
}

// Ward operations

func (r *SQLiteInpatientRepository) GetAllWards(ctx context.Context) ([]model.Ward, error) {
	var wards []model.Ward
	if err := r.db.WithContext(ctx).Where("status = ?", "1").Order("kd_bangsal ASC").Find(&wards).Error; err != nil {
		return nil, fmt.Errorf("failed to get wards: %w", err)
	}
	return wards, nil
}

func (r *SQLiteInpatientRepository) GetWardByKdBangsal(ctx context.Context, kdBangsal string) (*model.Ward, error) {
	var ward model.Ward
	if err := r.db.WithContext(ctx).Preload("Rooms").First(&ward, "kd_bangsal = ?", kdBangsal).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("ward not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get ward: %w", err)
	}
	return &ward, nil
}

func (r *SQLiteInpatientRepository) CreateWard(ctx context.Context, ward *model.Ward) error {
	if err := r.db.WithContext(ctx).Create(ward).Error; err != nil {
		return fmt.Errorf("failed to create ward: %w", err)
	}
	return nil
}

func (r *SQLiteInpatientRepository) UpdateWard(ctx context.Context, ward *model.Ward) error {
	if err := r.db.WithContext(ctx).Save(ward).Error; err != nil {
		return fmt.Errorf("failed to update ward: %w", err)
	}
	return nil
}

func (r *SQLiteInpatientRepository) DeleteWard(ctx context.Context, kdBangsal string) error {
	if err := r.db.WithContext(ctx).Model(&model.Ward{}).Where("kd_bangsal = ?", kdBangsal).Update("status", "0").Error; err != nil {
		return fmt.Errorf("failed to delete ward: %w", err)
	}
	return nil
}

// Room operations

func (r *SQLiteInpatientRepository) GetAllRooms(ctx context.Context) ([]model.Room, error) {
	var rooms []model.Room
	if err := r.db.WithContext(ctx).Preload("Ward").Where("statusdata = ?", "1").Order("kd_kamar ASC").Find(&rooms).Error; err != nil {
		return nil, fmt.Errorf("failed to get rooms: %w", err)
	}
	return rooms, nil
}

func (r *SQLiteInpatientRepository) GetRoomsByWard(ctx context.Context, kdBangsal string) ([]model.Room, error) {
	var rooms []model.Room
	if err := r.db.WithContext(ctx).Where("kd_bangsal = ? AND statusdata = ?", kdBangsal, "1").Order("kd_kamar ASC").Find(&rooms).Error; err != nil {
		return nil, fmt.Errorf("failed to get rooms by ward: %w", err)
	}
	return rooms, nil
}

func (r *SQLiteInpatientRepository) GetRoomByKdKamar(ctx context.Context, kdKamar string) (*model.Room, error) {
	var room model.Room
	if err := r.db.WithContext(ctx).Preload("Ward").First(&room, "kd_kamar = ?", kdKamar).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("room not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get room: %w", err)
	}
	return &room, nil
}

func (r *SQLiteInpatientRepository) GetAvailableRooms(ctx context.Context) ([]model.Room, error) {
	var rooms []model.Room
	if err := r.db.WithContext(ctx).Preload("Ward").Where("status = ? AND statusdata = ?", "KOSONG", "1").Order("kd_kamar ASC").Find(&rooms).Error; err != nil {
		return nil, fmt.Errorf("failed to get available rooms: %w", err)
	}
	return rooms, nil
}

func (r *SQLiteInpatientRepository) CreateRoom(ctx context.Context, room *model.Room) error {
	if err := r.db.WithContext(ctx).Create(room).Error; err != nil {
		return fmt.Errorf("failed to create room: %w", err)
	}
	return nil
}

func (r *SQLiteInpatientRepository) UpdateRoom(ctx context.Context, room *model.Room) error {
	if err := r.db.WithContext(ctx).Save(room).Error; err != nil {
		return fmt.Errorf("failed to update room: %w", err)
	}
	return nil
}

func (r *SQLiteInpatientRepository) DeleteRoom(ctx context.Context, kdKamar string) error {
	if err := r.db.WithContext(ctx).Model(&model.Room{}).Where("kd_kamar = ?", kdKamar).Update("statusdata", "0").Error; err != nil {
		return fmt.Errorf("failed to delete room: %w", err)
	}
	return nil
}

func (r *SQLiteInpatientRepository) UpdateRoomStatus(ctx context.Context, kdKamar, status string) error {
	if err := r.db.WithContext(ctx).Model(&model.Room{}).Where("kd_kamar = ?", kdKamar).Update("status", status).Error; err != nil {
		return fmt.Errorf("failed to update room status: %w", err)
	}
	return nil
}

// Room occupancy operations

func (r *SQLiteInpatientRepository) GetAllOccupancies(ctx context.Context, page, perPage int, tglMasukFrom, tglMasukTo, statusPulang string) ([]model.RoomOccupancy, int64, error) {
	var occupancies []model.RoomOccupancy
	var total int64

	query := r.db.WithContext(ctx).Model(&model.RoomOccupancy{}).Preload("Room").Preload("Room.Ward")

	// Apply date range filter
	if tglMasukFrom != "" {
		query = query.Where("tgl_masuk >= ?", tglMasukFrom)
	}
	if tglMasukTo != "" {
		query = query.Where("tgl_masuk <= ?", tglMasukTo)
	}

	// Apply discharge status filter
	if statusPulang != "" {
		if statusPulang == "-" {
			// Active inpatients (not discharged yet)
			query = query.Where("stts_pulang = ?", "-")
		} else if statusPulang == "all" {
			// All inpatients, no filter
		} else {
			query = query.Where("stts_pulang = ?", statusPulang)
		}
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count occupancies: %w", err)
	}

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("tgl_masuk DESC, jam_masuk DESC").Find(&occupancies).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get occupancies: %w", err)
	}

	// Load doctors for each occupancy
	for i := range occupancies {
		doctors, _ := r.GetRoomDoctors(ctx, occupancies[i].NoRawat)
		occupancies[i].Doctors = doctors
	}

	return occupancies, total, nil
}

func (r *SQLiteInpatientRepository) GetOccupancyByNoRawat(ctx context.Context, noRawat string) (*model.RoomOccupancy, error) {
	var occupancy model.RoomOccupancy
	if err := r.db.WithContext(ctx).Preload("Room").Preload("Room.Ward").
		First(&occupancy, "no_rawat = ?", noRawat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("occupancy not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get occupancy: %w", err)
	}

	// Load doctors
	doctors, _ := r.GetRoomDoctors(ctx, noRawat)
	occupancy.Doctors = doctors

	return &occupancy, nil
}

func (r *SQLiteInpatientRepository) GetActiveOccupancies(ctx context.Context) ([]model.RoomOccupancy, error) {
	var occupancies []model.RoomOccupancy
	if err := r.db.WithContext(ctx).Preload("Room").Preload("Room.Ward").
		Where("stts_pulang = ?", "-").
		Order("tgl_masuk DESC, jam_masuk DESC").
		Find(&occupancies).Error; err != nil {
		return nil, fmt.Errorf("failed to get active occupancies: %w", err)
	}

	// Load doctors for each occupancy
	for i := range occupancies {
		doctors, _ := r.GetRoomDoctors(ctx, occupancies[i].NoRawat)
		occupancies[i].Doctors = doctors
	}

	return occupancies, nil
}

func (r *SQLiteInpatientRepository) GetOccupanciesByRoom(ctx context.Context, kdKamar string) ([]model.RoomOccupancy, error) {
	var occupancies []model.RoomOccupancy
	if err := r.db.WithContext(ctx).
		Where("kd_kamar = ?", kdKamar).
		Order("tgl_masuk DESC, jam_masuk DESC").
		Find(&occupancies).Error; err != nil {
		return nil, fmt.Errorf("failed to get occupancies by room: %w", err)
	}
	return occupancies, nil
}

func (r *SQLiteInpatientRepository) CreateOccupancy(ctx context.Context, occupancy *model.RoomOccupancy) error {
	if err := r.db.WithContext(ctx).Create(occupancy).Error; err != nil {
		return fmt.Errorf("failed to create occupancy: %w", err)
	}
	return nil
}

func (r *SQLiteInpatientRepository) UpdateOccupancy(ctx context.Context, occupancy *model.RoomOccupancy) error {
	if err := r.db.WithContext(ctx).Save(occupancy).Error; err != nil {
		return fmt.Errorf("failed to update occupancy: %w", err)
	}
	return nil
}

func (r *SQLiteInpatientRepository) DischargePatient(ctx context.Context, noRawat string, dischargeData *model.RoomOccupancy) error {
	updates := map[string]interface{}{
		"stts_pulang":    dischargeData.SttsPulang,
		"tgl_keluar":     dischargeData.TglKeluar,
		"jam_keluar":     dischargeData.JamKeluar,
		"diagnosa_akhir": dischargeData.DiagnosaAkhir,
		"lama":           dischargeData.Lama,
		"ttl_biaya":      dischargeData.TtlBiaya,
	}

	if err := r.db.WithContext(ctx).Model(&model.RoomOccupancy{}).Where("no_rawat = ?", noRawat).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to discharge patient: %w", err)
	}

	// Update room status to empty
	if dischargeData.KdKamar != "" {
		if err := r.UpdateRoomStatus(ctx, dischargeData.KdKamar, "KOSONG"); err != nil {
			return fmt.Errorf("failed to update room status: %w", err)
		}
	}

	return nil
}

func (r *SQLiteInpatientRepository) DeleteOccupancy(ctx context.Context, noRawat string) error {
	if err := r.db.WithContext(ctx).Where("no_rawat = ?", noRawat).Delete(&model.RoomOccupancy{}).Error; err != nil {
		return fmt.Errorf("failed to delete occupancy: %w", err)
	}
	return nil
}

// Room doctor operations

func (r *SQLiteInpatientRepository) AddRoomDoctor(ctx context.Context, noRawat, kdDokter string) error {
	roomDoctor := model.RoomDoctor{
		NoRawat:  noRawat,
		KdDokter: kdDokter,
	}
	if err := r.db.WithContext(ctx).Create(&roomDoctor).Error; err != nil {
		return fmt.Errorf("failed to add room doctor: %w", err)
	}
	return nil
}

func (r *SQLiteInpatientRepository) RemoveRoomDoctor(ctx context.Context, noRawat, kdDokter string) error {
	if err := r.db.WithContext(ctx).Where("no_rawat = ? AND kd_dokter = ?", noRawat, kdDokter).Delete(&model.RoomDoctor{}).Error; err != nil {
		return fmt.Errorf("failed to remove room doctor: %w", err)
	}
	return nil
}

func (r *SQLiteInpatientRepository) GetRoomDoctors(ctx context.Context, noRawat string) ([]model.RoomDoctor, error) {
	var doctors []model.RoomDoctor
	if err := r.db.WithContext(ctx).Preload("Doctor").Where("no_rawat = ?", noRawat).Find(&doctors).Error; err != nil {
		return nil, fmt.Errorf("failed to get room doctors: %w", err)
	}
	return doctors, nil
}

// Statistics

func (r *SQLiteInpatientRepository) CountAvailableBedsByWard(ctx context.Context, kdBangsal string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Room{}).
		Where("kd_bangsal = ? AND status = ? AND statusdata = ?", kdBangsal, "KOSONG", "1").
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count available beds: %w", err)
	}
	return count, nil
}

func (r *SQLiteInpatientRepository) CountOccupiedBedsByWard(ctx context.Context, kdBangsal string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Room{}).
		Where("kd_bangsal = ? AND status = ? AND statusdata = ?", kdBangsal, "ISI", "1").
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count occupied beds: %w", err)
	}
	return count, nil
}
