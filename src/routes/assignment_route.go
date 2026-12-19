package routes

import (
	"ambanistrasi/src/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterAssignment(rg *gin.RouterGroup, ctl *controllers.AssignmentController) {
	g := rg.Group("/assignments")
	g.GET("", ctl.GetAll)
	g.POST("", ctl.Create)
	g.GET("/teacher/:teacherId", ctl.GetByTeacher)
	g.GET("/:id", ctl.GetByID)
	g.PUT("/:id", ctl.Update)
	g.DELETE("/:id", ctl.Delete)
}
