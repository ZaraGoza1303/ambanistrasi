package routes

import (
	"ambanistrasi/src/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterAdministration(rg *gin.RouterGroup, ctl *controllers.AdministrationController) {
	g := rg.Group("/administrations")
	g.GET("/assignment/:assignmentId", ctl.GetByAssignment)
	g.POST("", ctl.Submit)
	g.GET("/:id", ctl.GetByID)
	g.PATCH("/:id/review", ctl.Review)
	g.DELETE("/:id", ctl.Delete)
}
