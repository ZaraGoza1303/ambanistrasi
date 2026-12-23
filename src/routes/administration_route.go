package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"

	"github.com/gin-gonic/gin"
)

func RegisterAdministration(rg *gin.RouterGroup, ctl *controllers.AdministrationController) {
	g := rg.Group("/administrations")

	admin := middleware.RequireRoles(string(models.RoleAdmin))
	reader := middleware.RequireRoles(string(models.RoleGuru), string(models.RoleSupervisor), string(models.RoleAdmin))
	submitter := middleware.RequireRoles(string(models.RoleGuru), string(models.RoleAdmin))
	reviewer := middleware.RequireRoles(string(models.RoleSupervisor), string(models.RoleAdmin))

	g.GET("/assignment/:assignmentId", reader, ctl.GetByAssignment)
	g.POST("", submitter, ctl.Submit)
	g.GET("/:id", reader, ctl.GetByID)
	g.PATCH("/:id/review", reviewer, ctl.Review)
	g.DELETE("/:id", admin, ctl.Delete)
}
