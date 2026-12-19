package routes

import (
	"ambanistrasi/src/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterRubric(rg *gin.RouterGroup, ctl *controllers.RubricController) {
	g := rg.Group("/rubrics")
	g.GET("", ctl.GetAll)
	g.POST("", ctl.Create)
	g.GET("/:id", ctl.GetByID)
	g.PUT("/:id", ctl.Update)
	g.DELETE("/:id", ctl.Delete)
}
