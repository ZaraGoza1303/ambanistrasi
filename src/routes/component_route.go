package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"

	"github.com/gin-gonic/gin"
)

func RegisterComponent(rg *gin.RouterGroup, ctl *controllers.ComponentController) {
	g := rg.Group("/components")

	admin := middleware.RequireRoles(string(models.RoleAdmin))

	g.GET("", ctl.GetAll)
	g.POST("", admin, ctl.Create)
	g.PATCH("/reorder", admin, ctl.Reorder)
	g.GET("/:id", ctl.GetByID)
	g.PUT("/:id", admin, ctl.Update)
	g.DELETE("/:id", admin, ctl.Delete)
}
