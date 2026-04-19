// Package router provides HTTP routing for mLITE API
package router

import (
	"time"

	"github.com/basoro/mlite-api/internal/config"
	"github.com/basoro/mlite-api/internal/database"
	"github.com/basoro/mlite-api/internal/handler"
	"github.com/basoro/mlite-api/internal/middleware"
	dashboardmod "github.com/basoro/mlite-api/internal/modules/dashboard"
	jknmod "github.com/basoro/mlite-api/internal/modules/jkn"
	siranapmod "github.com/basoro/mlite-api/internal/modules/siranap"
	v19mod "github.com/basoro/mlite-api/internal/modules/v19"
	vclaimmod "github.com/basoro/mlite-api/internal/modules/vclaim"
	"github.com/basoro/mlite-api/internal/repository"
	"github.com/basoro/mlite-api/internal/service"
	authmw "github.com/basoro/mlite-api/internal/service/auth"
	"github.com/basoro/mlite-api/internal/websocket"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Router holds all dependencies for routing
type Router struct {
	config              *config.Config
	db                  *gorm.DB
	jwtService          *authmw.JWTService
	userService         *service.UserService
	patientService      *service.PatientService
	moduleService       *service.ModuleService
	settingService      *service.SettingService
	registrationService *service.RegistrationService
	outpatientService   *service.OutpatientService
	medicationService   *service.MedicationService
	labService          *service.LabService
	radiologyService    *service.RadiologyService
	dashboardService    *service.DashboardService
	bpjsService         *service.BPJSService
	bookingService      *service.BookingService
	inpatientService    *service.InpatientService
	billingService      *service.BillingService
	storageService      *service.StorageService
	auditService        *service.AuditService
	websocketHandler    *websocket.WebSocketHandler
}

// New creates a new Router instance
func New(cfg *config.Config, db *gorm.DB) (*Router, error) {
	// Create JWT service
	jwtService, err := authmw.NewJWTService(cfg.JWTSecret, 24*time.Hour)
	if err != nil {
		return nil, err
	}

	// Create repositories based on database driver
	var userRepo repository.UserRepository
	var patientRepo repository.PatientRepository
	var moduleRepo repository.ModuleRepository
	var settingRepo repository.SettingRepository
	var registrationRepo repository.RegistrationRepository
	var doctorRepo repository.DoctorRepository
	var poliklinikRepo repository.PoliklinikRepository
	var outpatientRepo repository.OutpatientRepository
	var diagnosisRepo repository.DiagnosisRepository
	var procedureRepo repository.ProcedureRepository
	var diseaseRepo repository.DiseaseRepository
	var medicationRepo repository.MedicationRepository
	var stockRepo repository.WarehouseStockRepository
	var ruleRepo repository.MedicationRuleRepository
	var unitRepo repository.MedicationUnitRepository
	var typeRepo repository.MedicationTypeRepository
	var warehouseRepo repository.WarehouseRepository
	var labRepo repository.LabRepository
	var labResultRepo repository.LabResultRepository
	var labServiceTypeRepo repository.LabServiceTypeRepository
	var labTemplateRepo repository.LabTemplateRepository
	var radiologyRepo repository.RadiologyRepository
	var radiologyResultRepo repository.RadiologyResultRepository
	var radiologyServiceTypeRepo repository.RadiologyServiceTypeRepository
	var dashboardRepo repository.DashboardRepository
	var sepRepo repository.SEPRepository
	var referralRepo repository.ReferralRepository
	var prbRepo repository.PRBRepository
	var bookingRepo repository.BookingRepository
	var inpatientRepo repository.InpatientRepository
	var billingRepo repository.BillingRepository
	var auditRepo repository.AuditRepository
	if cfg.DBDriver == "mysql" {
		userRepo = repository.NewMySQLUserRepository(db)
		patientRepo = repository.NewMySQLPatientRepository(db)
		moduleRepo = repository.NewMySQLModuleRepository(db)
		settingRepo = repository.NewMySQLSettingRepository(db)
		registrationRepo = repository.NewMySQLRegistrationRepository(db)
		doctorRepo = repository.NewMySQLDoctorRepository(db)
		poliklinikRepo = repository.NewMySQLPoliklinikRepository(db)
		outpatientRepo = repository.NewMySQLOutpatientRepository(db)
		diagnosisRepo = repository.NewMySQLDiagnosisRepository(db)
		procedureRepo = repository.NewMySQLProcedureRepository(db)
		diseaseRepo = repository.NewMySQLDiseaseRepository(db)
		medicationRepo = repository.NewMySQLMedicationRepository(db)
		stockRepo = repository.NewMySQLWarehouseStockRepository(db)
		ruleRepo = repository.NewMySQLMedicationRuleRepository(db)
		unitRepo = repository.NewMySQLMedicationUnitRepository(db)
		typeRepo = repository.NewMySQLMedicationTypeRepository(db)
		warehouseRepo = repository.NewMySQLWarehouseRepository(db)
		labRepo = repository.NewMySQLLabRepository(db)
		labResultRepo = repository.NewMySQLLabResultRepository(db)
		labServiceTypeRepo = repository.NewMySQLLabServiceTypeRepository(db)
		labTemplateRepo = repository.NewMySQLLabTemplateRepository(db)
		radiologyRepo = repository.NewMySQLRadiologyRepository(db)
		radiologyResultRepo = repository.NewMySQLRadiologyResultRepository(db)
		radiologyServiceTypeRepo = repository.NewMySQLRadiologyServiceTypeRepository(db)
		dashboardRepo = repository.NewMySQLDashboardRepository(db)
		sepRepo = repository.NewMySQLSEPRepository(db)
		referralRepo = repository.NewMySQLReferralRepository(db)
		prbRepo = repository.NewMySQLPRBRepository(db)
		bookingRepo = repository.NewMySQLBookingRepository(db)
		inpatientRepo = repository.NewMySQLInpatientRepository(db)
		billingRepo = repository.NewMySQLBillingRepository(db)
		auditRepo = repository.NewMySQLAuditRepository(db)
	} else {
		userRepo = repository.NewSQLiteUserRepository(db)
		patientRepo = repository.NewSQLitePatientRepository(db)
		moduleRepo = repository.NewSQLiteModuleRepository(db)
		settingRepo = repository.NewSQLiteSettingRepository(db)
		registrationRepo = repository.NewSQLiteRegistrationRepository(db)
		doctorRepo = repository.NewSQLiteDoctorRepository(db)
		poliklinikRepo = repository.NewSQLitePoliklinikRepository(db)
		outpatientRepo = repository.NewSQLiteOutpatientRepository(db)
		diagnosisRepo = repository.NewSQLiteDiagnosisRepository(db)
		procedureRepo = repository.NewSQLiteProcedureRepository(db)
		diseaseRepo = repository.NewSQLiteDiseaseRepository(db)
		medicationRepo = repository.NewSQLiteMedicationRepository(db)
		stockRepo = repository.NewSQLiteWarehouseStockRepository(db)
		ruleRepo = repository.NewSQLiteMedicationRuleRepository(db)
		unitRepo = repository.NewSQLiteMedicationUnitRepository(db)
		typeRepo = repository.NewSQLiteMedicationTypeRepository(db)
		warehouseRepo = repository.NewSQLiteWarehouseRepository(db)
		labRepo = repository.NewSQLiteLabRepository(db)
		labResultRepo = repository.NewSQLiteLabResultRepository(db)
		labServiceTypeRepo = repository.NewSQLiteLabServiceTypeRepository(db)
		labTemplateRepo = repository.NewSQLiteLabTemplateRepository(db)
		radiologyRepo = repository.NewSQLiteRadiologyRepository(db)
		radiologyResultRepo = repository.NewSQLiteRadiologyResultRepository(db)
		radiologyServiceTypeRepo = repository.NewSQLiteRadiologyServiceTypeRepository(db)
		dashboardRepo = repository.NewSQLiteDashboardRepository(db)
		sepRepo = repository.NewSQLiteSEPRepository(db)
		referralRepo = repository.NewSQLiteReferralRepository(db)
		prbRepo = repository.NewSQLitePRBRepository(db)
		bookingRepo = repository.NewSQLiteBookingRepository(db)
		inpatientRepo = repository.NewSQLiteInpatientRepository(db)
		billingRepo = repository.NewSQLiteBillingRepository(db)
		auditRepo = repository.NewSQLiteAuditRepository(db)
	}

	// Create services
	userService := service.NewUserService(userRepo, jwtService)
	patientService := service.NewPatientService(patientRepo, nil) // payerRepo can be added later
	moduleService := service.NewModuleService(moduleRepo)
	settingService := service.NewSettingService(settingRepo)
	registrationService := service.NewRegistrationService(registrationRepo, doctorRepo, poliklinikRepo)
	outpatientService := service.NewOutpatientService(outpatientRepo, diagnosisRepo, procedureRepo, diseaseRepo)
	medicationService := service.NewMedicationService(medicationRepo, stockRepo, ruleRepo, unitRepo, typeRepo, warehouseRepo)
	labService := service.NewLabService(labRepo, labResultRepo, labServiceTypeRepo, labTemplateRepo)
	radiologyService := service.NewRadiologyService(radiologyRepo, radiologyResultRepo, radiologyServiceTypeRepo)
	dashboardService := service.NewDashboardService(dashboardRepo)
	bpjsService := service.NewBPJSService(sepRepo, referralRepo, prbRepo)
	bookingService := service.NewBookingService(bookingRepo)
	inpatientService := service.NewInpatientService(inpatientRepo)
	billingService := service.NewBillingService(billingRepo)
	auditService := service.NewAuditService(auditRepo)

	// Create storage service for file uploads (default to ./uploads)
	storageService := service.NewStorageService(cfg.UploadDir)
	if err := storageService.EnsureUploadDir(); err != nil {
		return nil, err
	}

	// Create WebSocket handler
	websocketHandler := websocket.NewWebSocketHandler(jwtService)
	websocketHandler.Start()

	return &Router{
		config:              cfg,
		db:                  db,
		jwtService:          jwtService,
		userService:         userService,
		patientService:      patientService,
		moduleService:       moduleService,
		settingService:      settingService,
		registrationService: registrationService,
		outpatientService:   outpatientService,
		medicationService:   medicationService,
		labService:          labService,
		radiologyService:    radiologyService,
		dashboardService:    dashboardService,
		bpjsService:         bpjsService,
		bookingService:      bookingService,
		inpatientService:    inpatientService,
		billingService:      billingService,
		storageService:      storageService,
		auditService:        auditService,
		websocketHandler:    websocketHandler,
	}, nil
}

// Setup initializes all routes for the API
func (r *Router) Setup(engine *gin.Engine) {
	// Create middlewares
	authMiddleware := authmw.NewAuthMiddleware(r.jwtService)

	// Create handlers
	healthHandler := handler.NewHealthHandler("1.0.0")
	authHandler := handler.NewAuthHandler(r.userService, r.jwtService)
	userHandler := handler.NewUserHandler(r.userService)
	patientHandler := handler.NewPatientHandler(r.patientService)
	moduleHandler := handler.NewModuleHandler(r.moduleService)
	settingHandler := handler.NewSettingHandler(r.settingService)
	registrationHandler := handler.NewRegistrationHandler(r.registrationService)
	outpatientHandler := handler.NewOutpatientHandler(r.outpatientService)
	medicationHandler := handler.NewMedicationHandler(r.medicationService)
	labHandler := handler.NewLabHandler(r.labService)
	radiologyHandler := handler.NewRadiologyHandler(r.radiologyService)
	dashboardHandler := handler.NewDashboardHandler(r.dashboardService)
	bpjsHandler := handler.NewBPJSHandler(r.bpjsService)
	bookingHandler := handler.NewBookingHandler(r.bookingService)
	inpatientHandler := handler.NewInpatientHandler(r.inpatientService)
	billingHandler := handler.NewBillingHandler(r.billingService)
	uploadHandler := handler.NewUploadHandler(r.storageService)
	auditHandler := handler.NewAuditHandler(r.auditService)

	// Configure CORS middleware
	corsConfig := middleware.CORSConfig{
		AllowOrigins:     r.config.CORSOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Content-Length", "Authorization", "Accept", "Cache-Control"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           86400,
	}
	engine.Use(middleware.CORS(corsConfig))

	// Global middleware
	engine.Use(gin.Recovery())
	engine.Use(middleware.RequestLogger())

	// ========================================
	// PUBLIC ROUTES (No authentication required)
	// ========================================

	// Health check endpoints
	engine.GET("/health", healthHandler.Check)
	engine.GET("/ready", healthHandler.Ready)
	engine.GET("/live", healthHandler.Live)

	// WebSocket endpoint (JWT token required in query string)
	engine.GET("/ws", func(c *gin.Context) {
		r.websocketHandler.HandleWebSocket(c.Writer, c.Request)
	})

	// API v1 group
	v1 := engine.Group("/api/v1")
	{
		// Authentication routes
		auth := v1.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}
	}

	// ========================================
	// PROTECTED ROUTES (Authentication required)
	// ========================================
	protected := engine.Group("/api/v1")
	protected.Use(authMiddleware.RequireAuth())
	{
		// Auth routes (authenticated)
		protected.POST("/auth/logout", authHandler.Logout)
		protected.GET("/auth/me", authHandler.GetMe)

		// User profile routes
		userGroup := protected.Group("/user")
		{
			userGroup.GET("/profile", userHandler.GetProfile)
			userGroup.PUT("/profile", userHandler.UpdateProfile)
			userGroup.PUT("/password", userHandler.ChangePassword)
		}

		// Patient routes
		patients := protected.Group("/patients")
		{
			patients.GET("", patientHandler.ListPatients)
			patients.POST("", patientHandler.CreatePatient)
			patients.POST("/generate-id", patientHandler.GeneratePatientID)
			patients.GET("/:noRkmMedis", patientHandler.GetPatient)
			patients.PUT("/:noRkmMedis", patientHandler.UpdatePatient)
			patients.DELETE("/:noRkmMedis", patientHandler.DeletePatient)
			patients.POST("/:noRkmMedis/restore", patientHandler.RestorePatient)
			patients.GET("/:noRkmMedis/history", patientHandler.GetPatientHistory)
		}

		// Registration routes
		registrations := protected.Group("/registrations")
		{
			registrations.GET("", registrationHandler.ListRegistrations)
			registrations.POST("", registrationHandler.CreateRegistration)
			registrations.POST("/generate-number", registrationHandler.GenerateVisitNumber)
			registrations.GET("/:noRawat", registrationHandler.GetRegistration)
			registrations.PUT("/:noRawat", registrationHandler.UpdateRegistration)
			registrations.DELETE("/:noRawat", registrationHandler.DeleteRegistration)
			registrations.POST("/:noRawat/restore", registrationHandler.RestoreRegistration)
		}

		// Outpatient routes (Rawat Jalan / SOAP)
		outpatients := protected.Group("/outpatients")
		{
			outpatients.GET("", outpatientHandler.ListOutpatients)
			outpatients.POST("", outpatientHandler.CreateOutpatient)
			outpatients.GET("/:noRawat", outpatientHandler.GetOutpatient)
			outpatients.PUT("/:noRawat", outpatientHandler.UpdateOutpatient)
			outpatients.DELETE("/:noRawat", outpatientHandler.DeleteOutpatient)
			outpatients.GET("/:noRawat/diagnoses", outpatientHandler.GetDiagnoses)
			outpatients.POST("/diagnoses", outpatientHandler.CreateDiagnosis)
			outpatients.DELETE("/:noRawat/diagnoses/:kdPenyakit", outpatientHandler.DeleteDiagnosis)
			outpatients.GET("/diseases/search", outpatientHandler.SearchDiseases)
		}

		// Doctor routes
		protected.GET("/doctors", registrationHandler.ListDoctors)

		// Poliklinik routes
		protected.GET("/polikliniks", registrationHandler.ListPolikliniks)

		// Medication routes (Pharmacy)
		medications := protected.Group("/medications")
		{
			medications.GET("", medicationHandler.ListMedications)
			medications.POST("", medicationHandler.CreateMedication)
			medications.GET("/search", medicationHandler.SearchMedications)
			medications.GET("/dosing-rules", medicationHandler.GetMasterDosingRules)
			medications.GET("/dosing-rules/search", medicationHandler.SearchMasterDosingRules)
			medications.GET("/units", medicationHandler.GetMedicationUnits)
			medications.GET("/types", medicationHandler.GetMedicationTypes)
			medications.GET("/:kode", medicationHandler.GetMedication)
			medications.PUT("/:kode", medicationHandler.UpdateMedication)
			medications.DELETE("/:kode", medicationHandler.DeleteMedication)
			medications.GET("/:noRawat/rules", medicationHandler.GetMedicationRules)
		}

		// Laboratory routes (Lab)
		lab := protected.Group("/lab")
		{
			// Lab request routes
			lab.GET("/requests", labHandler.ListLabRequests)
			lab.POST("/requests", labHandler.CreateLabRequest)
			lab.GET("/requests/:noOrder", labHandler.GetLabRequest)
			lab.PUT("/requests/:noOrder", labHandler.UpdateLabRequest)
			lab.DELETE("/requests/:noOrder", labHandler.DeleteLabRequest)
			lab.POST("/requests/:noOrder/results", labHandler.AddLabResult)

			// Lab result routes
			lab.GET("/results", labHandler.ListLabResults)
			lab.PUT("/results/:noRawat/details", labHandler.UpdateLabResultDetail)

			// Lab service types (master data)
			lab.GET("/services", labHandler.GetLabServiceTypes)
			lab.GET("/services/search", labHandler.SearchLabServiceTypes)
		}

		// Radiology routes
		radiology := protected.Group("/radiology")
		{
			// Radiology request routes
			radiology.GET("/requests", radiologyHandler.ListRadiologyRequests)
			radiology.POST("/requests", radiologyHandler.CreateRadiologyRequest)
			radiology.GET("/requests/:noOrder", radiologyHandler.GetRadiologyRequest)
			radiology.PUT("/requests/:noOrder", radiologyHandler.UpdateRadiologyRequest)
			radiology.DELETE("/requests/:noOrder", radiologyHandler.DeleteRadiologyRequest)
			radiology.POST("/requests/:noOrder/results", radiologyHandler.AddRadiologyResult)

			// Radiology result routes
			radiology.GET("/results", radiologyHandler.ListRadiologyResults)
			radiology.GET("/results/:noRawat", radiologyHandler.GetRadiologyResults)

			// Radiology service types (master data)
			radiology.GET("/services", radiologyHandler.GetRadiologyServiceTypes)
			radiology.GET("/services/search", radiologyHandler.SearchRadiologyServiceTypes)
		}

		// Dashboard routes
		dashboard := protected.Group("/dashboard")
		{
			dashboard.GET("/stats", dashboardHandler.GetStats)
			dashboard.GET("/registrations", dashboardHandler.GetRegistrationTrends)
			dashboard.GET("/patients", dashboardHandler.GetPatientStats)
			dashboard.GET("/polikliniks", dashboardHandler.GetRegistrationsByPoliklinik)
			dashboard.GET("/doctors", dashboardHandler.GetRegistrationsByDoctor)
			dashboard.GET("/today", dashboardHandler.GetTodayRegistrations)
			dashboard.GET("/overview", dashboardHandler.GetOverview)
		}

		// BPJS routes (SEP, Referral, PRB)
		bpjs := protected.Group("/bpjs")
		{
			// SEP routes
			bpjs.GET("/sep", bpjsHandler.ListSEPs)
			bpjs.POST("/sep", bpjsHandler.CreateSEP)
			bpjs.GET("/sep/:noSep", bpjsHandler.GetSEP)
			bpjs.PUT("/sep/:noSep", bpjsHandler.UpdateSEP)
			bpjs.DELETE("/sep/:noSep", bpjsHandler.DeleteSEP)
			bpjs.POST("/sep/:noSep/restore", bpjsHandler.RestoreSEP)
			bpjs.GET("/sep/:noSep/details", bpjsHandler.GetSEPWithDetails)
			bpjs.GET("/sep/visit/:noRawat", bpjsHandler.GetSEPByNoRawat)

			// Referral routes
			bpjs.GET("/referrals", bpjsHandler.ListReferrals)
			bpjs.POST("/referrals", bpjsHandler.CreateReferral)
			bpjs.GET("/referrals/:noRujukan", bpjsHandler.GetReferral)
			bpjs.PUT("/referrals/:noRujukan", bpjsHandler.UpdateReferral)
			bpjs.DELETE("/referrals/:noRujukan", bpjsHandler.DeleteReferral)
			bpjs.POST("/referrals/:noRujukan/restore", bpjsHandler.RestoreReferral)

			// PRB routes
			bpjs.GET("/prb", bpjsHandler.ListPRBs)
			bpjs.POST("/prb", bpjsHandler.CreatePRB)
			bpjs.POST("/prb/upsert", bpjsHandler.UpsertPRB)
			bpjs.GET("/prb/:noSep", bpjsHandler.GetPRB)
			bpjs.PUT("/prb/:noSep", bpjsHandler.UpdatePRB)
			bpjs.DELETE("/prb/:noSep", bpjsHandler.DeletePRB)
			bpjs.POST("/prb/:noSep/restore", bpjsHandler.RestorePRB)
		}

		// Booking routes (Exam bookings)
		bookings := protected.Group("/bookings")
		{
			// Exam booking routes
			bookings.GET("/exams", bookingHandler.ListExamBookings)
			bookings.POST("/exams", bookingHandler.CreateExamBooking)
			bookings.POST("/exams/generate-number", bookingHandler.GenerateBookingNumber)
			bookings.GET("/exams/:noBooking", bookingHandler.GetExamBooking)
			bookings.PUT("/exams/:noBooking", bookingHandler.UpdateExamBooking)
			bookings.DELETE("/exams/:noBooking", bookingHandler.DeleteExamBooking)
			bookings.POST("/exams/:noBooking/accept", bookingHandler.AcceptExamBooking)
			bookings.POST("/exams/:noBooking/reject", bookingHandler.RejectExamBooking)
		}

		// Master Data routes
		masterDataHandler := handler.NewMasterDataHandler(r.db)
		master := protected.Group("/master")
		{
			master.GET("/diagnoses", masterDataHandler.ListDiagnoses)
			master.GET("/procedures", masterDataHandler.ListProcedures)
			master.GET("/payers", masterDataHandler.ListPayers)
			master.GET("/operating-rooms", masterDataHandler.ListOperatingRooms)
			master.GET("/wards", masterDataHandler.ListWards)
		}

		// Inpatient routes (Rawat Inap / Kamar Inap)
		wards := protected.Group("/wards")
		{
			wards.GET("", inpatientHandler.ListWards)
			wards.POST("", inpatientHandler.CreateWard)
			wards.GET("/:kdBangsal", inpatientHandler.GetWard)
			wards.PUT("/:kdBangsal", inpatientHandler.UpdateWard)
			wards.DELETE("/:kdBangsal", inpatientHandler.DeleteWard)
			wards.GET("/:kdBangsal/rooms", inpatientHandler.ListRoomsByWard)
			wards.GET("/:kdBangsal/stats", inpatientHandler.GetWardStats)
		}

		rooms := protected.Group("/rooms")
		{
			rooms.GET("", inpatientHandler.ListAllRooms)
			rooms.GET("/available", inpatientHandler.ListAvailableRooms)
			rooms.POST("", inpatientHandler.CreateRoom)
			rooms.GET("/:kdKamar", inpatientHandler.GetRoom)
			rooms.PUT("/:kdKamar", inpatientHandler.UpdateRoom)
			rooms.DELETE("/:kdKamar", inpatientHandler.DeleteRoom)
		}

		admissions := protected.Group("/admissions")
		{
			admissions.GET("", inpatientHandler.ListAdmissions)
			admissions.GET("/active", inpatientHandler.ListActiveAdmissions)
			admissions.POST("", inpatientHandler.AdmitPatient)
			admissions.GET("/:noRawat", inpatientHandler.GetAdmission)
			admissions.POST("/:noRawat/discharge", inpatientHandler.DischargePatient)
			admissions.GET("/:noRawat/doctors", inpatientHandler.GetAdmissionDoctors)
			admissions.POST("/:noRawat/doctors", inpatientHandler.AddAdmissionDoctor)
			admissions.DELETE("/:noRawat/doctors/:kdDokter", inpatientHandler.RemoveAdmissionDoctor)
		}

		// File upload routes
		uploads := protected.Group("/uploads")
		{
			uploads.POST("", uploadHandler.UploadFile)
			uploads.GET("/:filename", uploadHandler.ServeFile)
			uploads.DELETE("/:filename", uploadHandler.DeleteFile)
			uploads.GET("/:filename/info", uploadHandler.FileInfo)
		}

		// Billing routes (Piutang & Pembayaran)
		billing := protected.Group("/billing")
		{
			// Patient debt (Piutang) routes
			billing.GET("/debts", billingHandler.ListDebts)
			billing.POST("/debts/:noRawat", billingHandler.CreateDebt)
			billing.GET("/debts/:noRawat", billingHandler.GetDebt)
			billing.PUT("/debts/:noRawat", billingHandler.UpdateDebt)
			billing.DELETE("/debts/:noRawat", billingHandler.DeleteDebt)

			// Payment routes
			billing.GET("/payments", billingHandler.ListPayments)
			billing.POST("/payments", billingHandler.CreatePayment)
			billing.GET("/payments/:noRawat", billingHandler.GetPaymentHistory)
			billing.GET("/payments/detail/:noBayar", billingHandler.GetPayment)
			billing.DELETE("/payments/:noBayar", billingHandler.DeletePayment)

			// Outstanding debts and calculations
			billing.GET("/outstanding", billingHandler.GetOutstandingDebts)
			billing.GET("/outstanding/:noRawat", billingHandler.CalculateOutstanding)
			billing.GET("/patient-debt/:noRkmMedis", billingHandler.CalculatePatientTotalDebt)
		}

		// ========================================
		// MODULE ROUTES (Additional pluggable modules)
		// ========================================

		// Dashboard Module routes (widgets, quick stats)
		dashboardModuleHandler := dashboardmod.NewHandler()
		dashboardModule := protected.Group("/modules/dashboard")
		{
			dashboardModule.GET("/widgets", dashboardModuleHandler.GetWidgets)
			dashboardModule.POST("/widgets", dashboardModuleHandler.CreateWidget)
			dashboardModule.GET("/widgets/:id", dashboardModuleHandler.GetWidgets)
			dashboardModule.PUT("/widgets/:id", dashboardModuleHandler.UpdateWidget)
			dashboardModule.DELETE("/widgets/:id", dashboardModuleHandler.DeleteWidget)
			dashboardModule.GET("/quick-stats", dashboardModuleHandler.GetQuickStats)
		}

		// VClaim Module routes (BPJS VClaim API bridging)
		vclaimHandler := vclaimmod.NewHandler("", "", "")
		vclaimModule := protected.Group("/modules/vclaim")
		{
			vclaimModule.GET("/status", vclaimHandler.GetStatus)
			vclaimModule.GET("/peserta/:noKartu", vclaimHandler.GetPeserta)
			vclaimModule.GET("/rujukan/:noRujukan", vclaimHandler.GetRujukan)
			vclaimModule.GET("/rujukan/kartu/:noKartu", vclaimHandler.GetRujukanByNoKartu)
			vclaimModule.POST("/sep", vclaimHandler.CreateSEP)
			vclaimModule.DELETE("/sep/:noSep", vclaimHandler.DeleteSEP)
		}

		// JKN Module routes (JKN/Mobile JKN API bridging)
		jknHandler := jknmod.NewHandler("", "")
		jknModule := protected.Group("/modules/jkn")
		{
			jknModule.GET("/status", jknHandler.GetStatus)
			jknModule.POST("/antrean", jknHandler.AddAntrean)
			jknModule.DELETE("/antrean/:noAntrean", jknHandler.CancelAntrean)
			jknModule.GET("/antrean/:noAntrean", jknHandler.GetAntreanStatus)
			jknModule.GET("/jadwal-dokter", jknHandler.GetJadwalDokter)
			jknModule.GET("/ref/:type", jknHandler.GetRefList)
		}

		// SIRANAP Module routes (Hospital bed info bridging)
		siranapHandler := siranapmod.NewHandler("", "")
		siranapModule := protected.Group("/modules/siranap")
		{
			siranapModule.GET("/status", siranapHandler.GetStatus)
			siranapModule.GET("/beds", siranapHandler.GetBedAvailability)
			siranapModule.GET("/beds/:kodeRS", siranapHandler.GetBedDetail)
			siranapModule.GET("/hospitals", siranapHandler.GetHospitalList)
			siranapModule.GET("/rujukan", siranapHandler.GetRujukanList)
			siranapModule.PUT("/beds", siranapHandler.UpdateBedAvailability)
		}

		// V19 Legacy Module routes (Legacy system compatibility)
		v19Handler := v19mod.NewHandler("")
		v19Module := protected.Group("/modules/v19")
		{
			v19Module.GET("/status", v19Handler.GetStatus)
			v19Module.GET("/migration/status", v19Handler.GetMigrationStatus)
			v19Module.POST("/migration/start", v19Handler.StartMigration)
			v19Module.GET("/mappings", v19Handler.GetFieldMappings)
			v19Module.GET("/validate/:table", v19Handler.ValidateLegacyData)
			v19Module.GET("/export/:table", v19Handler.ExportLegacyData)
			v19Module.GET("/compatibility", v19Handler.GetCompatibilityReport)
			v19Module.GET("/system-info", v19Handler.GetSystemInfo)
		}
	}

	// ========================================
	// ADMIN ROUTES (Authentication required)
	// ========================================
	admin := engine.Group("/api/v1/admin")
	admin.Use(authMiddleware.RequireAuth())
	{
		// User management routes
		adminUsers := admin.Group("/users")
		{
			adminUsers.GET("", userHandler.ListUsers)
			adminUsers.POST("", userHandler.CreateUser)
			adminUsers.GET("/:id", userHandler.GetUser)
			adminUsers.PUT("/:id", userHandler.UpdateUser)
			adminUsers.DELETE("/:id", userHandler.DeleteUser)
			adminUsers.POST("/:id/restore", userHandler.RestoreUser)
		}

		// Module management routes
		adminModules := admin.Group("/modules")
		{
			adminModules.GET("", moduleHandler.ListModules)
			adminModules.GET("/:name", moduleHandler.GetModule)
			adminModules.POST("/:name/enable", moduleHandler.EnableModule)
			adminModules.POST("/:name/disable", moduleHandler.DisableModule)
		}

		// Settings management routes
		adminSettings := admin.Group("/settings")
		{
			adminSettings.GET("", settingHandler.GetSettings)
			adminSettings.PATCH("", settingHandler.UpdateSettings)
		}

		// Audit log routes
		adminAudit := admin.Group("/audit-logs")
		{
			adminAudit.GET("", auditHandler.ListAuditLogs)
			adminAudit.GET("/stats", auditHandler.GetAuditStats)
			adminAudit.GET("/:id", auditHandler.GetAuditLog)
			adminAudit.GET("/entity/:entity/:entity_id", auditHandler.GetEntityAuditLogs)
			adminAudit.GET("/user/:user_id", auditHandler.GetUserAuditLogs)
		}
	}
}

// SetupRoutes is a convenience function that creates and sets up routes
func SetupRoutes(cfg *config.Config, db *gorm.DB, engine *gin.Engine) error {
	router, err := New(cfg, db)
	if err != nil {
		return err
	}
	router.Setup(engine)
	return nil
}

// SetupWithDatabase creates a router with database connection
func SetupWithDatabase(cfg *config.Config, engine *gin.Engine) error {
	db, err := database.Connect(cfg)
	if err != nil {
		return err
	}

	return SetupRoutes(cfg, db, engine)
}
