package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"

	"github.com/gin-gonic/gin"
)

func RegisterAssignment(rg *gin.RouterGroup, ctl *controllers.AssignmentController) {
	g := rg.Group("/assignments")

	admin := middleware.RequireRoles(string(models.RoleAdmin))

	g.GET("", ctl.GetAll)
	g.POST("", admin, ctl.Create)
	g.GET("/teacher/:teacherId", ctl.GetByTeacher)
	g.GET("/:id", ctl.GetByID)
	g.PUT("/:id", admin, ctl.Update)
	g.DELETE("/:id", admin, ctl.Delete)
}
