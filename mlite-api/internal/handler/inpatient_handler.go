// Package handler provides HTTP request handlers for mLITE API
package handler

import (
	"net/http"
	"time"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/service"
	"github.com/basoro/mlite-api/pkg/util"
	"github.com/gin-gonic/gin"
)

// InpatientHandler handles inpatient management requests
type InpatientHandler struct {
	inpatientService *service.InpatientService
}

// NewInpatientHandler creates a new InpatientHandler instance
func NewInpatientHandler(inpatientService *service.InpatientService) *InpatientHandler {
	return &InpatientHandler{
		inpatientService: inpatientService,
	}
}

// ============ Ward Handlers ============

// ListWards handles listing all wards
// @Summary List wards
// @Description List all hospital wards (bangsal)
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]model.Ward}
// @Failure 500 {object} util.Response
// @Router /api/v1/wards [get]
func (h *InpatientHandler) ListWards(c *gin.Context) {
	wards, err := h.inpatientService.GetAllWards(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch wards: "+err.Error(), "FETCH_ERROR")
		return
	}

	util.Success(c, wards)
}

// GetWard handles retrieving a ward by code
// @Summary Get ward
// @Description Get ward by code (kd_bangsal)
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Param kdBangsal path string true "Ward Code"
// @Success 200 {object} util.Response{data=model.Ward}
// @Failure 404 {object} util.Response
// @Router /api/v1/wards/{kdBangsal} [get]
func (h *InpatientHandler) GetWard(c *gin.Context) {
	kdBangsal := c.Param("kdBangsal")
	if kdBangsal == "" {
		util.Error(c, http.StatusBadRequest, "Ward code is required", "INVALID_ID")
		return
	}

	ward, err := h.inpatientService.GetWard(c.Request.Context(), kdBangsal)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Ward not found", "WARD_NOT_FOUND")
		return
	}

	util.Success(c, ward)
}

// CreateWardRequest represents the create ward request body
type CreateWardRequest struct {
	KdBangsal string `json:"kd_bangsal" binding:"required"`
	NmBangsal string `json:"nm_bangsal"`
	Status    string `json:"status"`
}

// CreateWard handles creating a new ward
// @Summary Create ward
// @Description Create a new hospital ward
// @Tags inpatient
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateWardRequest true "Ward data"
// @Success 201 {object} util.Response{data=model.Ward}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/wards [post]
func (h *InpatientHandler) CreateWard(c *gin.Context) {
	var req CreateWardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	ward := &model.Ward{
		KdBangsal: req.KdBangsal,
		NmBangsal: req.NmBangsal,
		Status:    req.Status,
	}

	if ward.Status == "" {
		ward.Status = "1"
	}

	if err := h.inpatientService.CreateWard(c.Request.Context(), ward); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to create ward: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    ward,
		Message: "Ward created successfully",
	})
}

// UpdateWardRequest represents the update ward request body
type UpdateWardRequest struct {
	NmBangsal *string `json:"nm_bangsal"`
	Status    *string `json:"status"`
}

// UpdateWard handles updating a ward
// @Summary Update ward
// @Description Update ward by code
// @Tags inpatient
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param kdBangsal path string true "Ward Code"
// @Param request body UpdateWardRequest true "Ward data"
// @Success 200 {object} util.Response{data=model.Ward}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/wards/{kdBangsal} [put]
func (h *InpatientHandler) UpdateWard(c *gin.Context) {
	kdBangsal := c.Param("kdBangsal")
	if kdBangsal == "" {
		util.Error(c, http.StatusBadRequest, "Ward code is required", "INVALID_ID")
		return
	}

	ward, err := h.inpatientService.GetWard(c.Request.Context(), kdBangsal)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Ward not found", "WARD_NOT_FOUND")
		return
	}

	var req UpdateWardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	if req.NmBangsal != nil {
		ward.NmBangsal = *req.NmBangsal
	}
	if req.Status != nil {
		ward.Status = *req.Status
	}

	if err := h.inpatientService.UpdateWard(c.Request.Context(), ward); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update ward: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, ward)
}

// DeleteWard handles deleting a ward
// @Summary Delete ward
// @Description Soft delete ward by code
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Param kdBangsal path string true "Ward Code"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/wards/{kdBangsal} [delete]
func (h *InpatientHandler) DeleteWard(c *gin.Context) {
	kdBangsal := c.Param("kdBangsal")
	if kdBangsal == "" {
		util.Error(c, http.StatusBadRequest, "Ward code is required", "INVALID_ID")
		return
	}

	if err := h.inpatientService.DeleteWard(c.Request.Context(), kdBangsal); err != nil {
		if err == service.ErrWardNotFound {
			util.Error(c, http.StatusNotFound, "Ward not found", "WARD_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete ward", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Ward deleted successfully",
	})
}

// ============ Room Handlers ============

// ListRooms handles listing all rooms in a ward
// @Summary List rooms in ward
// @Description List all rooms in a specific ward
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Param kdBangsal path string true "Ward Code"
// @Success 200 {object} util.Response{data=[]model.Room}
// @Failure 404 {object} util.Response
// @Router /api/v1/wards/{kdBangsal}/rooms [get]
func (h *InpatientHandler) ListRoomsByWard(c *gin.Context) {
	kdBangsal := c.Param("kdBangsal")
	if kdBangsal == "" {
		util.Error(c, http.StatusBadRequest, "Ward code is required", "INVALID_ID")
		return
	}

	rooms, err := h.inpatientService.GetRoomsByWard(c.Request.Context(), kdBangsal)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Ward not found", "WARD_NOT_FOUND")
		return
	}

	util.Success(c, rooms)
}

// ListAllRooms handles listing all rooms
// @Summary List all rooms
// @Description List all hospital rooms
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]model.Room}
// @Failure 500 {object} util.Response
// @Router /api/v1/rooms [get]
func (h *InpatientHandler) ListAllRooms(c *gin.Context) {
	rooms, err := h.inpatientService.GetAllRooms(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch rooms", "FETCH_ERROR")
		return
	}

	util.Success(c, rooms)
}

// ListAvailableRooms handles listing available rooms
// @Summary List available rooms
// @Description List all available (empty) hospital rooms
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]model.Room}
// @Failure 500 {object} util.Response
// @Router /api/v1/rooms/available [get]
func (h *InpatientHandler) ListAvailableRooms(c *gin.Context) {
	rooms, err := h.inpatientService.GetAvailableRooms(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch available rooms", "FETCH_ERROR")
		return
	}

	util.Success(c, rooms)
}

// GetRoom handles retrieving a room by code
// @Summary Get room
// @Description Get room by code (kd_kamar)
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Param kdKamar path string true "Room Code"
// @Success 200 {object} util.Response{data=model.Room}
// @Failure 404 {object} util.Response
// @Router /api/v1/rooms/{kdKamar} [get]
func (h *InpatientHandler) GetRoom(c *gin.Context) {
	kdKamar := c.Param("kdKamar")
	if kdKamar == "" {
		util.Error(c, http.StatusBadRequest, "Room code is required", "INVALID_ID")
		return
	}

	room, err := h.inpatientService.GetRoom(c.Request.Context(), kdKamar)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Room not found", "ROOM_NOT_FOUND")
		return
	}

	util.Success(c, room)
}

// CreateRoomRequest represents the create room request body
type CreateRoomRequest struct {
	KdKamar    string  `json:"kd_kamar" binding:"required"`
	KdBangsal  string  `json:"kd_bangsal" binding:"required"`
	NmKamar    string  `json:"nm_kamar"`
	Kelas      string  `json:"kelas"`
	Kapasitas  int     `json:"kapasitas"`
	TrfKamar   float64 `json:"trf_kamar"`
	Status     string  `json:"status"`
	StatusData string  `json:"statusdata"`
}

// CreateRoom handles creating a new room
// @Summary Create room
// @Description Create a new hospital room
// @Tags inpatient
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateRoomRequest true "Room data"
// @Success 201 {object} util.Response{data=model.Room}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /api/v1/rooms [post]
func (h *InpatientHandler) CreateRoom(c *gin.Context) {
	var req CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	room := &model.Room{
		KdKamar:    req.KdKamar,
		KdBangsal:  req.KdBangsal,
		NmKamar:    req.NmKamar,
		Kelas:      req.Kelas,
		Kapasitas:  req.Kapasitas,
		TrfKamar:   req.TrfKamar,
		Status:     req.Status,
		StatusData: req.StatusData,
	}

	if err := h.inpatientService.CreateRoom(c.Request.Context(), room); err != nil {
		if err == service.ErrWardNotFound {
			util.Error(c, http.StatusBadRequest, "Ward not found", "WARD_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to create room: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    room,
		Message: "Room created successfully",
	})
}

// UpdateRoomRequest represents the update room request body
type UpdateRoomRequest struct {
	NmKamar    *string  `json:"nm_kamar"`
	KdBangsal  *string  `json:"kd_bangsal"`
	Kelas      *string  `json:"kelas"`
	Kapasitas  *int     `json:"kapasitas"`
	TrfKamar   *float64 `json:"trf_kamar"`
	Status     *string  `json:"status"`
	StatusData *string  `json:"statusdata"`
}

// UpdateRoom handles updating a room
// @Summary Update room
// @Description Update room by code
// @Tags inpatient
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param kdKamar path string true "Room Code"
// @Param request body UpdateRoomRequest true "Room data"
// @Success 200 {object} util.Response{data=model.Room}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/rooms/{kdKamar} [put]
func (h *InpatientHandler) UpdateRoom(c *gin.Context) {
	kdKamar := c.Param("kdKamar")
	if kdKamar == "" {
		util.Error(c, http.StatusBadRequest, "Room code is required", "INVALID_ID")
		return
	}

	room, err := h.inpatientService.GetRoom(c.Request.Context(), kdKamar)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Room not found", "ROOM_NOT_FOUND")
		return
	}

	var req UpdateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	if req.NmKamar != nil {
		room.NmKamar = *req.NmKamar
	}
	if req.KdBangsal != nil {
		room.KdBangsal = *req.KdBangsal
	}
	if req.Kelas != nil {
		room.Kelas = *req.Kelas
	}
	if req.Kapasitas != nil {
		room.Kapasitas = *req.Kapasitas
	}
	if req.TrfKamar != nil {
		room.TrfKamar = *req.TrfKamar
	}
	if req.Status != nil {
		room.Status = *req.Status
	}
	if req.StatusData != nil {
		room.StatusData = *req.StatusData
	}

	if err := h.inpatientService.UpdateRoom(c.Request.Context(), room); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to update room: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, room)
}

// DeleteRoom handles deleting a room
// @Summary Delete room
// @Description Soft delete room by code
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Param kdKamar path string true "Room Code"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/rooms/{kdKamar} [delete]
func (h *InpatientHandler) DeleteRoom(c *gin.Context) {
	kdKamar := c.Param("kdKamar")
	if kdKamar == "" {
		util.Error(c, http.StatusBadRequest, "Room code is required", "INVALID_ID")
		return
	}

	if err := h.inpatientService.DeleteRoom(c.Request.Context(), kdKamar); err != nil {
		if err == service.ErrRoomNotFound {
			util.Error(c, http.StatusNotFound, "Room not found", "ROOM_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to delete room", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Room deleted successfully",
	})
}

// ============ Admission (Room Occupancy) Handlers ============

// AdmissionListQuery represents query parameters for listing admissions
type AdmissionListQuery struct {
	Page         int    `form:"page,default=1"`
	PerPage      int    `form:"perPage,default=10"`
	TglMasukFrom string `form:"tgl_masuk_from"`
	TglMasukTo   string `form:"tgl_masuk_to"`
	StatusPulang string `form:"status_pulang"` // '-' for active, 'all' for all
}

// ListAdmissions handles listing all room occupancies (admissions)
// @Summary List admissions
// @Description List inpatient admissions with pagination and filters
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param perPage query int false "Items per page" default(10)
// @Param tgl_masuk_from query string false "Admission date from (YYYY-MM-DD)"
// @Param tgl_masuk_to query string false "Admission date to (YYYY-MM-DD)"
// @Param status_pulang query string false "Discharge status filter ('-' for active)"
// @Success 200 {object} util.PaginatedResponse{data=[]model.RoomOccupancy}
// @Router /api/v1/admissions [get]
func (h *InpatientHandler) ListAdmissions(c *gin.Context) {
	var query AdmissionListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid query parameters", "INVALID_QUERY")
		return
	}

	// Set defaults
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 || query.PerPage > 100 {
		query.PerPage = 10
	}

	occupancies, total, err := h.inpatientService.GetAllOccupancies(
		c.Request.Context(),
		query.Page,
		query.PerPage,
		query.TglMasukFrom,
		query.TglMasukTo,
		query.StatusPulang,
	)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch admissions", "FETCH_ERROR")
		return
	}

	util.Paginated(c, occupancies, query.Page, query.PerPage, int(total))
}

// ListActiveAdmissions handles listing all currently active admissions
// @Summary List active admissions
// @Description List all currently active inpatient admissions (not discharged)
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Success 200 {object} util.Response{data=[]model.RoomOccupancy}
// @Failure 500 {object} util.Response
// @Router /api/v1/admissions/active [get]
func (h *InpatientHandler) ListActiveAdmissions(c *gin.Context) {
	occupancies, err := h.inpatientService.GetActiveOccupancies(c.Request.Context())
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch active admissions", "FETCH_ERROR")
		return
	}

	util.Success(c, occupancies)
}

// GetAdmission handles retrieving an admission by visit number
// @Summary Get admission
// @Description Get inpatient admission by visit number (no_rawat)
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response{data=model.RoomOccupancy}
// @Failure 404 {object} util.Response
// @Router /api/v1/admissions/{noRawat} [get]
func (h *InpatientHandler) GetAdmission(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	occupancy, err := h.inpatientService.GetOccupancy(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusNotFound, "Admission not found", "ADMISSION_NOT_FOUND")
		return
	}

	util.Success(c, occupancy)
}

// AdmitPatient handles admitting a patient to a room
// @Summary Admit patient
// @Description Admit a patient to an inpatient room
// @Tags inpatient
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body service.AdmitPatientRequest true "Admission data"
// @Success 201 {object} util.Response{data=model.RoomOccupancy}
// @Failure 400 {object} util.Response
// @Failure 409 {object} util.Response
// @Router /api/v1/admissions [post]
func (h *InpatientHandler) AdmitPatient(c *gin.Context) {
	var req service.AdmitPatientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	occupancy, err := h.inpatientService.AdmitPatient(c.Request.Context(), &req)
	if err != nil {
		if err == service.ErrRoomNotFound {
			util.Error(c, http.StatusBadRequest, "Room not found", "ROOM_NOT_FOUND")
			return
		}
		if err == service.ErrRoomOccupied {
			util.Error(c, http.StatusConflict, "Room is already occupied", "ROOM_OCCUPIED")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to admit patient: "+err.Error(), "CREATE_ERROR")
		return
	}

	c.JSON(http.StatusCreated, util.Response{
		Success: true,
		Data:    occupancy,
		Message: "Patient admitted successfully",
	})
}

// DischargePatientRequest represents the discharge patient request body
type DischargePatientRequestBody struct {
	KdKamar       string `json:"kd_kamar"`
	SttsPulang    string `json:"stts_pulang" binding:"required"`
	TglKeluar     string `json:"tgl_keluar"`
	JamKeluar     string `json:"jam_keluar"`
	DiagnosaAkhir string `json:"diagnosa_akhir"`
	Lama          int    `json:"lama"`
}

// DischargePatient handles discharging a patient from inpatient care
// @Summary Discharge patient
// @Description Discharge a patient from inpatient care
// @Tags inpatient
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Param request body DischargePatientRequestBody true "Discharge data"
// @Success 200 {object} util.Response{data=model.RoomOccupancy}
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/admissions/{noRawat}/discharge [post]
func (h *InpatientHandler) DischargePatient(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	var req DischargePatientRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	// Set default discharge time if not provided
	tglKeluar := req.TglKeluar
	jamKeluar := req.JamKeluar
	if tglKeluar == "" {
		tglKeluar = time.Now().Format("2006-01-02")
	}
	if jamKeluar == "" {
		jamKeluar = time.Now().Format("15:04:05")
	}

	dischargeReq := &service.DischargePatientRequest{
		KdKamar:       req.KdKamar,
		SttsPulang:    req.SttsPulang,
		TglKeluar:     tglKeluar,
		JamKeluar:     jamKeluar,
		DiagnosaAkhir: req.DiagnosaAkhir,
		Lama:          req.Lama,
	}

	occupancy, err := h.inpatientService.DischargePatient(c.Request.Context(), noRawat, dischargeReq)
	if err != nil {
		if err == service.ErrOccupancyNotFound {
			util.Error(c, http.StatusNotFound, "Admission not found", "ADMISSION_NOT_FOUND")
			return
		}
		if err == service.ErrPatientNotAdmitted {
			util.Error(c, http.StatusBadRequest, "Patient is not currently admitted", "NOT_ADMITTED")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to discharge patient: "+err.Error(), "UPDATE_ERROR")
		return
	}

	util.Success(c, occupancy)
}

// AddDoctorRequestBody represents the add doctor request body
type AddDoctorRequestBody struct {
	KdDokter string `json:"kd_dokter" binding:"required"`
}

// AddAdmissionDoctor handles adding a doctor to an admission
// @Summary Add doctor to admission
// @Description Assign a doctor (DPJP) to an inpatient admission
// @Tags inpatient
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Param request body AddDoctorRequestBody true "Doctor data"
// @Success 200 {object} util.Response
// @Failure 400 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/admissions/{noRawat}/doctors [post]
func (h *InpatientHandler) AddAdmissionDoctor(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	var req AddDoctorRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "INVALID_REQUEST")
		return
	}

	if err := h.inpatientService.AddRoomDoctor(c.Request.Context(), noRawat, req.KdDokter); err != nil {
		if err == service.ErrOccupancyNotFound {
			util.Error(c, http.StatusNotFound, "Admission not found", "ADMISSION_NOT_FOUND")
			return
		}
		util.Error(c, http.StatusInternalServerError, "Failed to add doctor: "+err.Error(), "CREATE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Doctor added successfully",
	})
}

// RemoveAdmissionDoctor handles removing a doctor from an admission
// @Summary Remove doctor from admission
// @Description Remove a doctor (DPJP) from an inpatient admission
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Param kdDokter path string true "Doctor Code"
// @Success 200 {object} util.Response
// @Failure 404 {object} util.Response
// @Router /api/v1/admissions/{noRawat}/doctors/{kdDokter} [delete]
func (h *InpatientHandler) RemoveAdmissionDoctor(c *gin.Context) {
	noRawat := c.Param("noRawat")
	kdDokter := c.Param("kdDokter")

	if noRawat == "" || kdDokter == "" {
		util.Error(c, http.StatusBadRequest, "Visit number and doctor code are required", "INVALID_ID")
		return
	}

	if err := h.inpatientService.RemoveRoomDoctor(c.Request.Context(), noRawat, kdDokter); err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to remove doctor", "DELETE_ERROR")
		return
	}

	util.Success(c, gin.H{
		"message": "Doctor removed successfully",
	})
}

// GetAdmissionDoctors handles listing doctors for an admission
// @Summary Get admission doctors
// @Description Get all doctors (DPJP) assigned to an inpatient admission
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Param noRawat path string true "Visit Number"
// @Success 200 {object} util.Response{data=[]model.RoomDoctor}
// @Failure 404 {object} util.Response
// @Router /api/v1/admissions/{noRawat}/doctors [get]
func (h *InpatientHandler) GetAdmissionDoctors(c *gin.Context) {
	noRawat := c.Param("noRawat")
	if noRawat == "" {
		util.Error(c, http.StatusBadRequest, "Visit number is required", "INVALID_ID")
		return
	}

	doctors, err := h.inpatientService.GetRoomDoctors(c.Request.Context(), noRawat)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch doctors", "FETCH_ERROR")
		return
	}

	util.Success(c, doctors)
}

// GetWardStats handles retrieving bed statistics for a ward
// @Summary Get ward statistics
// @Description Get bed availability statistics for a ward
// @Tags inpatient
// @Produce json
// @Security BearerAuth
// @Param kdBangsal path string true "Ward Code"
// @Success 200 {object} util.Response{data=map[string]int64}
// @Failure 404 {object} util.Response
// @Router /api/v1/wards/{kdBangsal}/stats [get]
func (h *InpatientHandler) GetWardStats(c *gin.Context) {
	kdBangsal := c.Param("kdBangsal")
	if kdBangsal == "" {
		util.Error(c, http.StatusBadRequest, "Ward code is required", "INVALID_ID")
		return
	}

	stats, err := h.inpatientService.GetWardStats(c.Request.Context(), kdBangsal)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, "Failed to fetch ward statistics", "FETCH_ERROR")
		return
	}

	util.Success(c, stats)
}
