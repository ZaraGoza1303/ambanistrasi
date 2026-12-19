package routes

import (
	"ambanistrasi/src/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterSupervision(rg *gin.RouterGroup, ctl *controllers.SupervisionController) {
	g := rg.Group("/supervisions")
	g.GET("", ctl.GetAll)
	g.POST("", ctl.Create)
	g.GET("/:id", ctl.GetByID)
	g.PUT("/:id", ctl.Update)
	g.DELETE("/:id", ctl.Delete)
	g.PUT("/:id/scores", ctl.SaveScore)
	g.PATCH("/:id/finalize", ctl.Finalize)
}
