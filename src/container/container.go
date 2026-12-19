package container

import (
	"ambanistrasi/src/config"
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/repositories"
	"ambanistrasi/src/services"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Container menyimpan seluruh dependency yang sudah di-wire.
type Container struct {
	Config *config.Config
	DB     *gorm.DB
	Redis  *redis.Client
	JWT    *helper.JWTManager

	// Repositories
	AuthRepository           repositories.AuthRepository
	SessionRepository        repositories.SessionRepository
	UserRepository           repositories.UserRepository
	AcademicYearRepository   repositories.AcademicYearRepository
	SubjectRepository        repositories.SubjectRepository
	ClassroomRepository      repositories.ClassroomRepository
	AssignmentRepository     repositories.AssignmentRepository
	ComponentRepository      repositories.ComponentRepository
	RubricRepository         repositories.RubricRepository
	AdministrationRepository repositories.AdministrationRepository
	SupervisionRepository    repositories.SupervisionRepository
	ReportRepository         repositories.ReportRepository

	// Services
	AuthService           services.AuthService
	UserService           services.UserService
	AcademicYearService   services.AcademicYearService
	SubjectService        services.SubjectService
	ClassroomService      services.ClassroomService
	AssignmentService     services.AssignmentService
	ComponentService      services.ComponentService
	RubricService         services.RubricService
	AdministrationService services.AdministrationService
	SupervisionService    services.SupervisionService
	ReportService         services.ReportService

	// Controllers
	AuthController           *controllers.AuthController
	UserController           *controllers.UserController
	AcademicYearController   *controllers.AcademicYearController
	SubjectController        *controllers.SubjectController
	ClassroomController      *controllers.ClassroomController
	AssignmentController     *controllers.AssignmentController
	ComponentController      *controllers.ComponentController
	RubricController         *controllers.RubricController
	AdministrationController *controllers.AdministrationController
	SupervisionController    *controllers.SupervisionController
	ReportController         *controllers.ReportController
	HealthController         *controllers.HealthController
}

func New(cfg *config.Config, db *gorm.DB, rdb *redis.Client) *Container {
	jwtManager := helper.NewJWTManager(cfg.JWT)

	// Repositories
	authRepo := repositories.NewAuthRepository(db)
	sessionRepo := repositories.NewSessionRepository(rdb)
	userRepo := repositories.NewUserRepository(db)
	academicYearRepo := repositories.NewAcademicYearRepository(db)
	subjectRepo := repositories.NewSubjectRepository(db)
	classroomRepo := repositories.NewClassroomRepository(db)
	assignmentRepo := repositories.NewAssignmentRepository(db)
	componentRepo := repositories.NewComponentRepository(db)
	rubricRepo := repositories.NewRubricRepository(db)
	administrationRepo := repositories.NewAdministrationRepository(db)
	supervisionRepo := repositories.NewSupervisionRepository(db)
	reportRepo := repositories.NewReportRepository(db)

	// Services
	authService := services.NewAuthService(authRepo, sessionRepo, jwtManager)
	userService := services.NewUserService(userRepo)
	academicYearService := services.NewAcademicYearService(academicYearRepo)
	subjectService := services.NewSubjectService(subjectRepo)
	classroomService := services.NewClassroomService(classroomRepo)
	assignmentService := services.NewAssignmentService(assignmentRepo)
	componentService := services.NewComponentService(componentRepo)
	rubricService := services.NewRubricService(rubricRepo)
	administrationService := services.NewAdministrationService(administrationRepo)
	supervisionService := services.NewSupervisionService(supervisionRepo, rubricRepo)
	reportService := services.NewReportService(reportRepo)

	return &Container{
		Config: cfg,
		DB:     db,
		Redis:  rdb,
		JWT:    jwtManager,

		AuthRepository:           authRepo,
		SessionRepository:        sessionRepo,
		UserRepository:           userRepo,
		AcademicYearRepository:   academicYearRepo,
		SubjectRepository:        subjectRepo,
		ClassroomRepository:      classroomRepo,
		AssignmentRepository:     assignmentRepo,
		ComponentRepository:      componentRepo,
		RubricRepository:         rubricRepo,
		AdministrationRepository: administrationRepo,
		SupervisionRepository:    supervisionRepo,
		ReportRepository:         reportRepo,

		AuthService:           authService,
		UserService:           userService,
		AcademicYearService:   academicYearService,
		SubjectService:        subjectService,
		ClassroomService:      classroomService,
		AssignmentService:     assignmentService,
		ComponentService:      componentService,
		RubricService:         rubricService,
		AdministrationService: administrationService,
		SupervisionService:    supervisionService,
		ReportService:         reportService,

		AuthController:           controllers.NewAuthController(authService),
		UserController:           controllers.NewUserController(userService),
		AcademicYearController:   controllers.NewAcademicYearController(academicYearService),
		SubjectController:        controllers.NewSubjectController(subjectService),
		ClassroomController:      controllers.NewClassroomController(classroomService),
		AssignmentController:     controllers.NewAssignmentController(assignmentService),
		ComponentController:      controllers.NewComponentController(componentService),
		RubricController:         controllers.NewRubricController(rubricService),
		AdministrationController: controllers.NewAdministrationController(administrationService),
		SupervisionController:    controllers.NewSupervisionController(supervisionService),
		ReportController:         controllers.NewReportController(reportService),
		HealthController:         controllers.NewHealthController(),
	}
}
