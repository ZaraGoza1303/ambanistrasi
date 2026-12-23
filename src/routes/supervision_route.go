package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"

	"github.com/gin-gonic/gin"
)

func RegisterSupervision(rg *gin.RouterGroup, ctl *controllers.SupervisionController) {
	g := rg.Group("/supervisions")

	admin := middleware.RequireRoles(string(models.RoleAdmin))
	reader := middleware.RequireRoles(string(models.RoleGuru), string(models.RoleSupervisor), string(models.RoleAdmin))
	manager := middleware.RequireRoles(string(models.RoleSupervisor), string(models.RoleAdmin))

	g.GET("", reader, ctl.GetAll)
	g.POST("", manager, ctl.Create)
	g.GET("/:id", reader, ctl.GetByID)
	g.PUT("/:id", manager, ctl.Update)
	g.DELETE("/:id", admin, ctl.Delete)
	g.PUT("/:id/scores", manager, ctl.SaveScore)
	g.PATCH("/:id/finalize", admin, ctl.Finalize)
}
