package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"

	"github.com/gin-gonic/gin"
)

func RegisterReport(rg *gin.RouterGroup, ctl *controllers.ReportController) {
	g := rg.Group("/reports")
	g.Use(middleware.RequireRoles(string(models.RoleAdmin)))

	g.GET("/administrations", ctl.RecapAdministration)
	g.GET("/administrations/excel", ctl.ExportAdministrationExcel)
	g.GET("/supervisions", ctl.RecapSupervision)
	g.GET("/supervisions/excel", ctl.ExportSupervisionExcel)
	g.GET("/supervisions/pdf", ctl.ExportSupervisionPDF)
}
