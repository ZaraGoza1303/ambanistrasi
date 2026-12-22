package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"

	"github.com/gin-gonic/gin"
)

func RegisterClassroom(rg *gin.RouterGroup, ctl *controllers.ClassroomController) {
	g := rg.Group("/classrooms")
	g.GET("", ctl.GetAll)
	g.GET("/:id", ctl.GetByID)

	admin := middleware.RequireRoles(string(models.RoleAdmin), string(models.RoleKepalaSekolah))
	g.POST("", admin, ctl.Create)
	g.PUT("/:id", admin, ctl.Update)
	g.DELETE("/:id", admin, ctl.Delete)
}
