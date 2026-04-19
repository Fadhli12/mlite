// Package service provides business logic layer for mLITE API
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
)

var (
	ErrWardNotFound       = errors.New("ward not found")
	ErrRoomNotFound       = errors.New("room not found")
	ErrOccupancyNotFound  = errors.New("occupancy not found")
	ErrRoomOccupied       = errors.New("room is already occupied")
	ErrPatientNotAdmitted = errors.New("patient is not currently admitted")
)

// InpatientService provides business logic for inpatient operations
type InpatientService struct {
	repo repository.InpatientRepository
}

// NewInpatientService creates a new InpatientService instance
func NewInpatientService(repo repository.InpatientRepository) *InpatientService {
	return &InpatientService{
		repo: repo,
	}
}

// Ward operations

// GetAllWards retrieves all active wards
func (s *InpatientService) GetAllWards(ctx context.Context) ([]model.Ward, error) {
	return s.repo.GetAllWards(ctx)
}

// GetWard retrieves a ward by its code
func (s *InpatientService) GetWard(ctx context.Context, kdBangsal string) (*model.Ward, error) {
	ward, err := s.repo.GetWardByKdBangsal(ctx, kdBangsal)
	if err != nil {
		return nil, ErrWardNotFound
	}
	return ward, nil
}

// CreateWard creates a new ward
func (s *InpatientService) CreateWard(ctx context.Context, ward *model.Ward) error {
	ward.Status = "1"
	ward.CreatedAt = time.Now()
	ward.UpdatedAt = time.Now()
	return s.repo.CreateWard(ctx, ward)
}

// UpdateWard updates an existing ward
func (s *InpatientService) UpdateWard(ctx context.Context, ward *model.Ward) error {
	// Check if ward exists
	_, err := s.repo.GetWardByKdBangsal(ctx, ward.KdBangsal)
	if err != nil {
		return ErrWardNotFound
	}
	ward.UpdatedAt = time.Now()
	return s.repo.UpdateWard(ctx, ward)
}

// DeleteWard soft-deletes a ward
func (s *InpatientService) DeleteWard(ctx context.Context, kdBangsal string) error {
	// Check if ward exists
	_, err := s.repo.GetWardByKdBangsal(ctx, kdBangsal)
	if err != nil {
		return ErrWardNotFound
	}
	return s.repo.DeleteWard(ctx, kdBangsal)
}

// Room operations

// GetAllRooms retrieves all active rooms
func (s *InpatientService) GetAllRooms(ctx context.Context) ([]model.Room, error) {
	return s.repo.GetAllRooms(ctx)
}

// GetRoomsByWard retrieves rooms by ward code
func (s *InpatientService) GetRoomsByWard(ctx context.Context, kdBangsal string) ([]model.Room, error) {
	// Verify ward exists
	_, err := s.repo.GetWardByKdBangsal(ctx, kdBangsal)
	if err != nil {
		return nil, ErrWardNotFound
	}
	return s.repo.GetRoomsByWard(ctx, kdBangsal)
}

// GetRoom retrieves a room by its code
func (s *InpatientService) GetRoom(ctx context.Context, kdKamar string) (*model.Room, error) {
	room, err := s.repo.GetRoomByKdKamar(ctx, kdKamar)
	if err != nil {
		return nil, ErrRoomNotFound
	}
	return room, nil
}

// GetAvailableRooms retrieves all available (empty) rooms
func (s *InpatientService) GetAvailableRooms(ctx context.Context) ([]model.Room, error) {
	return s.repo.GetAvailableRooms(ctx)
}

// CreateRoom creates a new room
func (s *InpatientService) CreateRoom(ctx context.Context, room *model.Room) error {
	// Verify ward exists
	_, err := s.repo.GetWardByKdBangsal(ctx, room.KdBangsal)
	if err != nil {
		return ErrWardNotFound
	}

	room.Status = "KOSONG"
	room.StatusData = "1"
	room.CreatedAt = time.Now()
	room.UpdatedAt = time.Now()
	return s.repo.CreateRoom(ctx, room)
}

// UpdateRoom updates an existing room
func (s *InpatientService) UpdateRoom(ctx context.Context, room *model.Room) error {
	// Check if room exists
	_, err := s.repo.GetRoomByKdKamar(ctx, room.KdKamar)
	if err != nil {
		return ErrRoomNotFound
	}
	room.UpdatedAt = time.Now()
	return s.repo.UpdateRoom(ctx, room)
}

// DeleteRoom soft-deletes a room
func (s *InpatientService) DeleteRoom(ctx context.Context, kdKamar string) error {
	// Check if room exists
	_, err := s.repo.GetRoomByKdKamar(ctx, kdKamar)
	if err != nil {
		return ErrRoomNotFound
	}
	return s.repo.DeleteRoom(ctx, kdKamar)
}

// Room occupancy operations

// GetAllOccupancies retrieves all room occupancies with pagination
func (s *InpatientService) GetAllOccupancies(ctx context.Context, page, perPage int, tglMasukFrom, tglMasukTo, statusPulang string) ([]model.RoomOccupancy, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}
	return s.repo.GetAllOccupancies(ctx, page, perPage, tglMasukFrom, tglMasukTo, statusPulang)
}

// GetOccupancy retrieves a room occupancy by visit number
func (s *InpatientService) GetOccupancy(ctx context.Context, noRawat string) (*model.RoomOccupancy, error) {
	occupancy, err := s.repo.GetOccupancyByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, ErrOccupancyNotFound
	}
	return occupancy, nil
}

// GetActiveOccupancies retrieves all currently active inpatient admissions
func (s *InpatientService) GetActiveOccupancies(ctx context.Context) ([]model.RoomOccupancy, error) {
	return s.repo.GetActiveOccupancies(ctx)
}

// AdmitPatientRequest represents the admission request
type AdmitPatientRequest struct {
	NoRawat      string  `json:"no_rawat" binding:"required"`
	KdKamar      string  `json:"kd_kamar" binding:"required"`
	TrfKamar     float64 `json:"trf_kamar"`
	DiagnosaAwal string  `json:"diagnosa_awal"`
	TglMasuk     string  `json:"tgl_masuk"` // YYYY-MM-DD
	JamMasuk     string  `json:"jam_masuk"` // HH:MM:SS
}

// AdmitPatient admits a patient to an inpatient room
func (s *InpatientService) AdmitPatient(ctx context.Context, req *AdmitPatientRequest) (*model.RoomOccupancy, error) {
	// Verify room exists and is available
	room, err := s.repo.GetRoomByKdKamar(ctx, req.KdKamar)
	if err != nil {
		return nil, ErrRoomNotFound
	}

	if room.Status == "ISI" {
		return nil, ErrRoomOccupied
	}

	// Set default times if not provided
	tglMasuk := req.TglMasuk
	jamMasuk := req.JamMasuk
	if tglMasuk == "" {
		tglMasuk = time.Now().Format("2006-01-02")
	}
	if jamMasuk == "" {
		jamMasuk = time.Now().Format("15:04:05")
	}

	// Get room tariff if not provided
	trfKamar := req.TrfKamar
	if trfKamar == 0 {
		trfKamar = room.TrfKamar
	}

	occupancy := &model.RoomOccupancy{
		NoRawat:      req.NoRawat,
		KdKamar:      req.KdKamar,
		TrfKamar:     trfKamar,
		Lama:         0,
		TglMasuk:     tglMasuk,
		JamMasuk:     jamMasuk,
		TtlBiaya:     0,
		DiagnosaAwal: req.DiagnosaAwal,
		SttsPulang:   "-",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.repo.CreateOccupancy(ctx, occupancy); err != nil {
		return nil, fmt.Errorf("failed to admit patient: %w", err)
	}

	// Update room status to occupied
	if err := s.repo.UpdateRoomStatus(ctx, req.KdKamar, "ISI"); err != nil {
		return nil, fmt.Errorf("failed to update room status: %w", err)
	}

	return occupancy, nil
}

// DischargePatientRequest represents the discharge request
type DischargePatientRequest struct {
	KdKamar       string  `json:"kd_kamar"`
	SttsPulang    string  `json:"stts_pulang" binding:"required"`
	TglKeluar     string  `json:"tgl_keluar"` // YYYY-MM-DD
	JamKeluar     string  `json:"jam_keluar"` // HH:MM:SS
	DiagnosaAkhir string  `json:"diagnosa_akhir"`
	Lama          int     `json:"lama"`
	TtlBiaya      float64 `json:"ttl_biaya"`
}

// DischargePatient discharges a patient from inpatient care
func (s *InpatientService) DischargePatient(ctx context.Context, noRawat string, req *DischargePatientRequest) (*model.RoomOccupancy, error) {
	// Get current occupancy
	occupancy, err := s.repo.GetOccupancyByNoRawat(ctx, noRawat)
	if err != nil {
		return nil, ErrOccupancyNotFound
	}

	// Check if already discharged
	if occupancy.SttsPulang != "-" {
		return nil, ErrPatientNotAdmitted
	}

	// Set discharge times if not provided
	tglKeluar := req.TglKeluar
	jamKeluar := req.JamKeluar
	if tglKeluar == "" {
		tglKeluar = time.Now().Format("2006-01-02")
		occupancy.TglKeluar = &tglKeluar
	} else {
		occupancy.TglKeluar = &tglKeluar
	}
	if jamKeluar == "" {
		jamKeluar = time.Now().Format("15:04:05")
		occupancy.JamKeluar = &jamKeluar
	} else {
		occupancy.JamKeluar = &jamKeluar
	}

	// Use room from current occupancy if not provided
	kdKamar := req.KdKamar
	if kdKamar == "" {
		kdKamar = occupancy.KdKamar
	}

	// Calculate total cost if not provided
	ttlBiaya := req.TtlBiaya
	if ttlBiaya == 0 {
		ttlBiaya = occupancy.TrfKamar * float64(req.Lama)
	}

	dischargeData := &model.RoomOccupancy{
		KdKamar:       kdKamar,
		SttsPulang:    req.SttsPulang,
		TglKeluar:     occupancy.TglKeluar,
		JamKeluar:     occupancy.JamKeluar,
		DiagnosaAkhir: req.DiagnosaAkhir,
		Lama:          req.Lama,
		TtlBiaya:      ttlBiaya,
	}

	if err := s.repo.DischargePatient(ctx, noRawat, dischargeData); err != nil {
		return nil, fmt.Errorf("failed to discharge patient: %w", err)
	}

	// Return updated occupancy
	updated, _ := s.repo.GetOccupancyByNoRawat(ctx, noRawat)
	return updated, nil
}

// UpdateOccupancy updates room occupancy information
func (s *InpatientService) UpdateOccupancy(ctx context.Context, occupancy *model.RoomOccupancy) error {
	// Check if occupancy exists
	_, err := s.repo.GetOccupancyByNoRawat(ctx, occupancy.NoRawat)
	if err != nil {
		return ErrOccupancyNotFound
	}
	occupancy.UpdatedAt = time.Now()
	return s.repo.UpdateOccupancy(ctx, occupancy)
}

// DeleteOccupancy deletes a room occupancy record
func (s *InpatientService) DeleteOccupancy(ctx context.Context, noRawat string) error {
	// Check if occupancy exists
	occupancy, err := s.repo.GetOccupancyByNoRawat(ctx, noRawat)
	if err != nil {
		return ErrOccupancyNotFound
	}

	// Update room status to empty if currently occupied
	if occupancy.SttsPulang == "-" {
		if err := s.repo.UpdateRoomStatus(ctx, occupancy.KdKamar, "KOSONG"); err != nil {
			return fmt.Errorf("failed to update room status: %w", err)
		}
	}

	return s.repo.DeleteOccupancy(ctx, noRawat)
}

// Room doctor operations

// AddRoomDoctor assigns a doctor to an inpatient case
func (s *InpatientService) AddRoomDoctor(ctx context.Context, noRawat, kdDokter string) error {
	// Verify occupancy exists
	_, err := s.repo.GetOccupancyByNoRawat(ctx, noRawat)
	if err != nil {
		return ErrOccupancyNotFound
	}
	return s.repo.AddRoomDoctor(ctx, noRawat, kdDokter)
}

// RemoveRoomDoctor removes a doctor from an inpatient case
func (s *InpatientService) RemoveRoomDoctor(ctx context.Context, noRawat, kdDokter string) error {
	return s.repo.RemoveRoomDoctor(ctx, noRawat, kdDokter)
}

// GetRoomDoctors retrieves all doctors assigned to an inpatient case
func (s *InpatientService) GetRoomDoctors(ctx context.Context, noRawat string) ([]model.RoomDoctor, error) {
	return s.repo.GetRoomDoctors(ctx, noRawat)
}

// Statistics

// GetWardStats returns bed statistics for a ward
func (s *InpatientService) GetWardStats(ctx context.Context, kdBangsal string) (map[string]int64, error) {
	available, err := s.repo.CountAvailableBedsByWard(ctx, kdBangsal)
	if err != nil {
		return nil, fmt.Errorf("failed to count available beds: %w", err)
	}

	occupied, err := s.repo.CountOccupiedBedsByWard(ctx, kdBangsal)
	if err != nil {
		return nil, fmt.Errorf("failed to count occupied beds: %w", err)
	}

	return map[string]int64{
		"available": available,
		"occupied":  occupied,
		"total":     available + occupied,
	}, nil
}
