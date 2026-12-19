package routes

import (
	"ambanistrasi/src/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterUser(rg *gin.RouterGroup, ctl *controllers.UserController) {
	g := rg.Group("/users")
	g.GET("", ctl.GetAll)
	g.POST("", ctl.Create)
	g.PATCH("/me/password", ctl.ChangePassword)
	g.GET("/:id", ctl.GetByID)
	g.PUT("/:id", ctl.Update)
	g.DELETE("/:id", ctl.Delete)
}
