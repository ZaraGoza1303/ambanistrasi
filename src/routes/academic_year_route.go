package routes

import (
	"ambanistrasi/src/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterAcademicYear(rg *gin.RouterGroup, ctl *controllers.AcademicYearController) {
	g := rg.Group("/academic-years")
	g.GET("", ctl.GetAll)
	g.POST("", ctl.Create)
	g.GET("/:id", ctl.GetByID)
	g.PUT("/:id", ctl.Update)
	g.DELETE("/:id", ctl.Delete)
	g.PATCH("/:id/activate", ctl.SetActive)
}
