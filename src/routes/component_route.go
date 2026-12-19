package routes

import (
	"ambanistrasi/src/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterComponent(rg *gin.RouterGroup, ctl *controllers.ComponentController) {
	g := rg.Group("/components")
	g.GET("", ctl.GetAll)
	g.POST("", ctl.Create)
	g.PATCH("/reorder", ctl.Reorder)
	g.GET("/:id", ctl.GetByID)
	g.PUT("/:id", ctl.Update)
	g.DELETE("/:id", ctl.Delete)
}
