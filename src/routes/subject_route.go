package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"

	"github.com/gin-gonic/gin"
)

func RegisterSubject(rg *gin.RouterGroup, ctl *controllers.SubjectController) {
	g := rg.Group("/subjects")
	g.GET("", ctl.GetAll)
	g.GET("/:id", ctl.GetByID)

	admin := middleware.RequireRoles(string(models.RoleAdmin))
	g.POST("", admin, ctl.Create)
	g.PUT("/:id", admin, ctl.Update)
	g.DELETE("/:id", admin, ctl.Delete)
}
