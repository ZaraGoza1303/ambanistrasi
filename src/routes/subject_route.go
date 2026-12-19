package routes

import (
	"ambanistrasi/src/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterSubject(rg *gin.RouterGroup, ctl *controllers.SubjectController) {
	g := rg.Group("/subjects")
	g.GET("", ctl.GetAll)
	g.POST("", ctl.Create)
	g.GET("/:id", ctl.GetByID)
	g.PUT("/:id", ctl.Update)
	g.DELETE("/:id", ctl.Delete)
}
