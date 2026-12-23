package routes

import (
	"ambanistrasi/src/container"
	"ambanistrasi/src/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Register(router *gin.Engine, c *container.Container, auth *middleware.AuthMiddleware) {
	router.GET("/health", c.HealthController.Check)

	api := router.Group("/api")
	api.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	RegisterAuth(api, c.AuthController)

	protected := api.Group("")
	protected.Use(auth.Authenticate())
	{
		RegisterSchoolProfile(api, protected, c.SchoolProfileController)
		RegisterProfile(protected, c.UserController)
		RegisterUser(protected, c.UserController)
		RegisterAcademicYear(protected, c.AcademicYearController)
		RegisterSubject(protected, c.SubjectController)
		RegisterClassLevel(protected, c.ClassLevelController)
		RegisterClassroom(protected, c.ClassroomController)
		RegisterAssignment(protected, c.AssignmentController)
		RegisterComponent(protected, c.ComponentController)
		RegisterRubric(protected, c.RubricController)
		RegisterAdministration(protected, c.AdministrationController)
		RegisterSupervision(protected, c.SupervisionController)
		RegisterReport(protected, c.ReportController)
	}
}
