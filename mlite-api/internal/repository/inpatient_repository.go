// Package repository provides data access layer for mLITE API
package repository

import (
	"context"

	"github.com/basoro/mlite-api/internal/model"
)

// InpatientRepository defines the interface for inpatient data operations
type InpatientRepository interface {
	// Ward operations
	GetAllWards(ctx context.Context) ([]model.Ward, error)
	GetWardByKdBangsal(ctx context.Context, kdBangsal string) (*model.Ward, error)
	CreateWard(ctx context.Context, ward *model.Ward) error
	UpdateWard(ctx context.Context, ward *model.Ward) error
	DeleteWard(ctx context.Context, kdBangsal string) error

	// Room operations
	GetAllRooms(ctx context.Context) ([]model.Room, error)
	GetRoomsByWard(ctx context.Context, kdBangsal string) ([]model.Room, error)
	GetRoomByKdKamar(ctx context.Context, kdKamar string) (*model.Room, error)
	GetAvailableRooms(ctx context.Context) ([]model.Room, error)
	CreateRoom(ctx context.Context, room *model.Room) error
	UpdateRoom(ctx context.Context, room *model.Room) error
	DeleteRoom(ctx context.Context, kdKamar string) error
	UpdateRoomStatus(ctx context.Context, kdKamar, status string) error

	// Room occupancy (KamarInap) operations
	GetAllOccupancies(ctx context.Context, page, perPage int, tglMasukFrom, tglMasukTo, statusPulang string) ([]model.RoomOccupancy, int64, error)
	GetOccupancyByNoRawat(ctx context.Context, noRawat string) (*model.RoomOccupancy, error)
	GetActiveOccupancies(ctx context.Context) ([]model.RoomOccupancy, error)
	GetOccupanciesByRoom(ctx context.Context, kdKamar string) ([]model.RoomOccupancy, error)
	CreateOccupancy(ctx context.Context, occupancy *model.RoomOccupancy) error
	UpdateOccupancy(ctx context.Context, occupancy *model.RoomOccupancy) error
	DischargePatient(ctx context.Context, noRawat string, dischargeData *model.RoomOccupancy) error
	DeleteOccupancy(ctx context.Context, noRawat string) error

	// Room doctor (DPJP Ranap) operations
	AddRoomDoctor(ctx context.Context, noRawat, kdDokter string) error
	RemoveRoomDoctor(ctx context.Context, noRawat, kdDokter string) error
	GetRoomDoctors(ctx context.Context, noRawat string) ([]model.RoomDoctor, error)

	// Statistics
	CountAvailableBedsByWard(ctx context.Context, kdBangsal string) (int64, error)
	CountOccupiedBedsByWard(ctx context.Context, kdBangsal string) (int64, error)
}
