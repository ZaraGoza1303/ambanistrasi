package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"

	"github.com/gin-gonic/gin"
)

func RegisterAcademicYear(rg *gin.RouterGroup, ctl *controllers.AcademicYearController) {
	g := rg.Group("/academic-years")
	g.GET("", ctl.GetAll)
	g.GET("/:id", ctl.GetByID)

	admin := middleware.RequireRoles(string(models.RoleAdmin))
	g.POST("", admin, ctl.Create)
	g.PUT("/:id", admin, ctl.Update)
	g.PATCH("/:id/activate", admin, ctl.SetActive)
	g.DELETE("/:id", admin, ctl.Delete)
}
