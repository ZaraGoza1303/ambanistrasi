package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"

	"github.com/gin-gonic/gin"
)

func RegisterSchoolProfile(public *gin.RouterGroup, protected *gin.RouterGroup, ctl *controllers.SchoolProfileController) {
	public.GET("/school", ctl.Get)

	admin := protected.Group("/school")
	admin.Use(middleware.RequireRoles(string(models.RoleAdmin), string(models.RoleKepalaSekolah)))
	admin.PUT("", ctl.Update)
	admin.POST("/logo", ctl.UploadLogo)
	admin.DELETE("/logo", ctl.DeleteLogo)
}
