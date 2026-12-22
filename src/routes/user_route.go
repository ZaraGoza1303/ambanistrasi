package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"

	"github.com/gin-gonic/gin"
)

func RegisterUser(rg *gin.RouterGroup, ctl *controllers.UserController) {
	g := rg.Group("/users")
	g.Use(middleware.RequireRoles(string(models.RoleAdmin)))
	g.GET("", ctl.GetAll)
	g.POST("", ctl.Create)
	g.GET("/:id", ctl.GetByID)
	g.PUT("/:id", ctl.Update)
	g.DELETE("/:id", ctl.Delete)
}
