package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"

	"github.com/gin-gonic/gin"
)

func RegisterRubric(rg *gin.RouterGroup, ctl *controllers.RubricController) {
	g := rg.Group("/rubrics")

	admin := middleware.RequireRoles(string(models.RoleAdmin))

	g.GET("", ctl.GetAll)
	g.POST("", admin, ctl.Create)
	g.GET("/:id", ctl.GetByID)
	g.PUT("/:id", admin, ctl.Update)
	g.DELETE("/:id", admin, ctl.Delete)
}
